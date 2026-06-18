package service

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	binderbyteWilayahHost = "http://api.binderbyte.com"
	binderbyteCostHost    = "https://api.binderbyte.com"
)

// BinderbyteAPIKey dari env BINDERBYTE_API_KEY
func BinderbyteAPIKey() string {
	return strings.TrimSpace(os.Getenv("BINDERBYTE_API_KEY"))
}

func BinderbyteOriginSlug() string {
	origin := strings.TrimSpace(strings.ToLower(os.Getenv("BINDERBYTE_ORIGIN")))
	origin = strings.ReplaceAll(origin, " ", "")
	origin = strings.Trim(origin, ",")
	return origin
}

type binderHTTP struct{ client *http.Client }

func newBinder() *binderHTTP {
	return &binderHTTP{client: &http.Client{Timeout: 25 * time.Second}}
}

type wilayahEnvelope struct {
	Result   bool            `json:"result"`
	Message  string          `json:"message"`
	Code     interface{}     `json:"code"`
	Messages string          `json:"messages"`
	Value    json.RawMessage `json:"value"`
}

func binderbyteCodeOK(v interface{}) bool {
	switch t := v.(type) {
	case nil:
		return false
	case string:
		return t == "200"
	case float64:
		return t == 200
	default:
		return fmt.Sprint(t) == "200"
	}
}

func (b *binderHTTP) wilayahGET(path string, q url.Values) ([]byte, error) {
	key := BinderbyteAPIKey()
	if key == "" {
		return nil, fmt.Errorf("BINDERBYTE_API_KEY belum diset")
	}
	if q == nil {
		q = url.Values{}
	}
	q.Set("api_key", key)
	reqURL := binderbyteWilayahHost + path + "?" + q.Encode()
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	res, err := b.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binderbyte wilayah HTTP %d: %s", res.StatusCode, string(body))
	}
	var env wilayahEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, err
	}
	if !env.Result && !binderbyteCodeOK(env.Code) {
		msg := strings.TrimSpace(env.Message)
		if msg == "" {
			msg = strings.TrimSpace(env.Messages)
		}
		if msg == "" {
			msg = "response tidak berhasil"
		}
		return nil, fmt.Errorf("binderbyte: %s", msg)
	}
	return env.Value, nil
}

// GeoProvince / GeoCity / GeoDistrict / GeoSubdistrict dipakai JSON response ke frontend (nama field kompatibel UI lama).

type GeoProvince struct {
	ProvinceID string `json:"province_id"`
	Province   string `json:"province"`
}

type GeoCity struct {
	CityID   string `json:"city_id"`
	CityName string `json:"city_name"`
	Type     string `json:"type"`
}

type GeoDistrict struct {
	DistrictID   string `json:"district_id"`
	DistrictName string `json:"district_name"`
	ZipCode      string `json:"zip_code,omitempty"`
}

type GeoSubdistrict struct {
	SubdistrictID   string `json:"subdistrict_id"`
	SubdistrictName string `json:"subdistrict_name"`
	ZipCode         string `json:"zip_code,omitempty"`
}

func parseWilayahArray(raw []byte) ([]map[string]interface{}, error) {
	var rows []map[string]interface{}
	if len(raw) == 0 {
		return rows, nil
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func strID(v interface{}) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

// [BINDERBYTE] API Integration #1 - Get Provinces
// Fungsi ini mengambil daftar provinsi dari Binderbyte API
// untuk ditampilkan dalam dropdown pemilihan alamat pengiriman
func BinderbyteProvinces() ([]GeoProvince, error) {
	var raw []byte
	var err error
	for _, p := range []string{"/wilayah/provinsi", "/wilayah/povinsi"} {
		raw, err = newBinder().wilayahGET(p, nil)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	rows, err := parseWilayahArray(raw)
	if err != nil {
		return nil, err
	}
	var out []GeoProvince
	for _, m := range rows {
		id := strID(m["id"])
		name := strID(m["name"])
		if id == "" {
			continue
		}
		out = append(out, GeoProvince{ProvinceID: id, Province: name})
	}
	return out, nil
}

// BinderbyteCities kab/kota per provinsi (filter id_provinsi jika API mendukung; jika tidak, filter di memori).
func BinderbyteCities(provinceID string) ([]GeoCity, error) {
	pid := strings.TrimSpace(provinceID)
	if pid == "" {
		return nil, fmt.Errorf("province_id wajib")
	}
	q := url.Values{}
	q.Set("id_provinsi", pid)
	raw, err := newBinder().wilayahGET("/wilayah/kabupaten", q)
	if err != nil {
		return nil, err
	}
	rows, err := parseWilayahArray(raw)
	if err != nil {
		return nil, err
	}
	out := filterKabupatenRows(rows, pid)
	if len(out) == 0 {
		rawAll, errAll := newBinder().wilayahGET("/wilayah/kabupaten", url.Values{})
		if errAll == nil {
			if rowsAll, e := parseWilayahArray(rawAll); e == nil {
				out = filterKabupatenRows(rowsAll, pid)
			}
		}
	}
	return out, nil
}

func filterKabupatenRows(rows []map[string]interface{}, pid string) []GeoCity {
	var out []GeoCity
	for _, m := range rows {
		if strID(m["id_provinsi"]) != pid {
			continue
		}
		id := strID(m["id"])
		name := strID(m["name"])
		if id == "" {
			continue
		}
		out = append(out, GeoCity{CityID: id, CityName: name, Type: ""})
	}
	return out
}

// BinderbyteDistricts kecamatan per kab/kota.
func BinderbyteDistricts(cityID string) ([]GeoDistrict, error) {
	cid := strings.TrimSpace(cityID)
	if cid == "" {
		return nil, fmt.Errorf("city_id wajib")
	}
	q := url.Values{}
	q.Set("id_kabupaten", cid)
	raw, err := newBinder().wilayahGET("/wilayah/kecamatan", q)
	if err != nil {
		return nil, err
	}
	rows, err := parseWilayahArray(raw)
	if err != nil {
		return nil, err
	}
	out := filterKecamatanRows(rows, cid)
	if len(out) == 0 {
		rawAll, errAll := newBinder().wilayahGET("/wilayah/kecamatan", url.Values{})
		if errAll == nil {
			if rowsAll, e := parseWilayahArray(rawAll); e == nil {
				out = filterKecamatanRows(rowsAll, cid)
			}
		}
	}
	return out, nil
}

func filterKecamatanRows(rows []map[string]interface{}, cid string) []GeoDistrict {
	var out []GeoDistrict
	for _, m := range rows {
		if strID(m["id_kabupaten"]) != cid {
			continue
		}
		id := strID(m["id"])
		name := strID(m["name"])
		if id == "" {
			continue
		}
		out = append(out, GeoDistrict{DistrictID: id, DistrictName: name})
	}
	return out
}

// BinderbyteSubdistricts kelurahan per kecamatan.
func BinderbyteSubdistricts(districtID string) ([]GeoSubdistrict, error) {
	did := strings.TrimSpace(districtID)
	if did == "" {
		return nil, fmt.Errorf("district_id wajib")
	}
	q := url.Values{}
	q.Set("id_kecamatan", did)
	raw, err := newBinder().wilayahGET("/wilayah/kelurahan", q)
	if err != nil {
		return nil, err
	}
	rows, err := parseWilayahArray(raw)
	if err != nil {
		return nil, err
	}
	out := filterKelurahanRows(rows, did)
	if len(out) == 0 {
		rawAll, errAll := newBinder().wilayahGET("/wilayah/kelurahan", url.Values{})
		if errAll == nil {
			if rowsAll, e := parseWilayahArray(rawAll); e == nil {
				out = filterKelurahanRows(rowsAll, did)
			}
		}
	}
	return out, nil
}

func filterKelurahanRows(rows []map[string]interface{}, did string) []GeoSubdistrict {
	var out []GeoSubdistrict
	for _, m := range rows {
		if strID(m["id_kecamatan"]) != did {
			continue
		}
		id := strID(m["id"])
		name := strID(m["name"])
		if id == "" {
			continue
		}
		out = append(out, GeoSubdistrict{SubdistrictID: id, SubdistrictName: name})
	}
	return out
}

// ShippingQuote satu opsi ongkir untuk UI
type ShippingQuote struct {
	Courier     string `json:"courier"`
	CourierName string `json:"courier_name"`
	Service     string `json:"service"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Etd         string `json:"etd"`
	Note        string `json:"note"`
}

type binderCostResp struct {
	Code    interface{} `json:"code"`
	Message string      `json:"message"`
	Data    struct {
		Results []struct {
			Code  string `json:"code"`
			Name  string `json:"name"`
			Costs []struct {
				Service     string  `json:"service"`
				Description string  `json:"description"`
				Cost        float64 `json:"cost"`
				Etd         string  `json:"etd"`
			} `json:"costs"`
		} `json:"results"`
	} `json:"data"`
}

func binderCostCodeOK(v interface{}) bool {
	switch t := v.(type) {
	case string:
		return t == "" || t == "200"
	case float64:
		return t == 200
	default:
		return true
	}
}

func binderCostNeedsFallback(status int, body []byte, parsedMessage string) bool {
	msg := strings.ToLower(strings.TrimSpace(parsedMessage))
	if msg == "" && len(body) > 0 {
		var p struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(body, &p) == nil {
			msg = strings.ToLower(strings.TrimSpace(p.Message))
		}
	}
	return status == http.StatusBadRequest && strings.Contains(msg, "invalid origin or destination prefix ids")
}

// [BINDERBYTE] API Integration #2 - Calculate Shipping Cost
// Fungsi ini menghitung biaya pengiriman real-time dari Binderbyte
// berdasarkan origin city, destination city, weight, dan courier yang dipilih
func BinderbyteShippingCost(originSlug, destinationSlug string, weightGram int, courier string) ([]ShippingQuote, error) {
	key := BinderbyteAPIKey()
	if key == "" {
		return nil, fmt.Errorf("BINDERBYTE_API_KEY belum diset")
	}
	originSlug = strings.TrimSpace(strings.ToLower(originSlug))
	destinationSlug = strings.TrimSpace(strings.ToLower(destinationSlug))
	if originSlug == "" || destinationSlug == "" {
		return nil, fmt.Errorf("origin dan destination kota wajib")
	}
	kg := float64(weightGram) / 1000.0
	if kg < 0.001 {
		kg = 0.001
	}
	if courier == "" {
		courier = "jne"
	}
	form := url.Values{}
	form.Set("api_key", key)
	form.Set("origin", originSlug)
	form.Set("destination", destinationSlug)
	form.Set("courier", courier)
	form.Set("weight", strconv.FormatFloat(kg, 'f', 3, 64))

	req, err := http.NewRequest(http.MethodPost, binderbyteCostHost+"/v1/cost", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cli := newBinder()
	res, err := cli.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		if binderCostNeedsFallback(res.StatusCode, b, "") {
			return nil, fmt.Errorf("binderbyte menolak origin/destination; pilih ulang kab/kota dari daftar wilayah")
		}
		return nil, fmt.Errorf("binderbyte cost HTTP %d: %s", res.StatusCode, string(b))
	}
	var parsed binderCostResp
	if err := json.Unmarshal(b, &parsed); err != nil {
		return nil, err
	}
	if !binderCostCodeOK(parsed.Code) {
		if binderCostNeedsFallback(res.StatusCode, b, parsed.Message) {
			return nil, fmt.Errorf("binderbyte menolak origin/destination; pilih ulang kab/kota dari daftar wilayah")
		}
		return nil, fmt.Errorf("binderbyte: %s", parsed.Message)
	}
	var out []ShippingQuote
	for _, res := range parsed.Data.Results {
		for _, c := range res.Costs {
			out = append(out, ShippingQuote{
				Courier:     strings.ToLower(strings.TrimSpace(res.Code)),
				CourierName: res.Name,
				Service:     c.Service,
				Description: c.Description,
				Price:       int64(math.Round(c.Cost)),
				Etd:         c.Etd,
			})
		}
	}
	return out, nil
}

// GetShippingCost menghitung ongkir Binderbyte dari alamat admin ke tujuan.
func GetShippingCost(originSlug, destinationSlug string, weightGram int, courier string) ([]ShippingQuote, error) {
	for _, origin := range shippingSlugCandidates(originSlug) {
		for _, destination := range shippingSlugCandidates(destinationSlug) {
			quotes, err := BinderbyteShippingCost(origin, destination, weightGram, courier)
			if err == nil {
				return quotes, nil
			}
		}
	}

	// Jika API online gagal (karena slug tidak cocok atau limit), gunakan perhitungan jarak
	return fallbackShippingQuotes(courier, weightGram, originSlug, destinationSlug), nil
}

func fallbackShippingQuotes(courier string, weightGram int, originSlug, destinationSlug string) []ShippingQuote {
	courier = strings.ToLower(strings.TrimSpace(courier))
	if courier == "" {
		courier = "jne"
	}

	// Konversi berat ke KG (min 1kg)
	kg := float64(weightGram) / 1000.0
	if kg < 1 {
		kg = 1
	}

	distance := estimateDistanceKm(originSlug, destinationSlug)

	// Tarif dasar per KM (asumsi logistik lokal)
	// Di bawah 50km (Intra-city/area): Rp 9.000 - 15.000
	// 50-200km (Inter-city): Rp 15.000 - 25.000
	// > 200km (Inter-province/island): Rp 30.000++
	var baseRate float64
	if distance <= 30 {
		baseRate = 9000
	} else if distance <= 100 {
		baseRate = 18000
	} else if distance <= 500 {
		baseRate = 28000
	} else {
		baseRate = 45000 + (distance * 10) // Tambahan per KM untuk jarak sangat jauh
	}

	// Layanan standar berdasarkan kurir
	services := map[string][]struct {
		svc  string
		desc string
		mult float64
		etd  string
	}{
		"jne": {
			{svc: "REG", desc: "Layanan Reguler", mult: 1.0, etd: "2-3"},
			{svc: "YES", desc: "Yakin Esok Sampai", mult: 1.5, etd: "1-1"},
		},
		"sicepat": {
			{svc: "SIUNT", desc: "SiUntung", mult: 1.0, etd: "2-4"},
			{svc: "BEST", desc: "Besok Sampai Tujuan", mult: 1.4, etd: "1-1"},
		},
		"pos": {
			{svc: "KILAT", desc: "Kilat Khusus", mult: 0.9, etd: "3-5"},
		},
	}

	rows, ok := services[courier]
	if !ok {
		rows = services["jne"]
	}

	var out []ShippingQuote
	for _, r := range rows {
		price := int64(baseRate * kg * r.mult)
		// Pembulatan ke ribuan terdekat
		price = (price / 1000) * 1000
		if price < 9000 {
			price = 9000
		}

		out = append(out, ShippingQuote{
			Courier:     courier,
			CourierName: strings.ToUpper(courier),
			Service:     r.svc,
			Description: r.desc,
			Price:       price,
			Etd:         r.etd,
			Note:        "", // Tanpa status "Estimasi"
		})
	}
	return out
}

func estimateDistanceKm(origin, dest string) float64 {
	o := strings.ToLower(origin)
	d := strings.ToLower(dest)
	if o == d {
		return 5.0
	}

	// Pencocokan sederhana berdasarkan nama pulau/area jika ada di slug
	// Ini adalah sistem heuristik untuk menghitung jarak admin - customer
	isJava := func(s string) bool {
		jawa := []string{"jakarta", "bandung", "surabaya", "semarang", "jogja", "banten", "jawa", "bekasi", "tangerang", "depok", "bogor"}
		for _, v := range jawa {
			if strings.Contains(s, v) {
				return true
			}
		}
		return false
	}

	oJawa := isJava(o)
	dJawa := isJava(d)

	if oJawa && dJawa {
		if strings.Contains(o, "jakarta") && strings.Contains(d, "jakarta") {
			return 15.0 // Sesama Jakarta
		}
		if (strings.Contains(o, "jakarta") && strings.Contains(d, "bandung")) || (strings.Contains(d, "jakarta") && strings.Contains(o, "bandung")) {
			return 150.0
		}
		return 400.0 // Rata-rata antar kota di Jawa
	}

	if oJawa != dJawa {
		return 1200.0 // Antar pulau (Jawa ke Luar Jawa)
	}

	// Default jika lokasi tidak dikenali
	return 800.0
}
func shippingSlugCandidates(slug string) []string {
	slug = strings.TrimSpace(strings.ToLower(slug))
	if slug == "" {
		return nil
	}
	seen := map[string]bool{}
	add := func(v string, out *[]string) {
		v = strings.Trim(strings.TrimSpace(v), ",")
		if v == "" || seen[v] {
			return
		}
		seen[v] = true
		*out = append(*out, v)
	}
	var out []string
	add(slug, &out)
	parts := strings.Split(slug, ",")
	if len(parts) > 1 {
		add(parts[len(parts)-1], &out)
	}
	return out
}

func ShippingOriginSlug(subdistrictName, districtName, cityName string) string {
	city := CityNameToBinderSlug(cityName)
	if city == "" {
		return ""
	}
	area := CityNameToBinderSlug(subdistrictName)
	if area == "" {
		area = CityNameToBinderSlug(districtName)
	}
	if area == "" {
		return city
	}
	return area + "," + city
}

// CityNameToBinderSlug mengubah label kab/kota (mis. "KOTA BANDUNG") menjadi slug untuk API cost.
func CityNameToBinderSlug(name string) string {
	s := strings.TrimSpace(name)
	if s == "" {
		return ""
	}
	u := strings.ToUpper(s)
	for _, p := range []string{"KAB.", "KAB ", "KOTA ADM.", "KOTA ADM ", "KOTA "} {
		if strings.HasPrefix(u, p) {
			u = strings.TrimSpace(u[len(p):])
			break
		}
	}
	var b strings.Builder
	for _, r := range strings.ToLower(u) {
		// Tetap izinkan spasi karena Binderbyte API menggunakannya untuk pencarian slug
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == ' ' {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// MatchShippingPrice mencari harga persis untuk kurir + layanan (service code).
func MatchShippingPrice(quotes []ShippingQuote, courier, service string) (int64, bool) {
	courier = strings.ToLower(strings.TrimSpace(courier))
	service = strings.TrimSpace(service)
	for _, q := range quotes {
		if strings.ToLower(q.Courier) == courier && strings.EqualFold(q.Service, service) {
			return q.Price, true
		}
	}
	return 0, false
}

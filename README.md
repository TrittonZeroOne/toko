# Multi-Integration E-Commerce API (Payment, Shipping, Email)

Proyek ini adalah platform e-commerce modern (Single Vendor) yang dibangun menggunakan arsitektur REST API. Sistem ini mengintegrasikan tiga layanan pihak ketiga utama: **Midtrans** untuk pembayaran, **Binderbyte** untuk logistik pengiriman, dan **Resend** untuk notifikasi email otomatis.

## 🚀 Fitur Utama

### 🔐 Authentication & Authorization
- Registrasi pengguna dengan verifikasi email via Resend.
- Login menggunakan JWT (JSON Web Tokens).
- Role-based access control (Admin & Customer).
- Reset password melalui OTP email.

### 📦 Product Management
- Katalog produk dengan kategori dan varian.
- Manajemen stok otomatis (berkurang saat checkout, kembali saat batal).
- Galeri gambar produk (multiple uploads).
- Review dan rating produk dari pembeli.

### 🚚 Shipping & Logistics (Binderbyte)
- Perhitungan ongkos kirim real-time berdasarkan berat dan lokasi.
- Dukungan berbagai kurir (JNE, SiCepat, POS, dll).
- Data wilayah lengkap (Provinsi, Kota, Kecamatan, Kelurahan).
- **Fallback System**: Perhitungan jarak otomatis jika API wilayah mengalami gangguan.

### 💳 Payment Gateway (Midtrans)
- Integrasi Midtrans Snap (Popup pembayaran).
- Dukungan VA (BCA, BNI, BRI, Mandiri), QRIS, GoPay, dan Kartu Kredit.
- Penanganan Webhook otomatis untuk update status pembayaran (Pending, Paid, Expired).

### 💬 Communication & Support
- Sistem chat real-time antara Customer dan Admin terkait pesanan atau produk.
- Notifikasi email transaksional untuk setiap perubahan status pesanan.

## 🛠️ Tech Stack

**Backend:**
- **Language:** Golang 1.21+
- **Framework:** Fiber (Express-like web framework)
- **ORM:** GORM
- **Database:** MySQL / PostgreSQL
- **Security:** JWT, Bcrypt

**Frontend:**
- **Framework:** React.js (Vite)
- **Styling:** Tailwind CSS
- **State Management:** Hooks / Context API

## ⚙️ Instalasi & Konfigurasi

### 1. Persyaratan
- Go (versi terbaru)
- Node.js & NPM
- MySQL atau PostgreSQL
- Akun Sandbox Midtrans, API Key Binderbyte, dan API Key Resend.

### 2. Backend Setup
1. Masuk ke folder backend: `cd backend`.
2. Instal dependensi: `go mod tidy`.
3. Buat file `.env` dan lengkapi kredensial:
   ```env
   DB_DRIVER=postgres
   DATABASE_URL=postgresql://postgres.focmpcuckknxpemyifqe:[password]@aws-1-ap-south-1.pooler.supabase.com:6543/postgres?sslmode=require
   JWT_SECRET=your_secret_key
   
   MIDTRANS_SERVER_KEY=your_midtrans_server_key
   MIDTRANS_IS_PRODUCTION=false
   
   BINDERBYTE_API_KEY=your_binderbyte_key
   BINDERBYTE_ORIGIN=jakarta
   
   RESEND_API_KEY=your_resend_key
   ```
4. Jalankan server: `go run main.go`.

### 3. Frontend Setup
1. Masuk ke folder frontend: `cd frontend`.
2. Instal dependensi: `npm install`.
3. Jalankan development server: `npm run dev`.

## 📡 API Endpoints (Ringkasan)

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| `POST` | `/api/register` | Pendaftaran akun baru |
| `POST` | `/api/login` | Login & dapatkan token JWT |
| `GET` | `/api/products` | List semua produk |
| `GET` | `/api/shipping/cost` | Hitung ongkir (Binderbyte) |
| `POST` | `/api/checkout` | Buat pesanan & Transaksi Midtrans |
| `POST` | `/api/midtrans-webhook` | Callback status pembayaran |
| `GET` | `/api/admin/orders` | (Admin) Kelola semua pesanan |

## 🗺️ Alur Integrasi

### Alur Pembayaran (Midtrans)
1. Frontend melakukan checkout -> Backend memanggil Snap API Midtrans.
2. Backend mengirim `snap_token` ke Frontend.
3. Customer membayar di popup Midtrans.
4. Midtrans mengirim Webhook ke `/api/midtrans-webhook`.
5. Backend memverifikasi `signature_key` dan memperbarui status pesanan menjadi `Paid`.

### Alur Pengiriman (Binderbyte)
1. Sistem mengambil koordinat/slug lokasi Admin (Origin).
2. Customer memilih lokasi tujuan (Destination).
3. Backend memanggil API Binderbyte untuk mendapatkan tarif berbagai kurir.
4. Jika API Binderbyte gagal, sistem beralih ke logika **Heuristik Jarak** internal untuk memastikan layanan pengiriman tetap muncul.

## 📝 Lisensi
Proyek ini dibuat untuk tujuan portofolio dan edukasi dalam pengembangan Web Service dan Integrasi API.

---
**Author:** [Nama Anda]
**Project:** Multi-Integration E-Commerce API
```

Frontend tidak membutuhkan client key pembayaran karena backend membuat transaksi Snap dan mengembalikan `redirect_url`.

## Endpoint Penting

| Method | Path | Keterangan |
|--------|------|------------|
| POST | `/api/register` | Daftar customer |
| POST | `/api/login` | Login JWT |
| GET | `/api/products` | List publik (`?category_id=`) |
| GET | `/api/products/:id` | Detail |
| GET | `/api/categories` | List kategori |
| POST | `/api/checkout` | JWT - buat order + URL pembayaran Midtrans |
| POST | `/api/create-transaction` | JWT - buat ulang URL pembayaran untuk order `pending` |
| POST | `/api/midtrans-webhook` | Notifikasi Midtrans |
| admin | `/api/admin/products`, `/categories`, `/orders`, ... | JWT + role `admin` |

## Testing Midtrans Sandbox

1. Pakai `MIDTRANS_MERCHANT_ID`, `MIDTRANS_CLIENT_KEY`, dan `MIDTRANS_SERVER_KEY` sandbox.
2. Set `APP_PUBLIC_URL` ke URL publik backend, misalnya `https://NGROK_URL`, atau isi `MIDTRANS_NOTIFY_URL` langsung ke `https://NGROK_URL/api/midtrans-webhook`.
3. Gunakan ngrok: `ngrok http 8000`, lalu salin HTTPS ke URL notifikasi.
4. Checkout dari frontend, lalu browser diarahkan ke halaman Midtrans Snap.
5. Setelah pembayaran, webhook mengubah status order menjadi `dikemas` atau `dibatalkan` sesuai aturan di `service/midtrans.go`.

## Catatan

- Akun admin disimpan di database. Untuk MySQL import `toko_schema.sql`; untuk Supabase jalankan `supabase_postgres.sql`.
- Login default seed: `admin@toko.local` / `admin123`.
- Laragon dipakai untuk MySQL dan opsional Apache statis; backend tetap aplikasi Go.
- Vercel cocok untuk frontend React. Backend Fiber biasanya perlu deploy terpisah sebagai service Go, lalu set `VITE_API_URL` di Vercel ke URL backend publik.

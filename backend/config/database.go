package config

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectDB() (*gorm.DB, error) {
	driver := strings.ToLower(getenv("DB_DRIVER", "mysql"))
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	// default values depend on driver
	defaultUser := "root"
	defaultDBName := "toko"
	if driver == "postgres" || driver == "postgresql" {
		defaultUser = "postgres"
		defaultDBName = "postgres"
		if strings.TrimSpace(port) == "" {
			port = "5432"
		}
	} else {
		if strings.TrimSpace(port) == "" {
			port = "3306"
		}
	}
	user := getenv("DB_USER", defaultUser)
	pass := os.Getenv("DB_PASSWORD")
	name := getenv("DB_NAME", defaultDBName)

	if driver == "postgres" || driver == "postgresql" {
		dsn, err := PostgresDSN(host, port, user, pass, name)
		if err != nil {
			return nil, err
		}
		return gorm.Open(postgres.New(postgres.Config{
			DSN:                  dsn,
			PreferSimpleProtocol: true,
		}), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, name,
	)
	return gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
}

func PostgresDSN(host, port, user, pass, name string) (string, error) {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn != "" {
		return dsn, nil
	}
	supabaseURL := strings.TrimSpace(os.Getenv("SUPABASE_URL"))
	if supabaseURL != "" {
		if strings.TrimSpace(pass) == "" {
			return "", errors.New("isi DATABASE_URL dari Supabase Database connection string, atau isi DB_PASSWORD dengan password database Supabase")
		}
		// If DB_HOST is empty, localhost, or points to Supabase pooler, prefer direct DB host
		if strings.TrimSpace(host) == "" || strings.EqualFold(host, "127.0.0.1") || strings.EqualFold(host, "localhost") || strings.Contains(host, "pooler.supabase.com") {
			ref, err := supabaseProjectRef(supabaseURL)
			if err != nil {
				return "", err
			}
			host = "db." + ref + ".supabase.co"
		}
		if strings.TrimSpace(port) == "" {
			port = "5432"
		}
		if strings.TrimSpace(user) == "" {
			user = "postgres"
		}
		if strings.TrimSpace(name) == "" {
			name = "postgres"
		}
	}
	sslMode := getenv("DB_SSLMODE", "require")
	timeZone := getenv("DB_TIMEZONE", "Asia/Jakarta")

	resolvedHost, err := resolveHost(host)
	if err == nil {
		host = resolvedHost
	}

	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		host, user, pass, name, port, sslMode, timeZone,
	), nil
}

func resolveHost(host string) (string, error) {
	if strings.TrimSpace(host) == "" {
		return "", errors.New("host empty")
	}

	if strings.Contains(host, ":") {
		return formatIPv6Host(host), nil
	}

	ips, err := net.LookupIP(host)
	if err == nil && len(ips) > 0 {
		// Prioritize IPv4
		for _, ip := range ips {
			if ip.To4() != nil {
				return ip.String(), nil
			}
		}
		// Jika hanya ditemukan IPv6, kembalikan error agar sistem menggunakan hostname asli
		return "", errors.New("no IPv4 address found")
	}

	// Fall back to known public DNS servers for environments with limited resolver support.
	servers := []string{"1.1.1.1:53", "8.8.8.8:53"}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for _, server := range servers {
		resolver := &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{Timeout: 2 * time.Second}
				return d.DialContext(ctx, "udp", server)
			},
		}
		addrList, err2 := resolver.LookupIPAddr(ctx, host)
		if err2 == nil && len(addrList) > 0 {
			// Prioritize IPv4
			for _, addr := range addrList {
				if addr.IP.To4() != nil {
					return addr.IP.String(), nil
				}
			}
			// Jika hanya ditemukan IPv6, kembalikan error agar sistem menggunakan hostname asli
			return "", errors.New("no IPv4 address found")
		}
	}

	return "", err
}

func formatIP(ip net.IP) string {
	if ip.To4() != nil {
		return ip.String()
	}
	return formatIPv6Host(ip.String())
}

func formatIPv6Host(host string) string {
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		return host
	}
	return "[" + host + "]"
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func supabaseProjectRef(rawURL string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Hostname() == "" {
		return "", errors.New("SUPABASE_URL tidak valid")
	}
	host := u.Hostname()
	ref := strings.TrimSuffix(host, ".supabase.co")
	if ref == "" || ref == host {
		return "", errors.New("SUPABASE_URL harus berupa https://PROJECT_REF.supabase.co")
	}
	return ref, nil
}

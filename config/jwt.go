package config

import "os"

func GetJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// Fallback khusus belajar di lokal; pas deploy/production wajib pakai ENV JWT_SECRET
		secret = "rahasia-lokal-belajar-golang-ganti-di-production"
	}
	return []byte(secret)
}
# Product Management REST API (Golang + Gin + GORM)

RESTful API untuk manajemen data produk menggunakan **Golang**, **Gin Framework**, **GORM**, dan **MySQL**, dilengkapi autentikasi **JWT (JSON Web Token)** serta enkripsi password dengan **BCrypt**.

## Fitur Utama
- Layered Architecture (`config`, `controllers`, `middlewares`, `models`)
- Full CRUD produk terhubung ke MySQL dengan GORM `AutoMigrate`
- Bulk Insert banyak produk sekaligus dalam satu request JSON array
- Register & Login dengan password hashing (`bcrypt`)
- Proteksi endpoint mutasi (`POST`, `PUT`, `DELETE`) menggunakan middleware JWT (`Bearer Token`)

## Tech Stack
- **Language:** Go (Golang)
- **Framework:** Gin Gonic
- **ORM:** GORM
- **Database:** MySQL
- **Auth:** `golang-jwt/jwt/v5` & `golang.org/x/crypto/bcrypt`

## Cara Menjalankan Proyek
1. Pastikan MySQL (XAMPP) aktif dan buat database kosong bernama `db_belajar_golang`.
2. Sesuaikan DSN (user/password/port, default di proyek ini `3307`) pada file `config/database.go`.
3. *(Opsional)* Set environment variable `JWT_SECRET` untuk kebutuhan production (di lokal ada fallback default di `config/jwt.go`).
4. Install seluruh dependensi:
   ```bash
   go mod tidy
   ```
5. Jalankan server:
   ```bash
   go run main.go
   ```

## Daftar Endpoint

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/register` | Publik | Mendaftarkan akun user baru |
| `POST` | `/login` | Publik | Login dan mendapatkan JWT token |
| `GET` | `/produk` | Publik | Menampilkan semua daftar produk |
| `POST` | `/produk` | Bearer Token | Menambahkan satu produk baru |
| `POST` | `/produk/bulk` | Bearer Token | Menambahkan banyak produk sekaligus |
| `PUT` | `/produk/:id` | Bearer Token | Mengubah data produk berdasarkan ID |
| `DELETE` | `/produk/:id` | Bearer Token | Menghapus produk berdasarkan ID |
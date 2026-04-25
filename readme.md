# Golang REST API - Paket Data

## 📌 Deskripsi
Project ini adalah REST API sederhana untuk simulasi pembelian paket data (seperti Telkomsel).

Fitur:
- CRUD User
- CRUD Paket Data
- Transaksi Pembelian Paket Data

---

## 🛠 Tech Stack
- Golang
- Fiber
- GORM
- PostgreSQL

---

## ⚙️ Cara Menjalankan Project

### 1. Clone Repository
```bash
git clone https://github.com/USERNAME/golang-api.git
cd golang-api

Install Dependency
go mod tidy

Setup Database PostgreSQL

Buat database:

golang_db
Edit config di:

config/database.go
dsn := "host=localhost user=openpg password=openpgpwd dbname=golang_db port=5432 sslmode=disable"

Jalankan Project
go run main.go

Server berjalan di:

http://localhost:3000
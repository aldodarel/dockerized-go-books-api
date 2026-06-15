# Go Books API

Backend API sederhana berbasis Go untuk manajemen data buku dengan PostgreSQL dan Docker. Proyek ini dirancang sebagai starter backend yang sudah memiliki fondasi penting untuk pengembangan lebih lanjut: JWT authentication, CRUD buku, pagination, filtering, sorting, standar response JSON, request timeout, konfigurasi per environment, dan CI dasar.

## Tujuan Proyek

Proyek ini cocok digunakan sebagai:

- starter backend untuk tugas kuliah atau portofolio
- pondasi service CRUD sederhana
- latihan arsitektur backend Go berlapis
- contoh integrasi Go, PostgreSQL, Docker, dan GitHub Actions

## Fitur

- Login admin menggunakan JWT bearer token
- Endpoint `auth` untuk login dan cek user aktif
- CRUD data buku
- Pagination pada endpoint list buku
- Filter berdasarkan `search` dan `author`
- Sorting aman dengan whitelist field
- Format response JSON yang konsisten
- Request timeout middleware
- Konfigurasi environment dengan `.env`
- PostgreSQL schema initialization via Docker
- CI sederhana dengan GitHub Actions

## Stack dan Tools

- Language: Go
- HTTP server: standard library `net/http`
- Database driver: `pgx/v5`
- Database: PostgreSQL
- Containerization: Docker
- Multi-service orchestration: Docker Compose
- CI: GitHub Actions
- API testing: Postman, curl, atau tool sejenis

## Struktur Proyek

```text
cmd/api/                 entrypoint aplikasi
internal/auth/           JWT, login service, auth middleware
internal/book/           model, service, repository, handler buku
internal/config/         loader konfigurasi environment
internal/database/       koneksi PostgreSQL
internal/httpx/          helper response dan middleware HTTP
migrations/init.sql      schema awal database
Dockerfile               image build aplikasi
docker-compose.yml       orchestration app + PostgreSQL
.github/workflows/ci.yml pipeline CI
```

## Cara Kerja Singkat

1. Aplikasi membaca konfigurasi dari environment atau file `.env`.
2. Service Go membuat koneksi ke PostgreSQL.
3. User login melalui endpoint `POST /api/auth/login`.
4. Server mengembalikan JWT token.
5. Token dikirim pada header `Authorization: Bearer <token>` untuk mengakses endpoint yang diproteksi.
6. Semua response API dikembalikan dalam format JSON standar.

## Prasyarat

Sebelum menjalankan proyek ini, siapkan:

- Go 1.25 atau kompatibel dengan versi pada [go.mod](/D:/Semester%208/go-crud-docker/go.mod:1)
- Docker dan Docker Compose
- PostgreSQL jika ingin menjalankan tanpa Docker
- Postman atau curl untuk pengujian API

## Konfigurasi Environment

Template environment tersedia di [.env.example](/D:/Semester%208/go-crud-docker/.env.example:1).

Contoh isi:

```env
APP_NAME=Go Books API
APP_ENV=development
APP_PORT=8080
REQUEST_TIMEOUT_SECONDS=10
DATABASE_URL=postgres://postgres:postgres@localhost:5432/go_crud_db?sslmode=disable
JWT_SECRET=change-me
JWT_ISSUER=go-crud-docker
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=admin123
```

Penjelasan variabel utama:

- `APP_NAME`: nama aplikasi
- `APP_ENV`: environment aktif, misalnya `development` atau `production`
- `APP_PORT`: port HTTP aplikasi
- `REQUEST_TIMEOUT_SECONDS`: batas waktu request
- `DATABASE_URL`: connection string PostgreSQL
- `JWT_SECRET`: secret untuk menandatangani token
- `JWT_ISSUER`: issuer token JWT
- `ADMIN_EMAIL`: akun admin default
- `ADMIN_PASSWORD`: password admin default

## Instalasi dan Menjalankan Proyek

### Opsi 1: Menjalankan dengan Docker

Metode ini paling mudah karena database dan aplikasi dijalankan sekaligus.

1. Pastikan Docker Desktop aktif.
2. Jalankan:

```bash
docker compose up --build
```

3. API akan tersedia di:

```text
http://localhost:8080
```

Catatan:

- PostgreSQL akan dijalankan dari service `db`
- schema database dibuat dari [init.sql](/D:/Semester%208/go-crud-docker/migrations/init.sql:1)
- data PostgreSQL disimpan di volume Docker

### Opsi 2: Menjalankan tanpa Docker

1. Salin `.env.example` menjadi `.env`
2. Pastikan PostgreSQL sudah aktif
3. Buat database `go_crud_db`
4. Jalankan SQL pada `migrations/init.sql`
5. Jalankan aplikasi:

```bash
go run ./cmd/api
```

## Autentikasi

Endpoint login:

```http
POST /api/auth/login
Content-Type: application/json
```

Body request:

```json
{
  "email": "admin@example.com",
  "password": "admin123"
}
```

Jika berhasil, server mengembalikan token:

```json
{
  "success": true,
  "message": "login successful",
  "data": {
    "access_token": "your.jwt.token",
    "token_type": "Bearer",
    "expires_in": 86400,
    "user": {
      "id": "admin",
      "email": "admin@example.com",
      "role": "admin"
    }
  }
}
```

Gunakan token tersebut pada request berikutnya:

```http
Authorization: Bearer <access_token>
```

## Endpoint API

### Public Endpoint

- `GET /health`
- `POST /api/auth/login`

### Protected Endpoint

- `GET /api/auth/me`
- `POST /api/books`
- `GET /api/books`
- `GET /api/books/{id}`
- `PUT /api/books/{id}`
- `DELETE /api/books/{id}`

## Query Parameter untuk List Buku

Endpoint:

```http
GET /api/books
```

Query yang didukung:

- `page`: nomor halaman
- `page_size`: jumlah data per halaman
- `search`: pencarian di `title` atau `author`
- `author`: filter nama author
- `sort_by`: `id`, `title`, `author`, `year`, `created_at`, `updated_at`
- `sort_order`: `asc` atau `desc`

Contoh:

```http
GET /api/books?page=1&page_size=10&search=clean&author=robert&sort_by=title&sort_order=asc
```

## Contoh Request CRUD

### Membuat buku

```http
POST /api/books
Content-Type: application/json
Authorization: Bearer <token>
```

```json
{
  "title": "Clean Code",
  "author": "Robert C. Martin",
  "year": 2008
}
```

### Mengambil semua buku

```http
GET /api/books?page=1&page_size=10
Authorization: Bearer <token>
```

### Mengambil detail buku

```http
GET /api/books/1
Authorization: Bearer <token>
```

### Mengubah buku

```http
PUT /api/books/1
Content-Type: application/json
Authorization: Bearer <token>
```

```json
{
  "title": "Clean Code Revised",
  "author": "Robert C. Martin",
  "year": 2009
}
```

### Menghapus buku

```http
DELETE /api/books/1
Authorization: Bearer <token>
```

## Format Response

### Response sukses

```json
{
  "success": true,
  "message": "books fetched",
  "data": [],
  "meta": {
    "page": 1,
    "page_size": 10,
    "total": 0,
    "total_page": 0
  }
}
```

### Response error

```json
{
  "success": false,
  "error": {
    "code": "unauthorized",
    "message": "invalid or expired token"
  }
}
```

## Docker dan Perannya

### Dockerfile

[Dockerfile](/D:/Semester%208/go-crud-docker/Dockerfile:1) menggunakan multi-stage build:

- stage pertama untuk build binary Go
- stage kedua untuk image runtime yang lebih ringan

Keuntungannya:

- image lebih kecil
- proses deploy lebih konsisten
- tidak perlu install Go di server target

### Docker Compose

[docker-compose.yml](/D:/Semester%208/go-crud-docker/docker-compose.yml:1) menjalankan dua service:

- `app`: service backend Go
- `db`: service PostgreSQL

Manfaatnya:

- aplikasi dan database bisa dijalankan bersama
- environment lebih konsisten untuk development
- onboarding lebih cepat untuk anggota tim baru

## CI/CD

Workflow CI tersedia di [ci.yml](/D:/Semester%208/go-crud-docker/.github/workflows/ci.yml:1).

Saat ini pipeline melakukan:

- checkout source code
- setup Go
- `go test ./...`
- `go build ./...`

Ini adalah dasar CI. Untuk tahap berikutnya, pipeline bisa dikembangkan menjadi CD dengan:

- build Docker image
- push image ke registry
- deploy ke VPS atau cloud service

## Pengujian API

Anda bisa menguji API menggunakan:

- Postman
- curl
- Thunder Client
- Insomnia

Contoh curl login:

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"admin@example.com\",\"password\":\"admin123\"}"
```

## Pengembangan Lanjutan yang Disarankan

Jika ingin proyek ini lebih siap untuk production, tahap berikutnya yang disarankan:

- user table dan password hashing dengan `bcrypt`
- refresh token
- role-based access control
- unit test dan integration test
- graceful shutdown
- logging middleware
- CORS middleware
- database migration tool seperti `golang-migrate` atau `goose`
- OpenAPI atau Swagger documentation
- deployment workflow otomatis

## Ringkasan

`Go Books API` adalah starter backend yang cukup baik untuk belajar dan membangun service CRUD modern dengan Go. Fondasi penting seperti auth, environment config, response standardization, pagination, Docker, dan CI sudah tersedia, sehingga pengembangan berikutnya bisa lebih fokus pada kebutuhan bisnis aplikasi.

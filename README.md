<<<<<<< HEAD
# dockerized-go-books-api
Go Books Backend with JWT, PostgreSQL, and Docker
=======
# Go CRUD Books API

Backend starter berbasis Go, PostgreSQL, dan Docker untuk CRUD buku dengan JWT auth, pagination, filter, sorting, timeout request, dan konfigurasi per environment.

## Fitur

- JWT login untuk admin
- CRUD `books`
- Pagination, filter, dan sort pada endpoint list
- Response JSON standar
- Request timeout middleware
- Multi-environment config via `.env`
- Docker dan Docker Compose
- GitHub Actions CI

## Menjalankan dengan Docker

```bash
docker compose up --build
```

API berjalan di `http://localhost:8080`.

## Menjalankan tanpa Docker

1. Salin `.env.example` menjadi `.env`
2. Pastikan PostgreSQL aktif dan schema sudah dibuat
3. Jalankan:

```bash
go run ./cmd/api
```

## Auth

Login:

```http
POST /api/auth/login
Content-Type: application/json

{
  "email": "admin@example.com",
  "password": "admin123"
}
```

Gunakan token hasil login pada header:

```http
Authorization: Bearer <token>
```

## Endpoint

- `GET /health`
- `POST /api/auth/login`
- `GET /api/auth/me`
- `POST /api/books`
- `GET /api/books?page=1&page_size=10&search=clean&author=robert&sort_by=title&sort_order=asc`
- `GET /api/books/{id}`
- `PUT /api/books/{id}`
- `DELETE /api/books/{id}`

## Format Response

Sukses:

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

Gagal:

```json
{
  "success": false,
  "error": {
    "code": "unauthorized",
    "message": "invalid or expired token"
  }
}
```
>>>>>>> c8b121f (new-backend-commit)

package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"go-crud-docker/internal/auth"
	"go-crud-docker/internal/book"
	"go-crud-docker/internal/config"
	"go-crud-docker/internal/database"
	"go-crud-docker/internal/httpx"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}
	defer db.Close()

	bookRepository := book.NewRepository(db)
	bookService := book.NewService(bookRepository)
	bookHandler := book.NewHandler(bookService)

	jwtService := auth.NewJWTService(cfg.JWTSecret, cfg.JWTIssuer, 24*time.Hour)
	authService := auth.NewService(cfg.AdminEmail, cfg.AdminPassword, jwtService)
	authHandler := auth.NewHandler(authService)

	publicMux := http.NewServeMux()
	protectedMux := http.NewServeMux()

	publicMux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteSuccess(w, http.StatusOK, "service is healthy", map[string]string{
			"app_name": cfg.AppName,
			"env":      cfg.AppEnv,
		}, nil)
	})
	publicMux.HandleFunc("POST /api/auth/login", authHandler.Login)

	protectedMux.HandleFunc("GET /api/auth/me", authHandler.Me)
	protectedMux.HandleFunc("POST /api/books", bookHandler.Create)
	protectedMux.HandleFunc("GET /api/books", bookHandler.FindAll)
	protectedMux.HandleFunc("GET /api/books/{id}", bookHandler.FindByID)
	protectedMux.HandleFunc("PUT /api/books/{id}", bookHandler.Update)
	protectedMux.HandleFunc("DELETE /api/books/{id}", bookHandler.Delete)

	rootMux := http.NewServeMux()
	rootMux.Handle("/", publicMux)
	rootMux.Handle("/api/auth/me", httpx.Chain(protectedMux, auth.RequireJWT(jwtService)))
	rootMux.Handle("/api/books", httpx.Chain(protectedMux, auth.RequireJWT(jwtService)))
	rootMux.Handle("/api/books/", httpx.Chain(protectedMux, auth.RequireJWT(jwtService)))

	addr := fmt.Sprintf(":%s", cfg.AppPort)
	handler := httpx.Chain(rootMux, httpx.Recover(), httpx.Timeout(cfg.RequestTimeout))

	log.Printf("server running on port %s (%s)", cfg.AppPort, cfg.AppEnv)

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}

package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppName        string
	AppEnv         string
	AppPort        string
	DatabaseURL    string
	RequestTimeout time.Duration
	JWTSecret      string
	JWTIssuer      string
	AdminEmail     string
	AdminPassword  string
}

func Load() Config {
	appEnv := getEnv("APP_ENV", "development")
	loadEnvFiles(appEnv)
	appEnv = getEnv("APP_ENV", appEnv)

	return Config{
		AppName:        getEnv("APP_NAME", "Go CRUD Books API"),
		AppEnv:         appEnv,
		AppPort:        getEnv("APP_PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		RequestTimeout: getDurationEnv("REQUEST_TIMEOUT_SECONDS", 10),
		JWTSecret:      getEnv("JWT_SECRET", "change-me-in-production"),
		JWTIssuer:      getEnv("JWT_ISSUER", "go-crud-docker"),
		AdminEmail:     getEnv("ADMIN_EMAIL", "admin@example.com"),
		AdminPassword:  getEnv("ADMIN_PASSWORD", "admin123"),
	}
}

func loadEnvFiles(appEnv string) {
	files := []string{
		".env",
		".env.local",
		".env." + appEnv,
		".env." + appEnv + ".local",
	}

	for _, name := range files {
		loadEnvFile(name)
	}
}

func loadEnvFile(name string) {
	file, err := os.Open(filepath.Clean(name))
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" {
			continue
		}

		if _, exists := os.LookupEnv(key); exists {
			continue
		}

		_ = os.Setenv(key, value)
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func getDurationEnv(key string, fallbackSeconds int) time.Duration {
	raw := getEnv(key, strconv.Itoa(fallbackSeconds))
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds <= 0 {
		seconds = fallbackSeconds
	}

	return time.Duration(seconds) * time.Second
}

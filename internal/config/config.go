package config

import(
	"os"
)

type Config struct {
	DatabaseURL   string
	ListenAddress string
	JWTSecret     string
}

func Load() *Config {
	return &Config{
		// По умолчанию берем значения для локального запуска, 
		// но в Docker Compose они перекроются переменными окружения
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://avito:internships_is_cool@localhost:5432/booking_db?sslmode=disable"),
		ListenAddress: getEnv("LISTEN_ADDRESS", ":8080"),
		JWTSecret:     getEnv("JWT_SECRET", "very-secret-key"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

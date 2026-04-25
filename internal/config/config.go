package config

import "os"

type Config struct {
	APIBaseURL  string
	DefaultLang string
	DBPath      string
}

func Load() Config {
	return Config{
		APIBaseURL:  getEnv("DESKTOP_API_BASE_URL", "http://localhost:8080"),
		DefaultLang: getEnv("DESKTOP_DEFAULT_LANG", "ru"),
		DBPath:      getEnv("DESKTOP_DB_PATH", "./notifier.db"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

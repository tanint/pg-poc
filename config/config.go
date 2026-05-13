package config

import (
	"log"
	"os"
	"strings"
)

type Config struct {
	PublicKey string
	SecretKey string
	APIBase   string
	VaultBase string
	Port      string
	BaseURL   string // External URL (cloudflared tunnel) for return_uri
}

func Load() Config {
	loadEnvFile(".env")
	return Config{
		PublicKey: mustEnv("OMISE_PUBLIC_KEY"),
		SecretKey: mustEnv("OMISE_SECRET_KEY"),
		APIBase:   "https://api.omise.co",
		VaultBase: "https://vault.omise.co",
		Port:      getEnv("PORT", "8080"),
		BaseURL:   getEnv("BASE_URL", "http://localhost:8080"),
	}
}

func mustEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("required environment variable %s is not set", key)
	}
	return val
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func loadEnvFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("No .env file found at %s, using environment variables", path)
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			if os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
	}
}

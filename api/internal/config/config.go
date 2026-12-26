// Package config читает настройки из переменных окружения.
package config

import (
	"fmt"
	"os"
	"strings"
)

// Config — переменные окружения, без которых приложение не запустится.
// Нужна новая переменная — добавьте поле здесь и строку в Load.
type Config struct {
	AppEnv string
	Port   string

	DBHost     string
	DBPort     string
	DBDatabase string
	DBUsername string
	DBPassword string

	RedisHost     string
	RedisPort     string
	RedisPassword string
}

// Load собирает настройки и называет сразу все переменные, которых не хватает.
func Load() (Config, error) {
	var missing []string

	required := func(name string) string {
		value := os.Getenv(name)
		if value == "" {
			missing = append(missing, name)
		}
		return value
	}

	cfg := Config{
		AppEnv: optional("APP_ENV", "development"),
		Port:   optional("PORT", "3000"),

		DBHost:     required("DB_HOST"),
		DBPort:     optional("DB_PORT", "5432"),
		DBDatabase: required("DB_DATABASE"),
		DBUsername: required("DB_USERNAME"),
		DBPassword: required("DB_PASSWORD"),

		RedisHost:     required("REDIS_HOST"),
		RedisPort:     optional("REDIS_PORT", "6379"),
		RedisPassword: optional("REDIS_PASSWORD", ""),
	}

	if len(missing) > 0 {
		return Config{}, fmt.Errorf("не заданы переменные окружения: %s", strings.Join(missing, ", "))
	}
	return cfg, nil
}

func optional(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

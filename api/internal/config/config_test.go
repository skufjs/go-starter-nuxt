package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	required := map[string]string{
		"DB_HOST": "db", "DB_DATABASE": "app", "DB_USERNAME": "user", "DB_PASSWORD": "secret",
		"REDIS_HOST": "redis",
	}

	t.Run("значения по умолчанию", func(t *testing.T) {
		for name, value := range required {
			t.Setenv(name, value)
		}
		t.Setenv("PORT", "")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Port != "3000" {
			t.Errorf("Port = %q, ожидали 3000", cfg.Port)
		}
	})

	t.Run("называет все пропущенные переменные", func(t *testing.T) {
		for name := range required {
			t.Setenv(name, "")
		}

		_, err := Load()
		if err == nil {
			t.Fatal("ожидали ошибку")
		}
		for name := range required {
			if !strings.Contains(err.Error(), name) {
				t.Errorf("в ошибке нет %s: %v", name, err)
			}
		}
	})
}

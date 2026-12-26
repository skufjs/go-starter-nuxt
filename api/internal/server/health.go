package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Check — одна проверка для /health/ready.
type Check struct {
	Name string
	Ping func(ctx context.Context) error
}

type checkResult struct {
	Status string `json:"status"`
}

// live: процесс жив. Базу и Redis здесь не проверяем: перезапуск их не починит.
func (s *Server) live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ready: приложение готово принимать запросы — база и Redis отвечают.
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status, code := "ok", http.StatusOK
	details := make(map[string]checkResult, len(s.checks))

	for _, check := range s.checks {
		details[check.Name] = checkResult{Status: "up"}
		if err := ping(ctx, check); err != nil {
			slog.Error("проверка не прошла", "check", check.Name, "error", err)
			details[check.Name] = checkResult{Status: "down"}
			status, code = "error", http.StatusServiceUnavailable
		}
	}

	writeJSON(w, code, map[string]any{"status": status, "details": details})
}

// ping не ждёт дольше ctx, даже если сама проверка о ctx не знает.
func ping(ctx context.Context, check Check) error {
	result := make(chan error, 1)
	go func() { result <- check.Ping(ctx) }()

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

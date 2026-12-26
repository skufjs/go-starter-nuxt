package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	up := Check{Name: "database", Ping: func(context.Context) error { return nil }}
	down := Check{Name: "redis", Ping: func(context.Context) error { return errors.New("нет связи") }}

	tests := []struct {
		name   string
		path   string
		checks []Check
		status int
		body   string
	}{
		{"главная", "/", nil, http.StatusOK, "Hello World!"},
		{"процесс жив", "/health/live", []Check{down}, http.StatusOK, `"ok"`},
		{"всё отвечает", "/health/ready", []Check{up}, http.StatusOK, `"database":{"status":"up"}`},
		{"Redis не отвечает", "/health/ready", []Check{up, down}, http.StatusServiceUnavailable, `"redis":{"status":"down"}`},
		{"нет такой страницы", "/nope", nil, http.StatusNotFound, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)

			New(nil, nil, tt.checks...).Routes().ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Errorf("статус %d, ожидали %d", rec.Code, tt.status)
			}
			if !strings.Contains(rec.Body.String(), tt.body) {
				t.Errorf("в ответе нет %q: %s", tt.body, rec.Body)
			}
		})
	}
}

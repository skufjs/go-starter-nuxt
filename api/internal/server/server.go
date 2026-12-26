// Package server — HTTP-часть приложения: маршруты, middleware и обработчики.
package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Server хранит то, что нужно обработчикам: базу и очередь.
type Server struct {
	db     *pgxpool.Pool
	queue  *asynq.Client
	checks []Check
}

// New собирает сервер. Проверки checks выполняет /health/ready.
func New(db *pgxpool.Pool, queue *asynq.Client, checks ...Check) *Server {
	return &Server{db: db, queue: queue, checks: checks}
}

// Routes — все маршруты приложения. Аналог routes/api.php в Laravel.
func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, logRequests, middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/", s.home)
	r.Get("/health/live", s.live)
	r.Get("/health/ready", s.ready)

	return r
}

func (s *Server) home(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"message": "Hello World!"})
}

// writeJSON отвечает JSON. Удобно использовать во всех обработчиках.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("ответ не отправлен", "error", err)
	}
}

// logRequests пишет в журнал каждый запрос, кроме проверок состояния.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health/live" || r.URL.Path == "/health/ready" {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)

		status := ww.Status()
		if status == 0 {
			status = http.StatusOK
		}
		slog.Info("запрос",
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration", time.Since(start).String(),
			"request_id", middleware.GetReqID(r.Context()),
		)
	})
}

// Приложение: отвечает на HTTP-запросы и кладёт задачи в очередь.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hibiken/asynq"

	"app/internal/config"
	"app/internal/database"
	"app/internal/queue"
	"app/internal/server"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("приложение остановлено", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// ctx завершится, когда Docker пришлёт сигнал остановки
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	tasks := asynq.NewClient(queue.RedisOptions(cfg))
	defer tasks.Close()

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: server.New(db, tasks,
			server.Check{Name: "database", Ping: db.Ping},
			server.Check{Name: "redis", Ping: func(context.Context) error { return tasks.Ping() }},
		).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("приложение запущено", "port", cfg.Port, "env", cfg.AppEnv)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	// Начатые запросы доделываем, новые не берём
	slog.Info("приложение останавливается")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Worker: выполняет задачи из очереди и следит за расписанием. HTTP у него нет.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"

	"app/internal/config"
	"app/internal/database"
	"app/internal/queue"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("worker остановлен", "error", err)
		os.Exit(1)
	}
}

// handlers — обработчики задач: имя задачи и функция, которая её выполняет.
func handlers(db *pgxpool.Pool) *asynq.ServeMux {
	mux := asynq.NewServeMux()
	// mux.HandleFunc("email:welcome", sendWelcomeEmail(db))
	return mux
}

// schedule — расписание, время в UTC. Аналог routes/console.php в Laravel.
func schedule(scheduler *asynq.Scheduler) error {
	// Расписание сработает в каждой копии worker, поэтому запускайте одну
	// _, err := scheduler.Register("0 3 * * *", asynq.NewTask("cleanup", nil))
	// return err
	return nil
}

func run() error {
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

	redis := queue.RedisOptions(cfg)

	worker := asynq.NewServer(redis, asynq.Config{
		// Меньше, чем stop_grace_period в docker-compose.prod.yml. Не успевшая
		// задача вернётся в очередь
		ShutdownTimeout: 50 * time.Second,
		Logger:          queue.Logger{},
		ErrorHandler: asynq.ErrorHandlerFunc(func(_ context.Context, task *asynq.Task, err error) {
			slog.Error("задача не выполнена", "task", task.Type(), "error", err)
		}),
	})
	if err := worker.Start(handlers(db)); err != nil {
		return err
	}
	defer worker.Shutdown()

	scheduler := asynq.NewScheduler(redis, &asynq.SchedulerOpts{Logger: queue.Logger{}})
	if err := schedule(scheduler); err != nil {
		return err
	}
	if err := scheduler.Start(); err != nil {
		return err
	}
	defer scheduler.Shutdown()

	slog.Info("worker запущен", "env", cfg.AppEnv)
	<-ctx.Done()
	slog.Info("worker останавливается")
	return nil
}

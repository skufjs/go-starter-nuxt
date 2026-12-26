// Package queue подключается к очереди задач в Redis (Asynq).
package queue

import (
	"fmt"
	"log/slog"
	"net"
	"os"

	"github.com/hibiken/asynq"

	"app/internal/config"
)

// RedisOptions — подключение к Redis, общее для приложения и worker.
func RedisOptions(cfg config.Config) asynq.RedisClientOpt {
	return asynq.RedisClientOpt{
		Addr:     net.JoinHostPort(cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
	}
}

// Logger пишет сообщения Asynq в общий журнал, а не в своём формате.
type Logger struct{}

func (Logger) Debug(args ...any) { slog.Debug(fmt.Sprint(args...)) }
func (Logger) Info(args ...any)  { slog.Info(fmt.Sprint(args...)) }
func (Logger) Warn(args ...any)  { slog.Warn(fmt.Sprint(args...)) }
func (Logger) Error(args ...any) { slog.Error(fmt.Sprint(args...)) }
func (Logger) Fatal(args ...any) { slog.Error(fmt.Sprint(args...)); os.Exit(1) }

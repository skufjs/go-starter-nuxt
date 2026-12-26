// Package database подключается к PostgreSQL.
package database

import (
	"context"
	"net"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"

	"app/internal/config"
)

// Open создаёт пул соединений. Само соединение откроется при первом запросе.
func Open(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUsername, cfg.DBPassword),
		Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:   cfg.DBDatabase,
	}
	return pgxpool.New(ctx, dsn.String())
}

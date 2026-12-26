// Миграции: одна программа для разработки и production.
//
//	migrate              выполнить новые
//	migrate status       показать, какие выполнены
//	migrate down         откатить последнюю
//	migrate create ИМЯ   создать файл миграции
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"app/internal/config"
	"app/internal/database"
)

const dir = "migrations"

func main() {
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	if err := run(context.Background(), command); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка миграции:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, command string) error {
	if command == "create" {
		if len(os.Args) < 3 {
			return errors.New("укажите имя: migrate create add_users")
		}
		return goose.Create(nil, dir, os.Args[2], "sql")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := database.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS(dir))
	if errors.Is(err, goose.ErrNoMigrations) {
		fmt.Println("Миграций пока нет")
		return nil
	}
	if err != nil {
		return err
	}

	switch command {
	case "up":
		results, err := provider.Up(ctx)
		for _, result := range results {
			fmt.Println(result)
		}
		if err != nil {
			return err
		}
		fmt.Println("Миграции выполнены")
	case "down":
		result, err := provider.Down(ctx)
		if errors.Is(err, goose.ErrNoNextVersion) {
			fmt.Println("Откатывать нечего")
			return nil
		}
		if err != nil {
			return err
		}
		fmt.Println(result)
	case "status":
		statuses, err := provider.Status(ctx)
		if err != nil {
			return err
		}
		for _, status := range statuses {
			mark, applied := " ", ""
			if status.State == goose.StateApplied {
				mark, applied = "X", status.AppliedAt.Format(time.DateTime)
			}
			fmt.Printf("[%s] %s  %s\n", mark, status.Source.Path, applied)
		}
	default:
		return fmt.Errorf("неизвестная команда %q", command)
	}
	return nil
}

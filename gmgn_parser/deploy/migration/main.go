package main

import (
	"context"
	"fmt"
	"log"

	cmConfig "github.com/neversi/solana-hackaton/gmgn_parser/internal/config"
	sConfig "gitlab.owlidar.com/owl/scratch/pkg/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const migrationDir = "migrations/postgres"

func main() {
	ctx := context.Background()

	cfg := &cmConfig.Config{}
	if err := sConfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	fmt.Println("HOST:", cfg.PostgreSQL.Host, "PORT:", cfg.PostgreSQL.MasterPort)

	if err := PostgresMigrate(ctx, cfg); err != nil {
		log.Fatalf("failed to migrate: %v", err)
	}
}

// PostgresMigrate migration function for PostgresDB
func PostgresMigrate(ctx context.Context, cfg *cmConfig.Config) error {
	const op = "PostgresMigrate"

	url := dbStringConverterPg(cfg)

	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Println("can`t connect to db: ", "err", err)
		return fmt.Errorf("%s: %w", op, err)
	}
	defer conn.Close(ctx)

	if err := conn.Ping(ctx); err != nil {
		log.Println("failed ping db: ", "err", err)
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := applyPgMigrations(ctx, conn, migrationDir); err != nil {
		log.Println("can't migrate up: ", "err", err)
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// applyPgMigrations function for applying migrations using Goose
func applyPgMigrations(_ context.Context, conn *pgx.Conn, migrationsDir string) error {
	db := stdlib.OpenDB(*conn.Config())
	defer db.Close()

	return goose.Up(db, migrationsDir)
}

// dbStringConverterPg function for postgres connection string build
func dbStringConverterPg(cfg *cmConfig.Config) string {
	urlConn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s",
		cfg.PostgreSQL.LoginAdmin,
		cfg.PostgreSQL.PasswordAdmin,
		cfg.PostgreSQL.Host,
		cfg.PostgreSQL.MasterPort,
		cfg.PostgreSQL.DbName,
	)

	return urlConn
}

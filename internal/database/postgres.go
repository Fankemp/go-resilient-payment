package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Fankemp/go-resilient-payment/internal/config"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type DB struct {
	SQL *sqlx.DB
}

func NewDB(cfg *config.PostgresConfig) (*DB, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.DBName, cfg.SSLMode)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sqlxDB, err := sqlx.ConnectContext(ctx, "pgx", dsn)
	if err != nil {
		return nil, err
	}

	sqlxDB.SetMaxIdleConns(25)
	sqlxDB.SetMaxOpenConns(25)
	sqlxDB.SetConnMaxLifetime(5 * time.Minute)

	err = sqlxDB.PingContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("Failed to ping database: %w", err)
	}

	return &DB{
		SQL: sqlxDB,
	}, nil
}

func (d *DB) Migrate() error {
	driver, err := postgres.WithInstance(d.SQL.DB, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("could not create migrate driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance("file:/home/fank_emp/Dev/Golang_Projects/Retry_Idempotency-Key/internal/database/migrations", "postgres", driver)
	if err != nil {
		return fmt.Errorf("migrate init failed: %w", err)
	}

	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			log.Println("Database is up to date (no migrations to apply)")
			return nil
		}
		return fmt.Errorf("migration up failed: %w", err)
	}

	log.Println("Migrations applied successfully")
	return nil
}

func (d *DB) Close() error {
	return d.SQL.Close()
}

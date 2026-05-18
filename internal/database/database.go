package database

import (
	"database/sql"
	"fmt"
	internflow "intern-flow/db_migrations"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

const (
	DriverName                string        = "postgres"
	DirectiryDBMigrationsName string        = "db_migrations"
	MaxOpenConns              int           = 25
	MaxIdleConns              int           = 25
	MaxConnLifetime           time.Duration = 5 * time.Minute
	MaxConnIdleTime           time.Duration = 3 * time.Minute
)

type Storage struct {
	db *sql.DB
}

func InitStorage(dataSourceName string) (*Storage, error) {

	db, err := sql.Open(DriverName, dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("Failed opening database connection: %w", err)
	}

	db.SetMaxOpenConns(MaxOpenConns)
	db.SetMaxIdleConns(MaxIdleConns)
	db.SetConnMaxLifetime(MaxConnLifetime)
	db.SetConnMaxIdleTime(MaxConnIdleTime)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("Failed database ping: %w", err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) CloseStorage() error {
	return s.db.Close()
}

func (s *Storage) RunMigrations() error {

	sourceDriver, err := iofs.New(internflow.MigrationFiles, DirectiryDBMigrationsName)
	if err != nil {
		return fmt.Errorf("Failed creating migration source driver: %w", err)
	}

	dbDriver, err := postgres.WithInstance(s.db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("Failed creating migration database driver: %w", err)
	}

	migtator, err := migrate.NewWithInstance("iofs", sourceDriver, "postgres", dbDriver)
	if err != nil {
		return fmt.Errorf("Failed initializing migrator: %w", err)
	}

	if err := migtator.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("Failed runing migrations: %w", err)
	}

	return nil
}

func (s *Storage) AddUser() error {
	return s.db.Close()
}

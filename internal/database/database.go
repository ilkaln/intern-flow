package database

import (
	"database/sql"
	"fmt"
	internflow "intern-flow/db_migrations"
	"intern-flow/internal/models"
	"os"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

const (
	DriverName                string        = "postgres"
	DirectiryDBMigrationsName string        = "."
	MaxOpenConns              int           = 25
	MaxIdleConns              int           = 25
	MaxConnLifetime           time.Duration = 5 * time.Minute
	MaxConnIdleTime           time.Duration = 3 * time.Minute
)

const (
	existsQuery string = `
	SELECT EXISTS(
		SELECT datname 
		FROM pg_catalog.pg_database 
		WHERE datname = $1
	);`

	dropQuery string = `
		DROP SCHEMA public CASCADE;
	`

	createQuery string = `
		CREATE SCHEMA public;
	`
)

type Storage struct {
	db *sql.DB
}

func NewStorage(dataSourceName string) (*Storage, error) {

	db, err := sql.Open(DriverName, dataSourceName)
	if err != nil {
		return nil, models.ErrOpenConnection.Wrap(err)
	}

	db.SetMaxOpenConns(MaxOpenConns)
	db.SetMaxIdleConns(MaxIdleConns)
	db.SetConnMaxLifetime(MaxConnLifetime)
	db.SetConnMaxIdleTime(MaxConnIdleTime)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, models.ErrPing.Wrap(err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) DB() *sql.DB {
	return s.db
}

func (s *Storage) CloseStorage() error {
	return s.db.Close()
}

func (s *Storage) RunMigrations() error {

	sourceDriver, err := iofs.New(internflow.MigrationFiles, DirectiryDBMigrationsName)
	if err != nil {
		return models.ErrCreateMigrationSourceDriver.Wrap(err)
	}

	dbDriver, err := postgres.WithInstance(s.db, &postgres.Config{})
	if err != nil {
		return models.ErrCreateMigrationDatabaseDriver.Wrap(err)
	}

	migrator, err := migrate.NewWithInstance("iofs", sourceDriver, "postgres", dbDriver)
	if err != nil {
		return models.ErrInitMigrations.Wrap(err)
	}

	if err := migrator.Up(); err != nil && err != migrate.ErrNoChange {
		return models.ErrRunMigrations.Wrap(err)
	}

	return nil
}

func (s *Storage) CleanDatabase() error {

	if _, err := s.db.Exec(dropQuery); err != nil {
		return models.ErrDropSchema.Wrap(err)
	}
	if _, err := s.db.Exec(createQuery); err != nil {
		return models.ErrRecreateSchema.Wrap(err)
	}

	return nil
}

func (s *Storage) ExecuteSQLFile(fillPath string) error {
	content, err := os.ReadFile(fillPath)
	if err != nil {
		return models.ErrReadFile.Wrap(err)
	}

	if _, err = s.db.Exec(string(content)); err != nil {
		return models.ErrExecScript.Wrap(err)
	}
	return nil
}

func CheckDatabaseExists(hostURL string, dbName string) (bool, error) {
	systemDB, err := sql.Open("postgres", hostURL+"&dbname=postgres")
	if err != nil {
		return false, models.ErrConnectPrimaryPostgresInstance.Wrap(err)
	}
	defer systemDB.Close()

	var exists bool
	err = systemDB.QueryRow(existsQuery, dbName).Scan(&exists)
	if err != nil {
		return false, models.ErrExecExistenceQuery.Wrap(err)
	}

	return exists, nil
}

func CreateDatabase(hostURL string, dbName string) error {
	systemDB, err := sql.Open("postgres", hostURL+"&dbname=postgres")
	if err != nil {
		return models.ErrConnectPrimaryPostgresInstance.Wrap(err)
	}
	defer systemDB.Close()

	_, err = systemDB.Exec(fmt.Sprintf("CREATE DATABASE %s", dbName))
	if err != nil {
		return models.ErrCreationDatabase.Wrap(err)
	}

	return nil
}

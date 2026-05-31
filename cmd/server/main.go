package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"intern-flow/internal/api"
	"intern-flow/internal/database"
	"intern-flow/internal/engine"

	_ "github.com/lib/pq"
)

const (
	defaultPostgresURL = "postgres://postgres:postgres@localhost:5432/?sslmode=disable"
	defaultServerAddr  = ":8080"
)

func main() {
	// FLAGS PARSING
	dbName := flag.String("db", "", "Database name to operate on (REQUIRED)")
	action := flag.String("action", "run", "Action to perform: 'run' (start server) or 'create' (provision new DB and schema)")
	fillPath := flag.String("fill", "", "Path to the SQL script file to seed the database (only applicable with -action=create)")
	force := flag.Bool("force", false, "Force recreate/clean the database if it already exists (works with -action=create)")
	flag.Parse()

	if *dbName == "" {
		log.Fatalf("[BOOT] FATAL: database name must be provided via the -db flag. Example: -db=my_test_db")
	}

	if *fillPath != "" && *action != "create" {
		log.Fatalf("[BOOT] FATAL: the -fill flag can only be used in conjunction with -action=create to prevent accidental data duplication")
	}

	// DET INFO
	pgHostURL := os.Getenv("PG_HOST_URL")
	if pgHostURL == "" {
		pgHostURL = defaultPostgresURL
	}

	allowedOrigin := os.Getenv("ALLOWED_ORIGIN")
	serverAddr := os.Getenv("SERVER_ADDR")
	if serverAddr == "" {
		serverAddr = defaultServerAddr
	}

	// DB CREATION
	if *action == "create" {
		log.Printf("[DATABASE] INFO: checking database '%s' existence", *dbName)

		exists, err := database.CheckDatabaseExists(pgHostURL, *dbName)
		if err != nil {
			log.Fatalf("[DATABASE] FATAL: failed to check database existence: %v", err)
		}

		if exists {
			if !*force {
				log.Fatalf("[DATABASE] FATAL: database '%s' already exists. Use -force flag to overwrite it or change -action.", *dbName)
			}
			log.Printf("[DATABASE] INFO: database '%s' already exists, -force flag detected. Proceeding to wipe schema...", *dbName)
		} else {
			if err := database.CreateDatabase(pgHostURL, *dbName); err != nil {
				log.Fatalf("[DATABASE] FATAL: failed to create database '%s' from scratch: %v", *dbName, err)
			}
			log.Printf("[DATABASE] INFO: database '%s' was successfully created from scratch", *dbName)
		}
	}

	// INIT STORAGE
	storage, err := database.NewStorage(fmt.Sprintf("%s&dbname=%s", pgHostURL, *dbName))
	if err != nil {
		log.Fatalf("[DATABASE] FATAL: failed to initialize storage for database '%s': %v", *dbName, err)
	}
	defer storage.CloseStorage()

	// CLEANING
	if *action == "create" && *force {
		log.Println("[DATABASE] INFO: purging old schema to clear dirty migration states...")
		if err := storage.CleanDatabase(); err != nil {
			log.Fatalf("[DATABASE] FATAL: failed to clean database: %v", err)
		}
		log.Println("[DATABASE] INFO: schema successfully cleaned")
	}

	// RUN MIGRATIONS
	log.Println("[MIGRATION] INFO: checking database schema state via embedded iofs...")
	if err := storage.RunMigrations(); err != nil {
		log.Fatalf("[MIGRATION] FATAL: schema migration failed: %v", err)
	}
	log.Println("[MIGRATION] INFO: migrations successfully verified and applied")

	// EXECUTE FILL FILE
	if *action == "create" && *fillPath != "" {
		log.Printf("[DATABASE] INFO: applying SQL script from file: %s", *fillPath)
		if err := storage.ExecuteSQLFile(*fillPath); err != nil {
			log.Fatalf("[DATABASE] FATAL: SQL fill script '%s' failed: %v", *fillPath, err)
		}
		log.Printf("[DATABASE] INFO: SQL script '%s' was successfully applied", *fillPath)
	}

	// INIT ENGINE & SERVER
	eng := engine.NewEngine(storage)
	server := api.NewServer(eng, allowedOrigin)

	// RUN SERVER
	go func() {
		log.Printf("[SERVER] INFO: server is running on %s (connected to database: %s)", serverAddr, *dbName)
		if err := server.Start(serverAddr); err != nil {
			log.Fatalf("[SERVER] FATAL: network server crashed: %v", err)
		}
	}()

	// FINISHING
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("[SERVER] INFO: shutdown signal received, terminating application gracefully")
}

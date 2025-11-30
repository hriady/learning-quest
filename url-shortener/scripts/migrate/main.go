package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/hriady/url-shortener/internal/config"
)

func main() {
	var (
		action     string
		configPath string
		name       string
		version    int
		steps      int
	)

	flag.StringVar(&action, "action", "", "Migration action: up, down, create, version, force, goto")
	flag.StringVar(&configPath, "config", "", "Path to config file (uses APP_ENV if empty)")
	flag.StringVar(&name, "name", "", "Migration name (for create action)")
	flag.IntVar(&version, "version", 0, "Migration version (for force/goto actions)")
	flag.IntVar(&steps, "steps", 1, "Number of migrations to run (for down action)")
	flag.Parse()

	if action == "" {
		flag.Usage()
		log.Fatal("action is required")
	}

	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	migrationsPath := "file://migrations"
	dbURL := cfg.Database.MigrationURL()
	fmt.Println(dbURL)

	switch action {
	case "up":
		runMigrateUp(migrationsPath, dbURL)
	case "down":
		runMigrateDown(migrationsPath, dbURL, steps)
	case "create":
		if name == "" {
			log.Fatal("name is required for create action")
		}
		createMigration(name)
	case "version":
		showVersion(migrationsPath, dbURL)
	case "force":
		if version == 0 {
			log.Fatal("version is required for force action")
		}
		forceMigration(migrationsPath, dbURL, version)
	case "goto":
		if version == 0 {
			log.Fatal("version is required for goto action")
		}
		gotoMigration(migrationsPath, dbURL, uint(version))
	default:
		log.Fatalf("Unknown action: %s", action)
	}
}

func runMigrateUp(migrationsPath, dbURL string) {
	m, err := migrate.New(migrationsPath, dbURL)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	version, dirty, _ := m.Version()
	fmt.Printf("✅ Migrations applied successfully. Current version: %d (dirty: %v)\n", version, dirty)
}

func runMigrateDown(migrationsPath, dbURL string, steps int) {
	m, err := migrate.New(migrationsPath, dbURL)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer m.Close()

	if err := m.Steps(-steps); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Failed to rollback migrations: %v", err)
	}

	version, dirty, _ := m.Version()
	fmt.Printf("✅ Rolled back %d migration(s). Current version: %d (dirty: %v)\n", steps, version, dirty)
}

func createMigration(name string) {
	log.Printf("Creating migration: %s", name)
	log.Println("Run: migrate create -ext sql -dir migrations -seq " + name)
	log.Println("Or use: make migrate-create NAME=" + name)
}

func showVersion(migrationsPath, dbURL string) {
	m, err := migrate.New(migrationsPath, dbURL)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer m.Close()

	version, dirty, err := m.Version()
	if err != nil {
		log.Fatalf("Failed to get version: %v", err)
	}

	fmt.Printf("Current version: %d (dirty: %v)\n", version, dirty)
}

func forceMigration(migrationsPath, dbURL string, version int) {
	m, err := migrate.New(migrationsPath, dbURL)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer m.Close()

	if err := m.Force(version); err != nil {
		log.Fatalf("Failed to force version: %v", err)
	}

	fmt.Printf("✅ Forced migration version to: %d\n", version)
}

func gotoMigration(migrationsPath, dbURL string, version uint) {
	m, err := migrate.New(migrationsPath, dbURL)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer m.Close()

	if err := m.Migrate(version); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Failed to migrate to version %d: %v", version, err)
	}

	fmt.Printf("✅ Migrated to version: %d\n", version)
}

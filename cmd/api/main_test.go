package main

import (
	"log"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/jmoiron/sqlx" // Added this line
	"github.com/thescarletmanuka/tempo/internal/data"
)

func TestMain(m *testing.M) {
	// Set the database url for the tests
	os.Setenv("DATABASE_URL", "postgres://user:password@localhost:5432/tempo?sslmode=disable")

	// Start docker-compose services
	cmd := exec.Command("docker-compose", "up", "-d", "postgres", "flyway")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("Failed to start docker-compose: %v", err)
	}

	// Wait for the database to be ready
	var sqlxDB *sqlx.DB
	var err error
	for i := 0; i < 30; i++ {
		sqlxDB, err = data.ConnectDB()
		if err == nil {
			break
		}
		time.Sleep(1 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer sqlxDB.Close()

	// Run tests
	exitCode := m.Run()

	// Stop docker-compose services
	cmd = exec.Command("docker-compose", "down")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("Failed to stop docker-compose: %v", err)
	}

	os.Exit(exitCode)
}

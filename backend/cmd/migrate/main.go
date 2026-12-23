package main

import (
	"errors"
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"os"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL required")
		os.Exit(1)
	}
	m, e := migrate.New("file://migrations", url)
	if e != nil {
		fmt.Fprintln(os.Stderr, "migration setup failed")
		os.Exit(1)
	}
	defer m.Close()
	e = m.Up()
	if e != nil && !errors.Is(e, migrate.ErrNoChange) {
		fmt.Fprintln(os.Stderr, "migration failed")
		os.Exit(1)
	}
	fmt.Println("schema current")
}

package main

import (
	"context"
	"fmt"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/config"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	"os"
	"time"
)

func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "admin bootstrap failed:", e)
		os.Exit(1)
	}
}
func run() error {
	username, password := os.Getenv("ADMIN_USERNAME"), os.Getenv("ADMIN_PASSWORD")
	if username == "" || password == "" {
		return fmt.Errorf("ADMIN_USERNAME and ADMIN_PASSWORD required")
	}
	c, e := config.Load()
	if e != nil {
		return e
	}
	db, e := config.Open(c)
	if e != nil {
		return fmt.Errorf("database unavailable")
	}
	sql, e := db.DB()
	if e != nil {
		return e
	}
	defer sql.Close()
	hash, e := (auth.Passwords{}).Hash(password)
	if e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if e = (postgres.AuthStore{DB: db}).Bootstrap(ctx, username, hash); e != nil {
		return fmt.Errorf("cannot provision owner; bootstrap requires empty user store")
	}
	fmt.Println("owner created")
	return nil
}

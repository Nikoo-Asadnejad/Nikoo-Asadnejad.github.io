package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/seed"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/config"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	"os"
	"time"
)

func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "seed failed:", e)
		os.Exit(1)
	}
}
func run() error {
	path := "seed/content.json"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	var input seed.Content
	if e = json.Unmarshal(raw, &input); e != nil {
		return e
	}
	c, e := config.Load()
	if e != nil {
		return e
	}
	db, e := config.Open(c)
	if e != nil {
		return fmt.Errorf("database configuration failed")
	}
	sql, e := db.DB()
	if e != nil {
		return e
	}
	defer sql.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if e = (seed.ImportHandler{UOW: postgres.Store{DB: db}}).Handle(ctx, input); e != nil {
		return e
	}
	fmt.Println("Content import complete (existing records preserved)")
	return nil
}

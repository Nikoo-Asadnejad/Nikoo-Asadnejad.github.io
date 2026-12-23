package main

import (
	"context"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/cache"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/config"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/markdown"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/notifications"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	httpapi "github.com/Nikoo-Asadnejad/portfolio/backend/internal/transport/http"
	"github.com/redis/go-redis/v9"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if e := run(log); e != nil {
		log.Error("api stopped", "error", e.Error())
		os.Exit(1)
	}
}
func run(log *slog.Logger) error {
	c, e := config.Load()
	if e != nil {
		return e
	}
	db, e := config.Open(c)
	if e != nil {
		return errors.New("database configuration failed")
	}
	sql, e := db.DB()
	if e != nil {
		return errors.New("database unavailable")
	}
	defer sql.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	start, cancel := context.WithTimeout(ctx, 10*time.Second)
	e = sql.PingContext(start)
	cancel()
	if e != nil {
		return errors.New("database unavailable at startup")
	}
	opt, e := redis.ParseURL(c.RedisURL)
	if e != nil {
		return errors.New("invalid REDIS_URL")
	}
	opt.DialTimeout = 500 * time.Millisecond
	opt.ReadTimeout = 500 * time.Millisecond
	opt.WriteTimeout = 500 * time.Millisecond
	opt.MaxRetries = -1
	client := redis.NewClient(opt)
	defer client.Close()
	rc := cache.Redis{Client: client}
	store := postgres.Store{DB: db}
	worker := notifications.Worker{Store: store, Cache: rc, Sender: notifications.SMTP{Addr: c.SMTPAddr, User: c.SMTPUser, Password: c.SMTPPassword, From: c.MailFrom, To: c.MailTo}, Log: log, NotificationsEnabled: c.SMTPAddr != "" && c.MailFrom != "" && c.MailTo != ""}
	if !worker.NotificationsEnabled {
		log.Info("notifications queued; SMTP not configured")
	}
	done := make(chan struct{})
	go func() { defer close(done); worker.Run(ctx) }()
	defer func() { stop(); <-done }()
	settings := routes(postgres.Reader{DB: db, Parser: markdown.Parser{}}, store, rc, sql, c.CacheTTL)
	settings.AllowedOrigins = c.Origins
	settings.Log = log
	settings.Timeout = c.RequestTimeout
	handler := httpapi.New(settings)
	srv := &http.Server{Addr: ":" + c.HTTPPort, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10}
	errs := make(chan error, 1)
	go func() { errs <- srv.ListenAndServe() }()
	log.Info("api listening", "port", c.HTTPPort)
	select {
	case e := <-errs:
		if !errors.Is(e, http.ErrServerClosed) {
			return errors.New("HTTP server failed")
		}
		return nil
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

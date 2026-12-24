package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	assetapp "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/assets"
	appauth "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/auth"
	userapp "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/user"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	assetinfra "github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/assets"
	authinfra "github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/cache"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/config"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/markdown"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/notifications"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/publishing"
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
	tokenAdapter, e := authinfra.Load(os.Getenv("JWT_PRIVATE_KEY_FILE"), os.Getenv("JWT_PUBLIC_KEY_FILE"), os.Getenv("JWT_ISSUER"), os.Getenv("JWT_AUDIENCE"), os.Getenv("JWT_KEY_ID"))
	if e != nil {
		return e
	}
	authStore := postgres.AuthStore{DB: db}
	var tokens appauth.Tokens
	if tokenAdapter != nil {
		tokens = tokenAdapter
	}
	randomPassword := make([]byte, 32)
	if _, e = rand.Read(randomPassword); e != nil {
		return e
	}
	passwords := authinfra.Passwords{}
	dummy, e := passwords.Hash(base64.RawStdEncoding.EncodeToString(randomPassword))
	if e != nil {
		return e
	}
	settings.Account = httpapi.AccountEndpoints{Me: (appauth.MeHandler{UOW: store}).Handle, ChangePassword: (appauth.ChangePasswordHandler{UOW: store, Passwords: passwords, Hasher: passwords}).Handle, LogoutAll: (appauth.LogoutAllHandler{UOW: store}).Handle, ResetPassword: (userapp.ResetPasswordHandler{UOW: store, Passwords: passwords}).Handle}
	csrfSecret := []byte(os.Getenv("CSRF_SECRET"))
	if tokenAdapter != nil && len(csrfSecret) < 32 {
		return errors.New("CSRF_SECRET must contain at least 32 bytes")
	}
	settings.Auth = httpapi.AuthEndpoints{CSRFSecret: csrfSecret, SecureCookies: os.Getenv("COOKIE_SECURE") != "false", Origins: c.Origins, Refresh: (appauth.RefreshHandler{Store: authStore, Tokens: tokens}).Handle, CookieLogout: (appauth.CookieLogoutHandler{Store: authStore}).Handle, Login: (appauth.LoginHandler{Store: authStore, Tokens: tokens, Passwords: passwords, DummyHash: dummy, TTL: 15 * time.Minute}).Handle, Authenticate: (appauth.AuthenticateHandler{Store: authStore, Tokens: tokens}).Handle, Logout: (appauth.LogoutHandler{Store: authStore}).Handle}
	reader := postgres.Reader{DB: db}
	settings.RecordRejection = reader.RecordRejection
	settings.Operations = httpapi.OperationsEndpoints{Upload: (assetapp.UploadHandler{Store: assetinfra.Files{Directory: os.Getenv("ASSET_DIRECTORY"), PublicBase: os.Getenv("ASSET_PUBLIC_BASE_URL"), Metadata: reader}}).Handle, Publishing: func(ctx context.Context) (any, error) {
		if e := security.Require(ctx, "profile.read"); e != nil {
			return nil, e
		}
		return reader.PublishingJobs(ctx)
	}}
	publishingDone := make(chan struct{})
	go func() {
		defer close(publishingDone)
		(publishing.Worker{Store: store, URL: os.Getenv("BUILD_WEBHOOK_URL"), Secret: os.Getenv("BUILD_WEBHOOK_SECRET")}).Run(ctx)
	}()
	defer func() { stop(); <-publishingDone }()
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

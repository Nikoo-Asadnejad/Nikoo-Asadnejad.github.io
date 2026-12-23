package config

import (
	"errors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL, RedisURL, HTTPPort, SMTPAddr, SMTPUser, SMTPPassword, MailFrom, MailTo string
	Origins                                                                             []string
	CacheTTL, RequestTimeout                                                            time.Duration
	DBMaxConnections                                                                    int
}

func value(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func Load() (Config, error) {
	c := Config{DatabaseURL: os.Getenv("DATABASE_URL"), RedisURL: value("REDIS_URL", "redis://localhost:6379/0"), HTTPPort: value("HTTP_PORT", "8080"), SMTPAddr: os.Getenv("SMTP_ADDR"), SMTPUser: os.Getenv("SMTP_USER"), SMTPPassword: os.Getenv("SMTP_PASSWORD"), MailFrom: os.Getenv("MAIL_FROM"), MailTo: os.Getenv("MAIL_TO"), Origins: strings.Split(value("ALLOWED_ORIGINS", "http://localhost:3000"), ",")}
	var e error
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if c.CacheTTL, e = time.ParseDuration(value("CACHE_TTL", "5m")); e != nil || c.CacheTTL <= 0 {
		return c, errors.New("invalid CACHE_TTL")
	}
	if c.RequestTimeout, e = time.ParseDuration(value("REQUEST_TIMEOUT", "10s")); e != nil || c.RequestTimeout <= 0 {
		return c, errors.New("invalid REQUEST_TIMEOUT")
	}
	if c.DBMaxConnections, e = strconv.Atoi(value("DB_MAX_CONNECTIONS", "10")); e != nil || c.DBMaxConnections < 1 {
		return c, errors.New("invalid DB_MAX_CONNECTIONS")
	}
	for i := range c.Origins {
		c.Origins[i] = strings.TrimSpace(c.Origins[i])
	}
	return c, nil
}
func Open(c Config) (*gorm.DB, error) {
	db, e := gorm.Open(postgres.Open(c.DatabaseURL), &gorm.Config{TranslateError: true, Logger: logger.Default.LogMode(logger.Silent), DisableAutomaticPing: true})
	if e != nil {
		return nil, e
	}
	sql, e := db.DB()
	if e != nil {
		return nil, e
	}
	sql.SetMaxOpenConns(c.DBMaxConnections)
	sql.SetMaxIdleConns(min(5, c.DBMaxConnections))
	sql.SetConnMaxLifetime(10 * time.Minute)
	return db, nil
}

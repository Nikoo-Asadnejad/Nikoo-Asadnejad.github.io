package notifications

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	"log/slog"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

type Sender interface {
	Send(context.Context, postgres.InquiryRow) error
}
type SMTP struct{ Addr, User, Password, From, To string }

func (s SMTP) Send(ctx context.Context, i postgres.InquiryRow) error {
	if s.Addr == "" || s.From == "" || s.To == "" {
		return errors.New("SMTP not configured")
	}
	host, _, e := net.SplitHostPort(s.Addr)
	if e != nil {
		return e
	}
	for _, x := range []string{s.From, s.To, i.Email} {
		a, e := mail.ParseAddress(x)
		if e != nil || a.Address != x || strings.ContainsAny(x, "\r\n") {
			return errors.New("invalid mail address")
		}
	}
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, e := d.DialContext(ctx, "tcp", s.Addr)
	if e != nil {
		return e
	}
	defer conn.Close()
	deadline := time.Now().Add(20 * time.Second)
	if v, ok := ctx.Deadline(); ok && v.Before(deadline) {
		deadline = v
	}
	_ = conn.SetDeadline(deadline)
	client, e := smtp.NewClient(conn, host)
	if e != nil {
		return e
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); ok {
		if e = client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); e != nil {
			return e
		}
	} else {
		return errors.New("SMTP TLS required")
	}
	if s.User != "" {
		if e = client.Auth(smtp.PlainAuth("", s.User, s.Password, host)); e != nil {
			return e
		}
	}
	if e = client.Mail(s.From); e != nil {
		return e
	}
	if e = client.Rcpt(s.To); e != nil {
		return e
	}
	w, e := client.Data()
	if e != nil {
		return e
	}
	body := fmt.Sprintf("From: %s\r\nTo: %s\r\nReply-To: %s\r\nSubject: Website inquiry\r\nMessage-ID: <%s@%s>\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nName: %s\r\nSubject: %s\r\n\r\n%s\r\n", s.From, s.To, i.Email, i.ID, host, i.Name, i.Subject, i.Message)
	if _, e = w.Write([]byte(body)); e != nil {
		return e
	}
	return w.Close()
}

type Worker struct {
	Store                postgres.Store
	Cache                ports.Cache
	Sender               Sender
	Log                  *slog.Logger
	NotificationsEnabled bool
}

func (w Worker) One(ctx context.Context, table string) bool {
	job, e := w.Store.Claim(ctx, table)
	if e != nil {
		w.Log.Warn("job claim failed", "queue", table)
		return false
	}
	if job == nil {
		return false
	}
	run, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if table == "cache_invalidation_jobs" {
		e = w.Cache.Invalidate(run)
	} else {
		var i postgres.InquiryRow
		i, e = w.Store.Inquiry(run, job.InquiryID)
		if e == nil {
			e = w.Sender.Send(run, i)
		}
	}
	if e != nil {
		w.Log.Warn("job attempt failed", "queue", table, "job_id", job.ID)
	}
	finish, done := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer done()
	if err := w.Store.Finish(finish, table, job, e == nil); err != nil {
		w.Log.Warn("job acknowledgement failed", "queue", table)
	}
	return true
}
func (w Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	prune := time.NewTicker(time.Hour)
	defer prune.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-prune.C:
			_ = w.Store.Prune(ctx)
		case <-ticker.C:
			for n := 0; n < 10 && ctx.Err() == nil; n++ {
				if !w.One(ctx, "cache_invalidation_jobs") {
					break
				}
			}
			if w.NotificationsEnabled {
				for n := 0; n < 5 && ctx.Err() == nil; n++ {
					if !w.One(ctx, "notification_jobs") {
						break
					}
				}
			}
		}
	}
}

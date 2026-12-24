package publishing

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Worker struct {
	Store       postgres.Store
	URL, Secret string
}

func (w Worker) Run(ctx context.Context) {
	u, e := url.Parse(w.URL)
	if e != nil || u.Scheme != "https" || u.Host == "" {
		return
	}
	client := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	timer := time.NewTicker(2 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			x, e := w.Store.ClaimPublish(ctx)
			if e != nil || x == nil {
				continue
			}
			body, _ := json.Marshal(map[string]string{"generation": string(x.Generation)})
			req, e := http.NewRequestWithContext(ctx, "POST", w.URL, bytes.NewReader(body))
			if e != nil {
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", string(x.Generation))
			if w.Secret != "" {
				req.Header.Set("Authorization", "Bearer "+w.Secret)
			}
			response, e := client.Do(req)
			success := e == nil && response.StatusCode >= 200 && response.StatusCode < 300
			if response != nil {
				_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
				_ = response.Body.Close()
			}
			_ = w.Store.FinishPublish(ctx, *x, success)
		}
	}
}

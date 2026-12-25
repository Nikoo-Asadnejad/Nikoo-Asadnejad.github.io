package inquiry

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/inquiry"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"strings"
)

type SubmitCommand struct{ Name, Email, Subject, Message, IdempotencyKey string }
type SubmitHandler struct{ UOW ports.UnitOfWork }

func (c SubmitHandler) Handle(ctx context.Context, input SubmitCommand) (s.ID, error) {
	key := strings.TrimSpace(input.IdempotencyKey)
	if len(key) > 128 {
		return 0, s.Invalid("idempotency key too long")
	}
	var id s.ID
	err := c.UOW.Within(ctx, func(w ports.Work) error {
		allocated, e := w.NextID(ctx)
		if e != nil {
			return e
		}
		i, e := inquiry.Create(allocated, input.Name, input.Email, input.Subject, input.Message)
		if e != nil {
			return e
		}
		b, _ := json.Marshal([]string{i.Name, i.Email, i.Subject, i.Message})
		h := sha256.Sum256(b)
		fp := hex.EncodeToString(h[:])
		id = i.ID
		if key != "" {
			old, e := w.FindIdempotency(ctx, key)
			if e != nil && !errors.Is(e, s.ErrNotFound) {
				return e
			}
			if old != nil {
				if old.Fingerprint != fp {
					return s.ErrConflict
				}
				id = old.InquiryID
				return nil
			}
		}
		if e := w.Inquiries().Add(ctx, i); e != nil {
			return e
		}
		if key != "" {
			if e := w.RecordIdempotency(ctx, key, ports.Idempotency{Fingerprint: fp, InquiryID: i.ID}); e != nil {
				return e
			}
		}
		return w.EnqueueNotification(ctx, i.ID)
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

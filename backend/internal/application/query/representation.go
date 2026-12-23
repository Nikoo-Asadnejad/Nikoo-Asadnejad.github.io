package query

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"
)

// PublicRepresentation centralizes public response freshness. Transport writes the HTTP headers.
type Representation struct {
	Body   []byte
	ETag   string
	MaxAge time.Duration
}

func PublicRepresentation(v any) (Representation, error) {
	body, err := json.Marshal(v)
	if err != nil {
		return Representation{}, err
	}
	return Representation{Body: body, ETag: fmt.Sprintf(`"%x"`, sha256.Sum256(body)), MaxAge: 30 * time.Second}, nil
}

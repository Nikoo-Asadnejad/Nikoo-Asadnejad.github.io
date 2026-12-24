package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"golang.org/x/crypto/argon2"
	"strings"
)

// Fixed, encoded Argon2id parameters. Benchmark before changing this policy.
type Passwords struct{}

func (Passwords) Hash(password string) (string, error) {
	if len(password) < 12 || len(password) > 1024 {
		return "", s.Invalid("password must contain 12 to 1024 bytes")
	}
	salt := make([]byte, 16)
	if _, e := rand.Read(salt); e != nil {
		return "", s.ErrUnavailable
	}
	hash := argon2.IDKey([]byte(password), salt, 2, 19456, 1, 32)
	return "$argon2id$v=19$m=19456,t=2,p=1$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(hash), nil
}
func (Passwords) Verify(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" || parts[3] != "m=19456,t=2,p=1" || len(password) > 1024 {
		return false
	}
	salt, e := base64.RawStdEncoding.DecodeString(parts[4])
	if e != nil || len(salt) != 16 {
		return false
	}
	want, e := base64.RawStdEncoding.DecodeString(parts[5])
	if e != nil || len(want) != 32 {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, 2, 19456, 1, 32)
	return subtle.ConstantTimeCompare(want, got) == 1
}

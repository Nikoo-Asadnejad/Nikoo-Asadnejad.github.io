package auth

import (
	"crypto/rand"
	"crypto/rsa"
	app "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"github.com/golang-jwt/jwt/v5"
	"testing"
	"time"
)

func TestJWTValidationAndRoundTrip(t *testing.T) {
	key, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	j := JWT{Private: key, Public: &key.PublicKey, Issuer: "portfolio-test", Audience: "admin-test", KeyID: "test"}
	in := app.Claims{UserID: testutil.NewID(), SessionID: testutil.NewID(), AuthVersion: 1, ExpiresAt: time.Now().Add(time.Minute)}
	raw, e := j.Issue(in)
	if e != nil {
		t.Fatal(e)
	}
	got, e := j.Verify(raw)
	if e != nil || got.UserID != in.UserID || got.SessionID != in.SessionID {
		t.Fatal(e)
	}
	other := j
	other.Audience = "wrong"
	if _, e = other.Verify(raw); e == nil {
		t.Fatal("wrong audience accepted")
	}
	other = j
	other.Issuer = "wrong"
	if _, e = other.Verify(raw); e == nil {
		t.Fatal("wrong issuer accepted")
	}
	in.ExpiresAt = time.Now().Add(-time.Minute)
	raw, _ = j.Issue(in)
	if _, e = j.Verify(raw); e == nil {
		t.Fatal("expired token accepted")
	}
	wrongType := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.RegisteredClaims{Issuer: j.Issuer, Subject: in.UserID.String(), Audience: jwt.ClaimStrings{j.Audience}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))})
	wrongType.Header["kid"] = j.KeyID
	raw, _ = wrongType.SignedString(key)
	if _, e = j.Verify(raw); e == nil {
		t.Fatal("wrong token type accepted")
	}
}
func TestArgon2PasswordRoundTrip(t *testing.T) {
	p := Passwords{}
	hash, e := p.Hash(" example password ")
	if e != nil {
		t.Fatal(e)
	}
	if !p.Verify(hash, " example password ") || p.Verify(hash, "example password") {
		t.Fatal("password normalization occurred")
	}
	if p.Verify("malformed", "x") {
		t.Fatal("malformed verifier accepted")
	}
}

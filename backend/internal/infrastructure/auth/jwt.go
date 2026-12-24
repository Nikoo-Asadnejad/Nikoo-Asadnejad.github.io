package auth

import (
	"crypto/rsa"
	"fmt"
	app "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/auth"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/golang-jwt/jwt/v5"
	"os"
	"time"
)

type JWT struct {
	Private                 *rsa.PrivateKey
	Public                  *rsa.PublicKey
	Issuer, Audience, KeyID string
}
type claims struct {
	jwt.RegisteredClaims
	SessionID   s.ID  `json:"sid"`
	AuthVersion int64 `json:"auth_version"`
}

func Load(privatePath, publicPath, issuer, audience, kid string) (*JWT, error) {
	if privatePath == "" && publicPath == "" {
		return nil, nil
	}
	if privatePath == "" || publicPath == "" || issuer == "" || audience == "" || kid == "" {
		return nil, fmt.Errorf("complete JWT configuration required")
	}
	b, e := os.ReadFile(privatePath)
	if e != nil {
		return nil, fmt.Errorf("cannot read signing key")
	}
	private, e := jwt.ParseRSAPrivateKeyFromPEM(b)
	if e != nil || private.N.BitLen() < 2048 {
		return nil, fmt.Errorf("invalid signing key")
	}
	b, e = os.ReadFile(publicPath)
	if e != nil {
		return nil, fmt.Errorf("cannot read verification key")
	}
	public, e := jwt.ParseRSAPublicKeyFromPEM(b)
	if e != nil || public.N.Cmp(private.N) != 0 || public.E != private.E {
		return nil, fmt.Errorf("verification key does not match")
	}
	return &JWT{private, public, issuer, audience, kid}, nil
}
func (j *JWT) Issue(c app.Claims) (string, error) {
	now := time.Now().UTC()
	v := claims{RegisteredClaims: jwt.RegisteredClaims{Issuer: j.Issuer, Audience: jwt.ClaimStrings{j.Audience}, Subject: string(c.UserID), ID: string(s.NewID()), IssuedAt: jwt.NewNumericDate(now), NotBefore: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(c.ExpiresAt)}, SessionID: c.SessionID, AuthVersion: c.AuthVersion}
	t := jwt.NewWithClaims(jwt.SigningMethodRS256, v)
	t.Header["typ"] = "at+jwt"
	t.Header["kid"] = j.KeyID
	return t.SignedString(j.Private)
}
func (j *JWT) Verify(raw string) (app.Claims, error) {
	var c claims
	t, e := jwt.ParseWithClaims(raw, &c, func(t *jwt.Token) (any, error) {
		if t.Header["typ"] != "at+jwt" || t.Header["kid"] != j.KeyID {
			return nil, s.ErrUnauthorized
		}
		return j.Public, nil
	}, jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer(j.Issuer), jwt.WithAudience(j.Audience), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithLeeway(30*time.Second))
	if e != nil || !t.Valid || c.IssuedAt == nil || c.NotBefore == nil || !s.ID(c.Subject).Valid() || !s.ID(c.ID).Valid() || !c.SessionID.Valid() || c.AuthVersion < 1 {
		return app.Claims{}, s.ErrUnauthorized
	}
	return app.Claims{UserID: s.ID(c.Subject), SessionID: c.SessionID, AuthVersion: c.AuthVersion, ExpiresAt: c.ExpiresAt.Time}, nil
}

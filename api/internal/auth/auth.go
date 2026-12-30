package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

type User struct {
	SupabaseID string
	ID         string
	Email      string
	Token      string
	IsTestUser bool
}

var TestModeUser = User{
	SupabaseID: "00000000-0000-0000-0000-000000000001",
	Email:      "dev@generatenu.test",
	IsTestUser: true,
}

var ErrInvalidToken = errors.New("invalid or expired token")

type ctxKey struct{}

func WithUser(ctx context.Context, u *User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

func UserFromContext(ctx context.Context) (*User, bool) {
	u, ok := ctx.Value(ctxKey{}).(*User)
	return u, ok && u != nil
}

type Authenticator interface {
	Authenticate(ctx context.Context, authorization string) (*User, error)
}

type TestModeAuthenticator struct{}

func (TestModeAuthenticator) Authenticate(context.Context, string) (*User, error) {
	u := TestModeUser
	return &u, nil
}

type SupabaseAuthenticator struct {
	keys   keyfunc.Keyfunc
	issuer string
}

func NewSupabaseAuthenticator(ctx context.Context, supabaseURL string) (*SupabaseAuthenticator, error) {
	issuer := supabaseURL + "/auth/v1"
	keys, err := keyfunc.NewDefaultCtx(ctx, []string{issuer + "/.well-known/jwks.json"})
	if err != nil {
		return nil, fmt.Errorf("loading Supabase JWKS: %w", err)
	}
	return &SupabaseAuthenticator{keys: keys, issuer: issuer}, nil
}

type claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func (a *SupabaseAuthenticator) Authenticate(ctx context.Context, authorization string) (*User, error) {
	token, ok := strings.CutPrefix(authorization, "Bearer ")
	if !ok || strings.TrimSpace(token) == "" {
		return nil, ErrInvalidToken
	}
	token = strings.TrimSpace(token)

	var c claims
	_, err := jwt.ParseWithClaims(token, &c, a.keys.KeyfuncCtx(ctx),
		jwt.WithValidMethods([]string{"ES256", "RS256"}),
		jwt.WithIssuer(a.issuer),
		jwt.WithAudience("authenticated"),
		jwt.WithExpirationRequired(),
	)
	if err != nil || c.Subject == "" {
		return nil, ErrInvalidToken
	}
	return &User{SupabaseID: c.Subject, Email: c.Email, Token: token}, nil
}

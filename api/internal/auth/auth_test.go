package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const kid = "test-key"

func jwksServer(t *testing.T, key *ecdsa.PrivateKey) *httptest.Server {
	t.Helper()
	pub, err := key.PublicKey.Bytes() // 0x04 || X || Y
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	body, _ := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kty": "EC", "crv": "P-256", "alg": "ES256", "use": "sig", "kid": kid,
		"x": b64(pub[1:33]), "y": b64(pub[33:]),
	}}})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/v1/.well-known/jwks.json" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func sign(t *testing.T, key *ecdsa.PrivateKey, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSupabaseAuthenticator(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	otherKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	srv := jwksServer(t, key)

	ctx := context.Background()
	a, err := NewSupabaseAuthenticator(ctx, srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	valid := func() jwt.MapClaims {
		return jwt.MapClaims{
			"sub":   "user-123",
			"email": "a@b.c",
			"iss":   srv.URL + "/auth/v1",
			"aud":   "authenticated",
			"exp":   time.Now().Add(time.Hour).Unix(),
		}
	}

	t.Run("valid token", func(t *testing.T) {
		tok := sign(t, key, valid())
		u, err := a.Authenticate(ctx, "Bearer "+tok)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.SupabaseID != "user-123" || u.Email != "a@b.c" || u.Token != tok || u.IsTestUser {
			t.Fatalf("unexpected user: %+v", u)
		}
	})

	rejected := map[string]string{
		"missing header":  "",
		"not bearer":      "Basic abc",
		"garbage":         "Bearer not.a.jwt",
		"wrong key":       "Bearer " + sign(t, otherKey, valid()),
		"expired":         "Bearer " + sign(t, key, with(valid(), "exp", time.Now().Add(-time.Minute).Unix())),
		"no expiry":       "Bearer " + sign(t, key, without(valid(), "exp")),
		"wrong issuer":    "Bearer " + sign(t, key, with(valid(), "iss", "https://evil.example/auth/v1")),
		"wrong audience":  "Bearer " + sign(t, key, with(valid(), "aud", "anon")),
		"missing subject": "Bearer " + sign(t, key, without(valid(), "sub")),
	}
	for name, header := range rejected {
		t.Run(name, func(t *testing.T) {
			if _, err := a.Authenticate(ctx, header); err == nil {
				t.Fatal("expected the token to be rejected")
			}
		})
	}
}

func with(c jwt.MapClaims, k string, v any) jwt.MapClaims { c[k] = v; return c }
func without(c jwt.MapClaims, k string) jwt.MapClaims     { delete(c, k); return c }

func TestTestModeAuthenticator(t *testing.T) {
	u, err := TestModeAuthenticator{}.Authenticate(context.Background(), "")
	if err != nil || !u.IsTestUser || u.SupabaseID != TestModeUser.SupabaseID {
		t.Fatalf("got %+v, %v", u, err)
	}
}

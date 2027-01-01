package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
)

func TestValidateStartupRefusesPublicNoAuth(t *testing.T) {
	if err := ValidateStartup("0.0.0.0:8132", config.AuthConfig{Mode: "none"}); err == nil {
		t.Fatal("expected error for auth.mode=none on 0.0.0.0")
	}
	if err := ValidateStartup("127.0.0.1:8132", config.AuthConfig{Mode: "none"}); err != nil {
		t.Fatalf("unexpected error on loopback: %v", err)
	}
	if err := ValidateStartup("0.0.0.0:8132", config.AuthConfig{Mode: "header"}); err != nil {
		t.Fatalf("unexpected error for header mode: %v", err)
	}
}

func TestEd25519RoundTrip(t *testing.T) {
	pub, priv, err := GenerateKeypair()
	if err != nil {
		t.Fatal(err)
	}
	pubB64 := EncodePublicKey(pub)
	sig := SignPayload(priv, []byte("challenge-123"))
	if !VerifySignature(pubB64, []byte("challenge-123"), sig) {
		t.Fatal("valid signature rejected")
	}
	if VerifySignature(pubB64, []byte("tampered"), sig) {
		t.Fatal("tampered payload accepted")
	}
}

func TestMiddlewareTokenAndRevocation(t *testing.T) {
	raw, hash, err := RandomToken("mrg_")
	if err != nil {
		t.Fatal(err)
	}
	validTok := &core.APIToken{
		ID:            "t1",
		WorkspaceID:   "default",
		Name:          "claude-test",
		TokenSHA256:   hash,
		PrincipalKind: "agent",
		Scopes:        []string{"read:*"},
		ExpiresAt:     time.Now().Add(time.Hour).Unix(),
	}
	lookup := func(_ context.Context, h string) (*core.APIToken, error) {
		if h == hash {
			return validTok, nil
		}
		return nil, core.ErrNotFound
	}
	h := Middleware(config.AuthConfig{Mode: "token"}, lookup, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := PrincipalFromContext(r.Context())
		if !ok || !HasScope(p, "read:nodes") || HasScope(p, "ops:jobs") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))

	// Missing token -> 401
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/nodes", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// Valid token -> 200
	req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	// Revoked token -> 401
	validTok.RevokedAt = time.Now().Unix()
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on revoked token, got %d", rec.Code)
	}
}

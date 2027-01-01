package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
)

type ctxKey struct{}

// Principal represents an authenticated human, agent, or node identity.
type Principal struct {
	UserID      string
	WorkspaceID string
	Kind        string // human | agent | node
	Role        string // admin | operator | reader
	Scopes      []string
	Nodes       []string
	Repos       []string
	MaxUSD      float64
	TokenID     string
}

// WithPrincipal stores p on ctx.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	if p.WorkspaceID == "" {
		p.WorkspaceID = core.DefaultWorkspaceID
	}
	return context.WithValue(ctx, ctxKey{}, p)
}

// PrincipalFromContext extracts Principal and whether it was present.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	if ctx == nil {
		return Principal{}, false
	}
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

// WorkspaceID returns the caller's workspace or default for single-tenant runs.
func WorkspaceID(ctx context.Context) string {
	if p, ok := PrincipalFromContext(ctx); ok && p.WorkspaceID != "" {
		return p.WorkspaceID
	}
	return core.DefaultWorkspaceID
}

// HasScope checks wildcard scope matching (e.g. "read:*" covers "read:nodes").
func HasScope(p Principal, required string) bool {
	if required == "" {
		return true
	}
	for _, s := range p.Scopes {
		if s == "*" || s == required {
			return true
		}
		if strings.HasSuffix(s, ":*") {
			prefix := strings.TrimSuffix(s, "*")
			if strings.HasPrefix(required, prefix) {
				return true
			}
		}
	}
	return false
}

// GenerateKeypair creates a new Ed25519 keypair.
func GenerateKeypair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	return ed25519.GenerateKey(rand.Reader)
}

// SignPayload returns a base64-encoded Ed25519 signature.
func SignPayload(priv ed25519.PrivateKey, payload []byte) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(priv, payload))
}

// VerifySignature verifies a base64-encoded Ed25519 signature and public key.
func VerifySignature(pubB64 string, payload []byte, sigB64 string) bool {
	pub, err := base64.StdEncoding.DecodeString(pubB64)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return false
	}
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(pub), payload, sig)
}

// EncodePublicKey encodes an Ed25519 public key as base64.
func EncodePublicKey(pub ed25519.PublicKey) string {
	return base64.StdEncoding.EncodeToString(pub)
}

// RandomToken creates a CSPRNG opaque token and its SHA-256 hex digest.
func RandomToken(prefix string) (raw string, digest string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate token: %w", err)
	}
	raw = prefix + base64.RawURLEncoding.EncodeToString(buf)
	return raw, HashToken(raw), nil
}

// HashToken returns the lowercase SHA-256 hex digest of raw.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// RandomNonce returns a base64url CSPRNG challenge nonce.
func RandomNonce() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// IsLoopbackAddr returns true only when addr targets localhost/loopback.
func IsLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// ValidateStartup refuses mode=none on non-loopback listen addresses.
func ValidateStartup(listen string, cfg config.AuthConfig) error {
	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))
	if mode == "" {
		mode = "none"
	}
	if mode == "none" && !IsLoopbackAddr(listen) {
		return fmt.Errorf("refusing auth.mode=none on non-loopback address %q (use header or token auth)", listen)
	}
	switch mode {
	case "none", "header", "token":
		return nil
	default:
		return fmt.Errorf("unsupported auth.mode %q", cfg.Mode)
	}
}

// TokenLookup resolves a SHA-256 token hash from persistent storage.
type TokenLookup func(ctx context.Context, sha256Hex string) (*core.APIToken, error)

// Middleware enforces configured auth mode and attaches Principal to request context.
func Middleware(cfg config.AuthConfig, lookup TokenLookup, next http.Handler) http.Handler {
	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))
	if mode == "" {
		mode = "none"
	}
	headerName := cfg.HeaderUser
	if headerName == "" {
		headerName = "Tailscale-User-Login"
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Unauthenticated endpoints: healthz and WS node handshake (Ed25519 verified inside handler).
		if r.URL.Path == "/healthz" || r.URL.Path == "/ws/node" {
			next.ServeHTTP(w, r)
			return
		}

		// Always honor scoped Bearer token when explicitly supplied.
		if authz := r.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(authz), "bearer ") {
			raw := strings.TrimSpace(authz[7:])
			if lookup == nil || raw == "" {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			tok, err := lookup(r.Context(), HashToken(raw))
			if err != nil || tok == nil || tok.RevokedAt > 0 {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			if tok.ExpiresAt > 0 && time.Now().Unix() > tok.ExpiresAt {
				http.Error(w, `{"error":"token expired"}`, http.StatusUnauthorized)
				return
			}
			p := Principal{
				UserID:      tok.Name,
				WorkspaceID: tok.WorkspaceID,
				Kind:        tok.PrincipalKind,
				Role:        "agent",
				Scopes:      tok.Scopes,
				Nodes:       tok.Nodes,
				Repos:       tok.Repos,
				MaxUSD:      tok.MaxUSD,
				TokenID:     tok.ID,
			}
			if tok.PrincipalKind == "human" {
				p.Role = "admin"
			}
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
			return
		}

		switch mode {
		case "none":
			p := Principal{
				UserID:      "local-owner",
				WorkspaceID: core.DefaultWorkspaceID,
				Kind:        "human",
				Role:        "admin",
				Scopes:      []string{"*"},
			}
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
		case "header":
			user := strings.TrimSpace(r.Header.Get(headerName))
			if user == "" {
				http.Error(w, `{"error":"missing identity header"}`, http.StatusUnauthorized)
				return
			}
			if len(cfg.AllowedUsers) > 0 && !slices.Contains(cfg.AllowedUsers, user) {
				http.Error(w, `{"error":"forbidden user"}`, http.StatusForbidden)
				return
			}
			p := Principal{
				UserID:      user,
				WorkspaceID: core.DefaultWorkspaceID,
				Kind:        "human",
				Role:        "admin",
				Scopes:      []string{"*"},
			}
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
		case "token":
			http.Error(w, `{"error":"bearer token required"}`, http.StatusUnauthorized)
		default:
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		}
	})
}

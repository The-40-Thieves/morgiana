package provenance

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/redact"
	"github.com/The-40-Thieves/morgiana/internal/store"
)

const metaHubPrivKey = "hub_ed25519_priv_b64"
const metaHubPubKey = "hub_ed25519_pub_b64"

// Service wraps hash-chained, redacted, Ed25519-signed provenance logging.
type Service struct {
	store    store.Store
	redactor *redact.Redactor
	priv     ed25519.PrivateKey
	pubB64   string
}

// New loads or creates a persistent Hub Ed25519 signing keypair in the store.
func New(ctx context.Context, st store.Store, red *redact.Redactor) (*Service, error) {
	if red == nil {
		red = redact.New()
	}
	privB64, err := st.GetMeta(ctx, metaHubPrivKey)
	if err == nil && privB64 != "" {
		raw, decErr := base64.StdEncoding.DecodeString(privB64)
		if decErr == nil && len(raw) == ed25519.PrivateKeySize {
			priv := ed25519.PrivateKey(raw)
			pub := priv.Public().(ed25519.PublicKey)
			return &Service{
				store:    st,
				redactor: red,
				priv:     priv,
				pubB64:   auth.EncodePublicKey(pub),
			}, nil
		}
	}

	pub, priv, err := auth.GenerateKeypair()
	if err != nil {
		return nil, fmt.Errorf("generate hub keypair: %w", err)
	}
	pubB64 := auth.EncodePublicKey(pub)
	if err := st.SetMeta(ctx, metaHubPrivKey, base64.StdEncoding.EncodeToString(priv)); err != nil {
		return nil, err
	}
	if err := st.SetMeta(ctx, metaHubPubKey, pubB64); err != nil {
		return nil, err
	}
	return &Service{store: st, redactor: red, priv: priv, pubB64: pubB64}, nil
}

// PubKey returns the Hub's base64-encoded Ed25519 public key.
func (s *Service) PubKey() string { return s.pubB64 }

// Sign signs an arbitrary payload (e.g. Tier-3 approval tokens).
func (s *Service) Sign(payload []byte) string {
	return auth.SignPayload(s.priv, payload)
}

// Record scrubs secrets from PayloadJSON before appending to the hash chain.
func (s *Service) Record(ctx context.Context, ev core.ProvenanceEvent) (core.ProvenanceEntry, error) {
	ev.PayloadJSON = s.redactor.Scrub(ev.PayloadJSON)
	return s.store.AppendProvenance(ctx, ev, s.priv)
}

// Verify checks the entire hash chain and Hub signatures.
func (s *Service) Verify(ctx context.Context) (ok bool, brokenAt int64, count int64, err error) {
	return s.store.VerifyProvenanceChain(ctx, s.pubB64)
}

// ExportJSONL writes recent provenance rows as newline-delimited JSON.
func (s *Service) ExportJSONL(ctx context.Context, w io.Writer, limit int) error {
	entries, err := s.store.ListProvenance(ctx, limit)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	for i := len(entries) - 1; i >= 0; i-- {
		if err := enc.Encode(entries[i]); err != nil {
			return err
		}
	}
	return nil
}

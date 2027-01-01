package agent

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/google/uuid"
)

// Identity holds a node's persistent Ed25519 keypair and stable machine ID.
type Identity struct {
	MachineID string             `json:"machine_id"`
	PubKeyB64 string             `json:"pubkey"`
	PrivB64   string             `json:"privkey"`
	PrivKey   ed25519.PrivateKey `json:"-"`
}

// LoadOrCreateIdentity loads identity.json from dir or generates a fresh keypair (0600).
func LoadOrCreateIdentity(dir string) (*Identity, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "identity.json")
	if raw, err := os.ReadFile(path); err == nil {
		var id Identity
		if err := json.Unmarshal(raw, &id); err == nil && id.MachineID != "" && id.PrivB64 != "" {
			privBytes, decErr := base64.StdEncoding.DecodeString(id.PrivB64)
			if decErr == nil && len(privBytes) == ed25519.PrivateKeySize {
				id.PrivKey = ed25519.PrivateKey(privBytes)
				return &id, nil
			}
		}
	}

	pub, priv, err := auth.GenerateKeypair()
	if err != nil {
		return nil, fmt.Errorf("generate agent keypair: %w", err)
	}
	id := &Identity{
		MachineID: uuid.NewString(),
		PubKeyB64: auth.EncodePublicKey(pub),
		PrivB64:   base64.StdEncoding.EncodeToString(priv),
		PrivKey:   priv,
	}
	data, err := json.MarshalIndent(id, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return nil, err
	}
	return id, nil
}

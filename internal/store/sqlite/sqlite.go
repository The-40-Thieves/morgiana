package sqlite

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/cost"
	"github.com/The-40-Thieves/morgiana/internal/store"

	_ "modernc.org/sqlite" // Pure-Go CGo-free SQLite driver
)

var genesisHash = strings.Repeat("0", 64)

// DB implements store.Store on top of a single WAL-mode SQLite file.
type DB struct {
	sql *sql.DB
}

var _ store.Store = (*DB)(nil)

// Open initializes (or migrates) the SQLite database at path.
func Open(path string) (*DB, error) {
	if path == "" {
		path = "state.db"
	}
	if path != ":memory:" && !strings.HasPrefix(path, "file:") {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, fmt.Errorf("mkdir db dir: %w", err)
		}
	}
	dsn := path
	if path == ":memory:" {
		dsn = "file::memory:?cache=shared&_busy_timeout=5000&_foreign_keys=on"
	} else if !strings.Contains(path, "?") {
		dsn = "file:" + filepath.ToSlash(path) + "?_journal_mode=WAL&_synchronous=NORMAL&_foreign_keys=on&_busy_timeout=5000"
	}
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Single writer/connection keeps WAL + concurrent Go goroutines deadlock-free.
	sqldb.SetMaxOpenConns(1)
	if err := sqldb.Ping(); err != nil {
		_ = sqldb.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if _, err := sqldb.Exec(schemaSQL); err != nil {
		_ = sqldb.Close()
		return nil, fmt.Errorf("migrate sqlite: %w", err)
	}
	return &DB{sql: sqldb}, nil
}

// Raw exposes the underlying *sql.DB for tamper tests and diagnostics.
func (d *DB) Raw() *sql.DB { return d.sql }

// Close closes the database handle.
func (d *DB) Close() error { return d.sql.Close() }

func ws(ctx context.Context, explicit string) string {
	if explicit != "" {
		return explicit
	}
	return auth.WorkspaceID(ctx)
}

func marshalJSON(v any) string {
	if v == nil {
		return ""
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

func unmarshalJSON(raw sql.NullString, dst any) {
	if !raw.Valid || raw.String == "" {
		return
	}
	_ = json.Unmarshal([]byte(raw.String), dst)
}

func computeEntryHash(prevHash string, e core.ProvenanceEntry) string {
	canonical, _ := json.Marshal(struct {
		Seq          int64  `json:"seq"`
		WorkspaceID  string `json:"workspace_id"`
		TS           int64  `json:"ts"`
		ActorKind    string `json:"actor_kind"`
		ActorID      string `json:"actor_id"`
		Surface      string `json:"surface"`
		Action       string `json:"action"`
		ResourceKind string `json:"resource_kind"`
		ResourceID   string `json:"resource_id"`
		PolicyResult string `json:"policy_result"`
		ApprovalID   string `json:"approval_id"`
		PayloadJSON  string `json:"payload_json"`
	}{
		Seq:          e.Seq,
		WorkspaceID:  e.WorkspaceID,
		TS:           e.TS,
		ActorKind:    e.ActorKind,
		ActorID:      e.ActorID,
		Surface:      e.Surface,
		Action:       e.Action,
		ResourceKind: e.ResourceKind,
		ResourceID:   e.ResourceID,
		PolicyResult: e.PolicyResult,
		ApprovalID:   e.ApprovalID,
		PayloadJSON:  e.PayloadJSON,
	})
	sum := sha256.Sum256([]byte(prevHash + "\n" + string(canonical)))
	return hex.EncodeToString(sum[:])
}

// GetMeta retrieves a hub metadata key.
func (d *DB) GetMeta(ctx context.Context, key string) (string, error) {
	var val string
	err := d.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", core.ErrNotFound
	}
	return val, err
}

// SetMeta upserts a hub metadata key.
func (d *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := d.sql.ExecContext(ctx,
		`INSERT INTO meta (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value,
	)
	return err
}

// UpsertNode persists or updates a managed machine record.
func (d *DB) UpsertNode(ctx context.Context, n core.Node) error {
	n.WorkspaceID = ws(ctx, n.WorkspaceID)
	if n.LastSeenAt == 0 {
		n.LastSeenAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO nodes (
			workspace_id, id, name, os, arch, region, transport, rtt_ms, status,
			cpu_pct, ram_used_mb, ram_total_mb, gpu_json, disks_json, containers_json,
			manifest_hash, pubkey, last_seen_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(workspace_id, id) DO UPDATE SET
			name=excluded.name, os=excluded.os, arch=excluded.arch, region=excluded.region,
			transport=excluded.transport, rtt_ms=excluded.rtt_ms, status=excluded.status,
			cpu_pct=excluded.cpu_pct, ram_used_mb=excluded.ram_used_mb, ram_total_mb=excluded.ram_total_mb,
			gpu_json=excluded.gpu_json, disks_json=excluded.disks_json, containers_json=excluded.containers_json,
			manifest_hash=excluded.manifest_hash, pubkey=COALESCE(NULLIF(excluded.pubkey,''), nodes.pubkey),
			last_seen_at=excluded.last_seen_at`,
		n.WorkspaceID, n.ID, n.Name, n.OS, n.Arch, n.Region, n.Transport, n.RTTMs, n.Status,
		cost.SanitizeFloat(n.CPUPct), n.RAMUsedMB, n.RAMTotalMB,
		marshalJSON(n.GPUs), marshalJSON(n.Disks), marshalJSON(n.Containers),
		n.ManifestHash, n.PubKey, n.LastSeenAt,
	)
	if err == nil {
		_ = d.IndexSearch(ctx, "node", n.ID, n.Name, n.OS+" "+n.Arch+" "+n.Region+" "+n.Status)
	}
	return err
}

// MarkNodeStatus updates status (e.g. online -> stale) without erasing last snapshot.
func (d *DB) MarkNodeStatus(ctx context.Context, nodeID, status string) error {
	_, err := d.sql.ExecContext(ctx,
		`UPDATE nodes SET status = ? WHERE workspace_id = ? AND id = ?`,
		status, auth.WorkspaceID(ctx), nodeID,
	)
	return err
}

// ListNodes returns all nodes in the caller's workspace.
func (d *DB) ListNodes(ctx context.Context) ([]core.Node, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT workspace_id, id, name, os, arch, region, transport, rtt_ms, status,
		       cpu_pct, ram_used_mb, ram_total_mb, gpu_json, disks_json, containers_json,
		       manifest_hash, pubkey, last_seen_at
		FROM nodes WHERE workspace_id = ? ORDER BY name ASC`, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.Node, 0)
	for rows.Next() {
		var n core.Node
		var region, transport, gpus, disks, ctrs, mhash, pub sql.NullString
		if err := rows.Scan(
			&n.WorkspaceID, &n.ID, &n.Name, &n.OS, &n.Arch, &region, &transport, &n.RTTMs, &n.Status,
			&n.CPUPct, &n.RAMUsedMB, &n.RAMTotalMB, &gpus, &disks, &ctrs, &mhash, &pub, &n.LastSeenAt,
		); err != nil {
			return nil, err
		}
		n.Region, n.Transport, n.ManifestHash, n.PubKey = region.String, transport.String, mhash.String, pub.String
		unmarshalJSON(gpus, &n.GPUs)
		unmarshalJSON(disks, &n.Disks)
		unmarshalJSON(ctrs, &n.Containers)
		out = append(out, n)
	}
	return out, rows.Err()
}

// AppendProvenance writes a hash-chained, Ed25519-signed immutable audit entry.
func (d *DB) AppendProvenance(ctx context.Context, ev core.ProvenanceEvent, hubPriv ed25519.PrivateKey) (core.ProvenanceEntry, error) {
	ev.WorkspaceID = ws(ctx, ev.WorkspaceID)
	if ev.TS == 0 {
		ev.TS = time.Now().Unix()
	}
	if ev.PayloadJSON == "" {
		ev.PayloadJSON = "{}"
	}

	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return core.ProvenanceEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var prevHash string
	var maxSeq int64
	err = tx.QueryRowContext(ctx, `SELECT seq, entry_hash FROM provenance_log ORDER BY seq DESC LIMIT 1`).Scan(&maxSeq, &prevHash)
	if errors.Is(err, sql.ErrNoRows) {
		prevHash = genesisHash
		maxSeq = 0
	} else if err != nil {
		return core.ProvenanceEntry{}, err
	}

	entry := core.ProvenanceEntry{
		Seq:          maxSeq + 1,
		WorkspaceID:  ev.WorkspaceID,
		TS:           ev.TS,
		ActorKind:    ev.ActorKind,
		ActorID:      ev.ActorID,
		Surface:      ev.Surface,
		Action:       ev.Action,
		ResourceKind: ev.ResourceKind,
		ResourceID:   ev.ResourceID,
		PolicyResult: ev.PolicyResult,
		ApprovalID:   ev.ApprovalID,
		PayloadJSON:  ev.PayloadJSON,
		PrevHash:     prevHash,
	}
	entry.EntryHash = computeEntryHash(prevHash, entry)
	if len(hubPriv) == ed25519.PrivateKeySize {
		entry.HubSig = auth.SignPayload(hubPriv, []byte(entry.EntryHash))
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO provenance_log (
			seq, workspace_id, ts, actor_kind, actor_id, surface, action,
			resource_kind, resource_id, policy_result, approval_id, payload_json,
			prev_hash, entry_hash, hub_sig
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		entry.Seq, entry.WorkspaceID, entry.TS, entry.ActorKind, entry.ActorID, entry.Surface, entry.Action,
		entry.ResourceKind, entry.ResourceID, entry.PolicyResult, entry.ApprovalID, entry.PayloadJSON,
		entry.PrevHash, entry.EntryHash, entry.HubSig,
	)
	if err != nil {
		return core.ProvenanceEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return core.ProvenanceEntry{}, err
	}
	return entry, nil
}

// ListProvenance returns recent audit entries newest-first.
func (d *DB) ListProvenance(ctx context.Context, limit int) ([]core.ProvenanceEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	rows, err := d.sql.QueryContext(ctx, `
		SELECT seq, workspace_id, ts, actor_kind, actor_id, surface, action,
		       resource_kind, resource_id, policy_result, approval_id, payload_json,
		       prev_hash, entry_hash, hub_sig
		FROM provenance_log WHERE workspace_id = ? ORDER BY seq DESC LIMIT ?`,
		auth.WorkspaceID(ctx), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.ProvenanceEntry, 0)
	for rows.Next() {
		var e core.ProvenanceEntry
		var rk, rid, pr, aid sql.NullString
		if err := rows.Scan(
			&e.Seq, &e.WorkspaceID, &e.TS, &e.ActorKind, &e.ActorID, &e.Surface, &e.Action,
			&rk, &rid, &pr, &aid, &e.PayloadJSON, &e.PrevHash, &e.EntryHash, &e.HubSig,
		); err != nil {
			return nil, err
		}
		e.ResourceKind, e.ResourceID, e.PolicyResult, e.ApprovalID = rk.String, rid.String, pr.String, aid.String
		out = append(out, e)
	}
	return out, rows.Err()
}

// VerifyProvenanceChain replays the entire hash chain and verifies every link and signature.
func (d *DB) VerifyProvenanceChain(ctx context.Context, hubPubB64 string) (bool, int64, int64, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT seq, workspace_id, ts, actor_kind, actor_id, surface, action,
		       resource_kind, resource_id, policy_result, approval_id, payload_json,
		       prev_hash, entry_hash, hub_sig
		FROM provenance_log ORDER BY seq ASC`)
	if err != nil {
		return false, 0, 0, err
	}
	defer rows.Close()

	expectedPrev := genesisHash
	var count int64
	for rows.Next() {
		var e core.ProvenanceEntry
		var rk, rid, pr, aid sql.NullString
		if err := rows.Scan(
			&e.Seq, &e.WorkspaceID, &e.TS, &e.ActorKind, &e.ActorID, &e.Surface, &e.Action,
			&rk, &rid, &pr, &aid, &e.PayloadJSON, &e.PrevHash, &e.EntryHash, &e.HubSig,
		); err != nil {
			return false, 0, count, err
		}
		e.ResourceKind, e.ResourceID, e.PolicyResult, e.ApprovalID = rk.String, rid.String, pr.String, aid.String
		count++
		if e.PrevHash != expectedPrev {
			return false, e.Seq, count, nil
		}
		recomputed := computeEntryHash(e.PrevHash, e)
		if e.EntryHash != recomputed {
			return false, e.Seq, count, nil
		}
		if hubPubB64 != "" && e.HubSig != "" && !auth.VerifySignature(hubPubB64, []byte(e.EntryHash), e.HubSig) {
			return false, e.Seq, count, nil
		}
		expectedPrev = e.EntryHash
	}
	return true, 0, count, rows.Err()
}

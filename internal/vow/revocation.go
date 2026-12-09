package vow

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"time"

	"github.com/Lin830326/phycord/internal/sandbox"
)

const (
	revocationsFile = ".phycord/trust/revocations.jsonl"
	heartbeatFile   = ".phycord/trust/heartbeat.json"

	RevocationKindKey   = "key"
	RevocationKindToken = "token"

	DefaultRevocationMaxLag = 500 * time.Millisecond
)

var ErrRevocationStreamStale = errors.New("vow: revocation stream heartbeat is stale or missing")

var revocationMu sync.Mutex

// FreshnessMode controls how CheckRevocationFreshnessWithMode behaves when
// .phycord/trust/heartbeat.json does not yet exist.
type FreshnessMode int

const (
	PermissiveFreshnessMode FreshnessMode = iota
	StrictFreshnessMode
)

// RevocationEntry is one append-only record in .phycord/trust/revocations.jsonl.
type RevocationEntry struct {
	Kind      string    `json:"kind"`
	KeyID     string    `json:"key_id,omitempty"`
	TokenID   uint64    `json:"token_id,omitempty"`
	Reason    string    `json:"reason,omitempty"`
	Actor     string    `json:"actor,omitempty"`
	RevokedAt time.Time `json:"revoked_at"`
}

// HeartbeatState persists the last revocation-stream watermark in
// .phycord/trust/heartbeat.json.
type HeartbeatState struct {
	LastHeartbeat time.Time `json:"last_heartbeat"`
	StrictMode    bool      `json:"strict_mode,omitempty"`
}

// RevokeKey appends a key revocation record to .phycord/trust/revocations.jsonl.
func RevokeKey(ws *sandbox.WorkspaceFS, keyID, reason, actor string, now time.Time) error {
	if ws == nil {
		return ErrNilWorkspace
	}
	keyID = strings.TrimSpace(keyID)
	if keyID == "" {
		return ErrInvalidKeyID
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	entry := RevocationEntry{
		Kind:      RevocationKindKey,
		KeyID:     keyID,
		Reason:    strings.TrimSpace(reason),
		Actor:     strings.TrimSpace(actor),
		RevokedAt: now,
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	revocationMu.Lock()
	defer revocationMu.Unlock()
	return ws.AppendLine(revocationsFile, string(raw))
}

// RevokeToken appends a token-ID revocation record to .phycord/trust/revocations.jsonl.
func RevokeToken(ws *sandbox.WorkspaceFS, tokenID uint64, reason, actor string, now time.Time) error {
	if ws == nil {
		return ErrNilWorkspace
	}
	if tokenID == 0 {
		return fmt.Errorf("%w: token_id must be non-zero", ErrInvalidToken)
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	entry := RevocationEntry{
		Kind:      RevocationKindToken,
		TokenID:   tokenID,
		Reason:    strings.TrimSpace(reason),
		Actor:     strings.TrimSpace(actor),
		RevokedAt: now,
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	revocationMu.Lock()
	defer revocationMu.Unlock()
	return ws.AppendLine(revocationsFile, string(raw))
}

// IsRevoked scans .phycord/trust/revocations.jsonl and reports whether either
// tokenID or keyID has been revoked, along with the revocation reason.
func IsRevoked(ws *sandbox.WorkspaceFS, tokenID uint64, keyID string) (bool, string, error) {
	if ws == nil {
		return false, "", ErrNilWorkspace
	}
	keyID = strings.TrimSpace(keyID)

	revocationMu.Lock()
	defer revocationMu.Unlock()

	raw, err := ws.ReadFile(revocationsFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, "", nil
		}
		return false, "", err
	}

	revoked := false
	reason := ""
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var entry RevocationEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			return false, "", fmt.Errorf("vow: parse revocation line %d: %w", lineNo, err)
		}
		switch entry.Kind {
		case RevocationKindKey:
			if keyID != "" && entry.KeyID == keyID {
				revoked = true
				if entry.Reason != "" {
					reason = entry.Reason
				} else if reason == "" {
					reason = "key revoked"
				}
			}
		case RevocationKindToken:
			if tokenID != 0 && entry.TokenID == tokenID {
				revoked = true
				if entry.Reason != "" {
					reason = entry.Reason
				} else if reason == "" {
					reason = "token revoked"
				}
			}
		default:
			return false, "", fmt.Errorf("vow: unknown revocation kind %q at line %d", entry.Kind, lineNo)
		}
	}
	if err := scanner.Err(); err != nil {
		return false, "", err
	}
	return revoked, reason, nil
}

// UpdateHeartbeat records the latest revocation stream watermark into
// .phycord/trust/heartbeat.json.
func UpdateHeartbeat(ws *sandbox.WorkspaceFS, now time.Time) error {
	if ws == nil {
		return ErrNilWorkspace
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	revocationMu.Lock()
	defer revocationMu.Unlock()

	strict := false
	if raw, err := ws.ReadFile(heartbeatFile); err == nil && len(bytes.TrimSpace(raw)) > 0 {
		var existing HeartbeatState
		if json.Unmarshal(raw, &existing) == nil {
			strict = existing.StrictMode
		}
	}

	state := HeartbeatState{
		LastHeartbeat: now,
		StrictMode:    strict,
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return ws.WriteFileAtomic(heartbeatFile, data)
}

// SetStrictFreshnessMode records strict freshness enforcement in
// .phycord/trust/heartbeat.json (preserving or initializing the watermark).
func SetStrictFreshnessMode(ws *sandbox.WorkspaceFS, strict bool, now time.Time) error {
	if ws == nil {
		return ErrNilWorkspace
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	revocationMu.Lock()
	defer revocationMu.Unlock()

	state := HeartbeatState{
		LastHeartbeat: now,
		StrictMode:    strict,
	}
	if raw, err := ws.ReadFile(heartbeatFile); err == nil && len(bytes.TrimSpace(raw)) > 0 {
		var existing HeartbeatState
		if err := json.Unmarshal(raw, &existing); err != nil {
			return fmt.Errorf("vow: parse heartbeat: %w", err)
		}
		if !existing.LastHeartbeat.IsZero() {
			state.LastHeartbeat = existing.LastHeartbeat
		}
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return ws.WriteFileAtomic(heartbeatFile, data)
}

// CheckRevocationFreshness checks whether .phycord/trust/heartbeat.json is
// fresh within maxLag (defaulting to 500ms when maxLag <= 0). If heartbeat.json
// does not exist yet and strict mode is not enabled, the check passes.
func CheckRevocationFreshness(ws *sandbox.WorkspaceFS, now time.Time, maxLag time.Duration) error {
	return CheckRevocationFreshnessWithMode(ws, now, maxLag, PermissiveFreshnessMode)
}

// CheckRevocationFreshnessWithMode enforces revocation watermark freshness.
// Under StrictFreshnessMode, a missing heartbeat.json fails closed with
// ErrRevocationStreamStale.
func CheckRevocationFreshnessWithMode(ws *sandbox.WorkspaceFS, now time.Time, maxLag time.Duration, mode FreshnessMode) error {
	if ws == nil {
		return ErrNilWorkspace
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	if maxLag <= 0 {
		maxLag = DefaultRevocationMaxLag
	}

	revocationMu.Lock()
	defer revocationMu.Unlock()

	raw, err := ws.ReadFile(heartbeatFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			if mode == StrictFreshnessMode {
				return fmt.Errorf("%w: heartbeat file not initialized", ErrRevocationStreamStale)
			}
			return nil
		}
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return fmt.Errorf("%w: empty heartbeat file", ErrRevocationStreamStale)
	}

	var state HeartbeatState
	if err := json.Unmarshal(raw, &state); err != nil {
		return fmt.Errorf("%w: corrupt heartbeat (%v)", ErrRevocationStreamStale, err)
	}
	if state.LastHeartbeat.IsZero() {
		return fmt.Errorf("%w: missing last_heartbeat timestamp", ErrRevocationStreamStale)
	}
	if lag := now.Sub(state.LastHeartbeat); lag > maxLag {
		return fmt.Errorf("%w: lag %s exceeds max %s", ErrRevocationStreamStale, lag, maxLag)
	}
	return nil
}

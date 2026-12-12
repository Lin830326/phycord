package vow

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Lin830326/phycord/internal/sandbox"
)

func openTestWorkspace(t *testing.T) *sandbox.WorkspaceFS {
	t.Helper()
	dir := t.TempDir()
	ws, err := sandbox.Open(dir)
	if err != nil {
		t.Fatalf("sandbox.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = ws.Close()
	})
	return ws
}

func TestPrincipalRoleValidation(t *testing.T) {
	for _, r := range []PrincipalRole{RoleAgent, RoleVerifier, RoleHuman} {
		if !ValidRole(r) || !r.Valid() {
			t.Fatalf("expected role %q to be valid", r)
		}
	}
	for _, bad := range []PrincipalRole{"", "admin", "root", "HUMAN"} {
		if ValidRole(bad) || bad.Valid() {
			t.Fatalf("expected role %q to be invalid", bad)
		}
	}
}

func TestKeyGenRegisterAndNeverPersistPrivateSeed(t *testing.T) {
	ws := openTestWorkspace(t)
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

	has, err := HasTrustStore(ws)
	if err != nil {
		t.Fatalf("HasTrustStore: %v", err)
	}
	if has {
		t.Fatal("expected HasTrustStore=false before key registration")
	}

	seedHex, key, err := GenerateAndRegisterKey(ws, "human-approver-1", RoleHuman, "alice", now)
	if err != nil {
		t.Fatalf("GenerateAndRegisterKey: %v", err)
	}
	if len(seedHex) != ed25519.SeedSize*2 {
		t.Fatalf("unexpected seed hex length: %d", len(seedHex))
	}
	if !key.Active || key.Role != RoleHuman || key.Actor != "alice" {
		t.Fatalf("unexpected TrustKey: %+v", key)
	}

	has, err = HasTrustStore(ws)
	if err != nil {
		t.Fatalf("HasTrustStore after register: %v", err)
	}
	if !has {
		t.Fatal("expected HasTrustStore=true after registration")
	}

	// Ensure private seed never appears in keys.json on disk.
	rawKeys, err := ws.ReadFile(".phycord/trust/keys.json")
	if err != nil {
		t.Fatalf("ReadFile keys.json: %v", err)
	}
	if strings.Contains(strings.ToLower(string(rawKeys)), strings.ToLower(seedHex)) {
		t.Fatal("private seed must never be written to keys.json")
	}

	lookedUp, err := LookupKey(ws, "human-approver-1")
	if err != nil {
		t.Fatalf("LookupKey: %v", err)
	}
	if lookedUp.PublicKeyBase64 != key.PublicKeyBase64 {
		t.Fatalf("public key mismatch: got %q want %q", lookedUp.PublicKeyBase64, key.PublicKeyBase64)
	}

	// External public key registration.
	extPub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("ed25519.GenerateKey: %v", err)
	}
	extB64 := base64.StdEncoding.EncodeToString(extPub)
	if _, err := RegisterPublicKey(ws, "verifier-ext-1", RoleVerifier, extB64, "ci-verifier", now); err != nil {
		t.Fatalf("RegisterPublicKey: %v", err)
	}

	// Duplicate key ID must be rejected.
	if _, err := RegisterPublicKey(ws, "verifier-ext-1", RoleVerifier, extB64, "ci-verifier", now); !errors.Is(err, ErrKeyExists) {
		t.Fatalf("expected ErrKeyExists, got %v", err)
	}

	// Invalid public key must be rejected.
	if _, err := RegisterPublicKey(ws, "bad-pub", RoleAgent, "not-valid-b64", "bot", now); !errors.Is(err, ErrInvalidPublicKey) {
		t.Fatalf("expected ErrInvalidPublicKey, got %v", err)
	}

	// Missing key lookup.
	if _, err := LookupKey(ws, "does-not-exist"); !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("expected ErrKeyNotFound, got %v", err)
	}
}

func TestCanonicalBytesDeterminismAndFraming(t *testing.T) {
	t1 := CapabilityToken{
		TokenID:      101,
		KeyID:        "k1",
		Role:         RoleHuman,
		TenantID:     "t1",
		RunID:        "run1",
		Module:       "c",
		SpecSHA256:   "deadbeef",
		Action:       "ab",
		TargetDigest: "tgt",
		FencingToken: 7,
		IssuedAtNs:   1000,
		ExpiresAtNs:  2000,
	}
	t2 := t1
	t2.Action = "a"
	t2.Module = "bc"
	if bytes.Equal(t1.CanonicalBytes(), t2.CanonicalBytes()) {
		t.Fatal("length-prefixed CanonicalBytes collided on boundary split")
	}
	if !bytes.Equal(t1.CanonicalBytes(), t1.CanonicalBytes()) {
		t.Fatal("CanonicalBytes is not deterministic")
	}
	withSig := t1
	withSig.Signature = []byte("arbitrary-sig-bytes")
	if !bytes.Equal(t1.CanonicalBytes(), withSig.CanonicalBytes()) {
		t.Fatal("CanonicalBytes must exclude Signature")
	}
}

func TestSignParseVerifyAndTamperDetection(t *testing.T) {
	ws := openTestWorkspace(t)
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

	seedHex, _, err := GenerateAndRegisterKey(ws, "key-human-1", RoleHuman, "approver", now)
	if err != nil {
		t.Fatalf("GenerateAndRegisterKey: %v", err)
	}

	targetDigest := DigestTargets([]string{"svc-b", "svc-a", "svc-a"})
	tok := CapabilityToken{
		TokenID:      9001,
		KeyID:        "key-human-1",
		Role:         RoleHuman,
		TenantID:     "tenant-acme",
		RunID:        "run_2026_01",
		Module:       "release",
		SpecSHA256:   "abc123spec",
		Action:       "deploy_prod",
		TargetDigest: targetDigest,
		FencingToken: 1,
		IssuedAtNs:   now.UnixNano(),
		ExpiresAtNs:  now.Add(5 * time.Minute).UnixNano(),
	}

	encoded, signed, err := SignCapability(seedHex, tok)
	if err != nil {
		t.Fatalf("SignCapability: %v", err)
	}
	if !strings.HasPrefix(encoded, CapabilityPrefix) {
		t.Fatalf("expected prefix %q, got %q", CapabilityPrefix, encoded)
	}

	parsed, err := ParseCapability(encoded)
	if err != nil {
		t.Fatalf("ParseCapability: %v", err)
	}
	if parsed.TokenID != signed.TokenID || !bytes.Equal(parsed.Signature, signed.Signature) {
		t.Fatalf("parsed token mismatch: %+v vs %+v", parsed, signed)
	}

	expected := VerifyScope{
		AllowedRoles: []PrincipalRole{RoleHuman, RoleVerifier},
		TenantID:     "tenant-acme",
		RunID:        "run_2026_01",
		Module:       "release",
		SpecSHA256:   "abc123spec",
		Action:       "deploy_prod",
		TargetDigest: targetDigest,
	}

	if err := VerifyCapability(ws, parsed, expected, now.Add(time.Minute)); err != nil {
		t.Fatalf("VerifyCapability happy path failed: %v", err)
	}

	// Tampering Action, SpecSHA256, RunID, TargetDigest must fail both against
	// original scope (ErrScopeMismatch) and forged matching scope (ErrInvalidSignature).
	tamperCases := []struct {
		name   string
		mutate func(c *CapabilityToken, s *VerifyScope)
	}{
		{
			name: "Action",
			mutate: func(c *CapabilityToken, s *VerifyScope) {
				c.Action = "abort"
				s.Action = "abort"
			},
		},
		{
			name: "SpecSHA256",
			mutate: func(c *CapabilityToken, s *VerifyScope) {
				c.SpecSHA256 = "tampered-spec-hash"
				s.SpecSHA256 = "tampered-spec-hash"
			},
		},
		{
			name: "RunID",
			mutate: func(c *CapabilityToken, s *VerifyScope) {
				c.RunID = "run_hijacked"
				s.RunID = "run_hijacked"
			},
		},
		{
			name: "TargetDigest",
			mutate: func(c *CapabilityToken, s *VerifyScope) {
				c.TargetDigest = "tampered-target-digest"
				s.TargetDigest = "tampered-target-digest"
			},
		},
	}

	for _, tc := range tamperCases {
		t.Run("Tamper_"+tc.name, func(t *testing.T) {
			tampered := parsed
			forgedScope := expected
			tc.mutate(&tampered, &forgedScope)

			// Against original expected scope -> ErrScopeMismatch.
			if err := VerifyCapability(ws, tampered, expected, now.Add(time.Minute)); !errors.Is(err, ErrScopeMismatch) {
				t.Fatalf("expected ErrScopeMismatch for tampered %s, got %v", tc.name, err)
			}
			// Even if attacker aligns expected scope -> ErrInvalidSignature.
			if err := VerifyCapability(ws, tampered, forgedScope, now.Add(time.Minute)); !errors.Is(err, ErrInvalidSignature) {
				t.Fatalf("expected ErrInvalidSignature for tampered %s, got %v", tc.name, err)
			}
		})
	}

	// Tampering raw encoded phcap_v1_ payload must fail signature verification.
	rawJSON, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(encoded, CapabilityPrefix))
	if err != nil {
		t.Fatalf("decode raw token: %v", err)
	}
	var wireTok CapabilityToken
	if err := json.Unmarshal(rawJSON, &wireTok); err != nil {
		t.Fatalf("unmarshal raw token: %v", err)
	}
	wireTok.Action = "evil_action"
	tamperedWire, _ := json.Marshal(wireTok)
	tamperedEncoded := CapabilityPrefix + base64.RawURLEncoding.EncodeToString(tamperedWire)
	reparsed, err := ParseCapability(tamperedEncoded)
	if err != nil {
		t.Fatalf("ParseCapability tampered wire: %v", err)
	}
	forgedScope := expected
	forgedScope.Action = "evil_action"
	if err := VerifyCapability(ws, reparsed, forgedScope, now.Add(time.Minute)); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature for tampered wire token, got %v", err)
	}

	// Expired token rejection.
	if err := VerifyCapability(ws, parsed, expected, now.Add(5*time.Minute)); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("expected ErrTokenExpired at exact expiry, got %v", err)
	}
	if err := VerifyCapability(ws, parsed, expected, now.Add(10*time.Minute)); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("expected ErrTokenExpired after expiry, got %v", err)
	}

	// Role escalation attempt: agent key signing token claiming RoleHuman.
	agentSeed, _, err := GenerateAndRegisterKey(ws, "key-agent-1", RoleAgent, "worker", now)
	if err != nil {
		t.Fatalf("GenerateAndRegisterKey agent: %v", err)
	}
	escalated := tok
	escalated.TokenID = 9002
	escalated.KeyID = "key-agent-1"
	escalated.Role = RoleHuman
	_, signedEsc, err := SignCapability(agentSeed, escalated)
	if err != nil {
		t.Fatalf("SignCapability escalated: %v", err)
	}
	if err := VerifyCapability(ws, signedEsc, expected, now.Add(time.Minute)); !errors.Is(err, ErrScopeMismatch) {
		t.Fatalf("expected ErrScopeMismatch for agent key claiming human role, got %v", err)
	}
}

func TestRevokeTokenAndRevokeKey(t *testing.T) {
	ws := openTestWorkspace(t)
	now := time.Date(2026, 12, 9, 13, 0, 0, 0, time.UTC)

	seed1, _, err := GenerateAndRegisterKey(ws, "k-rev-1", RoleHuman, "alice", now)
	if err != nil {
		t.Fatalf("GenerateAndRegisterKey k-rev-1: %v", err)
	}
	seed2, _, err := GenerateAndRegisterKey(ws, "k-rev-2", RoleVerifier, "bob", now)
	if err != nil {
		t.Fatalf("GenerateAndRegisterKey k-rev-2: %v", err)
	}

	tok1 := CapabilityToken{
		TokenID:     111,
		KeyID:       "k-rev-1",
		Role:        RoleHuman,
		RunID:       "run1",
		Module:      "data_etl",
		Action:      "ods_dw_commit",
		IssuedAtNs:  now.UnixNano(),
		ExpiresAtNs: now.Add(10 * time.Minute).UnixNano(),
	}
	_, signed1, err := SignCapability(seed1, tok1)
	if err != nil {
		t.Fatalf("SignCapability tok1: %v", err)
	}

	tok2 := CapabilityToken{
		TokenID:     222,
		KeyID:       "k-rev-2",
		Role:        RoleVerifier,
		RunID:       "run1",
		Module:      "data_etl",
		Action:      "ods_dw_commit",
		IssuedAtNs:  now.UnixNano(),
		ExpiresAtNs: now.Add(10 * time.Minute).UnixNano(),
	}
	_, signed2, err := SignCapability(seed2, tok2)
	if err != nil {
		t.Fatalf("SignCapability tok2: %v", err)
	}

	// Revoke token 111 specifically.
	if err := RevokeToken(ws, 111, "compromised session", "sec-ops", now.Add(time.Second)); err != nil {
		t.Fatalf("RevokeToken: %v", err)
	}
	revoked, reason, err := IsRevoked(ws, 111, "k-rev-1")
	if err != nil || !revoked || reason != "compromised session" {
		t.Fatalf("unexpected IsRevoked(111): revoked=%v reason=%q err=%v", revoked, reason, err)
	}
	if err := VerifyCapability(ws, signed1, VerifyScope{Action: "ods_dw_commit"}, now.Add(2*time.Second)); !errors.Is(err, ErrTokenRevoked) {
		t.Fatalf("expected ErrTokenRevoked for tok1, got %v", err)
	}

	// Token 222 is still valid.
	if err := VerifyCapability(ws, signed2, VerifyScope{Action: "ods_dw_commit"}, now.Add(2*time.Second)); err != nil {
		t.Fatalf("expected tok2 to remain valid, got %v", err)
	}

	// Revoke key k-rev-2 -> tok2 must now be blocked.
	if err := RevokeKey(ws, "k-rev-2", "key rotation", "sec-ops", now.Add(3*time.Second)); err != nil {
		t.Fatalf("RevokeKey: %v", err)
	}
	revoked, reason, err = IsRevoked(ws, 222, "k-rev-2")
	if err != nil || !revoked || reason != "key rotation" {
		t.Fatalf("unexpected IsRevoked(222, k-rev-2): revoked=%v reason=%q err=%v", revoked, reason, err)
	}
	if err := VerifyCapability(ws, signed2, VerifyScope{Action: "ods_dw_commit"}, now.Add(4*time.Second)); !errors.Is(err, ErrTokenRevoked) {
		t.Fatalf("expected ErrTokenRevoked after RevokeKey, got %v", err)
	}

	// Verify revocations.jsonl has two append-only lines.
	raw, err := ws.ReadFile(".phycord/trust/revocations.jsonl")
	if err != nil {
		t.Fatalf("ReadFile revocations.jsonl: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 append-only JSONL lines, got %d", len(lines))
	}
}

func TestRevocationFreshnessFailClosed(t *testing.T) {
	ws := openTestWorkspace(t)
	t0 := time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC)

	// Before heartbeat.json exists: permissive passes, strict fails closed.
	if err := CheckRevocationFreshness(ws, t0, 500*time.Millisecond); err != nil {
		t.Fatalf("expected permissive check to pass without heartbeat.json, got %v", err)
	}
	if err := CheckRevocationFreshnessWithMode(ws, t0, 500*time.Millisecond, StrictFreshnessMode); !errors.Is(err, ErrRevocationStreamStale) {
		t.Fatalf("expected ErrRevocationStreamStale in strict mode without heartbeat.json, got %v", err)
	}

	// Record heartbeat at t0.
	if err := UpdateHeartbeat(ws, t0); err != nil {
		t.Fatalf("UpdateHeartbeat: %v", err)
	}

	// Within 500ms -> passes (including exact 500ms boundary).
	if err := CheckRevocationFreshness(ws, t0.Add(250*time.Millisecond), 0); err != nil {
		t.Fatalf("expected freshness check within 500ms default lag to pass, got %v", err)
	}
	if err := CheckRevocationFreshnessWithMode(ws, t0.Add(500*time.Millisecond), 500*time.Millisecond, StrictFreshnessMode); err != nil {
		t.Fatalf("expected strict freshness check at exact 500ms boundary to pass, got %v", err)
	}

	// > 500ms -> Fail-Closed ErrRevocationStreamStale.
	if err := CheckRevocationFreshness(ws, t0.Add(501*time.Millisecond), 500*time.Millisecond); !errors.Is(err, ErrRevocationStreamStale) {
		t.Fatalf("expected ErrRevocationStreamStale at 501ms lag, got %v", err)
	}

	// Refreshing heartbeat restores freshness.
	t1 := t0.Add(600 * time.Millisecond)
	if err := UpdateHeartbeat(ws, t1); err != nil {
		t.Fatalf("UpdateHeartbeat refresh: %v", err)
	}
	if err := CheckRevocationFreshness(ws, t1.Add(100*time.Millisecond), 500*time.Millisecond); err != nil {
		t.Fatalf("expected refreshed heartbeat to pass, got %v", err)
	}
}

func TestFencingMonotonicAndRegression(t *testing.T) {
	ws := openTestWorkspace(t)
	scope := "tenant-a:run-42"

	last, err := LastCommittedFence(ws, scope)
	if err != nil {
		t.Fatalf("LastCommittedFence initial: %v", err)
	}
	if last != 0 {
		t.Fatalf("expected initial last_committed=0, got %d", last)
	}

	f1, err := IssueNextFence(ws, scope)
	if err != nil {
		t.Fatalf("IssueNextFence 1: %v", err)
	}
	f2, err := IssueNextFence(ws, scope)
	if err != nil {
		t.Fatalf("IssueNextFence 2: %v", err)
	}
	if f1 != 1 || f2 != 2 {
		t.Fatalf("expected monotonic tokens 1, 2; got %d, %d", f1, f2)
	}

	// Committing 0 must fail with ErrFencingRegression.
	if err := CommitFence(ws, scope, 0); !errors.Is(err, ErrFencingRegression) {
		t.Fatalf("expected ErrFencingRegression for token 0, got %v", err)
	}

	// Commit f2 (2) -> succeeds.
	if err := CommitFence(ws, scope, f2); err != nil {
		t.Fatalf("CommitFence(2): %v", err)
	}
	last, err = LastCommittedFence(ws, scope)
	if err != nil || last != 2 {
		t.Fatalf("expected last_committed=2, got %d (err=%v)", last, err)
	}

	// Stale f1 (1 <= 2) and replay f2 (2 <= 2) must fail with ErrFencingRegression.
	if err := CommitFence(ws, scope, f1); !errors.Is(err, ErrFencingRegression) {
		t.Fatalf("expected ErrFencingRegression for stale token 1, got %v", err)
	}
	if err := CommitFence(ws, scope, f2); !errors.Is(err, ErrFencingRegression) {
		t.Fatalf("expected ErrFencingRegression for replayed token 2, got %v", err)
	}

	// Direct higher commit (e.g., 5) advances last_committed and keeps IssueNextFence strictly ahead.
	if err := CommitFence(ws, scope, 5); err != nil {
		t.Fatalf("CommitFence(5): %v", err)
	}
	fNext, err := IssueNextFence(ws, scope)
	if err != nil {
		t.Fatalf("IssueNextFence after 5: %v", err)
	}
	if fNext != 6 {
		t.Fatalf("expected IssueNextFence to return 6 after commit 5, got %d", fNext)
	}

	// Separate scope maintains independent monotonic sequence.
	otherLast, err := LastCommittedFence(ws, "infra_change")
	if err != nil || otherLast != 0 {
		t.Fatalf("expected independent scope last_committed=0, got %d (err=%v)", otherLast, err)
	}
	otherF1, err := IssueNextFence(ws, "infra_change")
	if err != nil || otherF1 != 1 {
		t.Fatalf("expected independent scope first fence=1, got %d (err=%v)", otherF1, err)
	}
}

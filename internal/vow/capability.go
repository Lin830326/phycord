package vow

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Lin830326/phycord/internal/sandbox"
)

const (
	trustKeysFile    = ".phycord/trust/keys.json"
	CapabilityPrefix = "phcap_v1_"
	canonicalDomain  = "phcap_v1"
)

var (
	ErrNilWorkspace       = errors.New("vow: workspace is nil")
	ErrInvalidRole        = errors.New("vow: invalid principal role")
	ErrInvalidKeyID       = errors.New("vow: invalid key id")
	ErrInvalidPublicKey   = errors.New("vow: invalid ed25519 public key")
	ErrInvalidPrivateSeed = errors.New("vow: invalid ed25519 private seed")
	ErrKeyExists          = errors.New("vow: key id already exists in trust store")
	ErrKeyNotFound        = errors.New("vow: key id not found in trust store")
	ErrKeyInactive        = errors.New("vow: key is inactive")
	ErrInvalidToken       = errors.New("vow: invalid capability token")
	ErrInvalidSignature   = errors.New("vow: invalid capability signature")
	ErrTokenExpired       = errors.New("vow: capability token expired")
	ErrTokenNotYetValid   = errors.New("vow: capability token not yet valid")
	ErrScopeMismatch      = errors.New("vow: capability scope mismatch")
	ErrTokenRevoked       = errors.New("vow: capability token or signing key revoked")
)

var trustStoreMu sync.Mutex

// PrincipalRole identifies the authority class of a signing key or token.
type PrincipalRole string

const (
	RoleAgent    PrincipalRole = "agent"
	RoleVerifier PrincipalRole = "verifier"
	RoleHuman    PrincipalRole = "human"
)

// ValidRole reports whether role is one of the recognized principal roles.
func ValidRole(role PrincipalRole) bool {
	switch role {
	case RoleAgent, RoleVerifier, RoleHuman:
		return true
	default:
		return false
	}
}

// Valid reports whether the PrincipalRole is recognized.
func (r PrincipalRole) Valid() bool {
	return ValidRole(r)
}

// TrustKey stores a registered public verification key in .phycord/trust/keys.json.
// Private key material is never persisted in the trust store.
type TrustKey struct {
	KeyID           string        `json:"key_id"`
	Role            PrincipalRole `json:"role"`
	PublicKeyBase64 string        `json:"public_key_base64"`
	Actor           string        `json:"actor"`
	CreatedAt       time.Time     `json:"created_at"`
	Active          bool          `json:"active"`
}

type trustStore struct {
	Keys []TrustKey `json:"keys"`
}

// CapabilityToken represents a zero-trust, Ed25519-signed authorization vow
// bound to a specific principal role, scope, spec hash, target digest, and fencing token.
type CapabilityToken struct {
	TokenID      uint64        `json:"token_id"`
	KeyID        string        `json:"key_id"`
	Role         PrincipalRole `json:"role"`
	TenantID     string        `json:"tenant_id"`
	RunID        string        `json:"run_id"`
	Module       string        `json:"module"`
	SpecSHA256   string        `json:"spec_sha256"`
	Action       string        `json:"action"`
	TargetDigest string        `json:"target_digest"`
	FencingToken uint64        `json:"fencing_token"`
	IssuedAtNs   int64         `json:"issued_at_ns"`
	ExpiresAtNs  int64         `json:"expires_at_ns"`
	Signature    []byte        `json:"signature,omitempty"`
}

// VerifyScope specifies the expected claims that a CapabilityToken must match.
// Non-empty fields (and non-zero MinFencing) are enforced strictly against the token.
type VerifyScope struct {
	Role         PrincipalRole   `json:"role,omitempty"`
	AllowedRoles []PrincipalRole `json:"allowed_roles,omitempty"`
	TenantID     string          `json:"tenant_id,omitempty"`
	RunID        string          `json:"run_id,omitempty"`
	Module       string          `json:"module,omitempty"`
	SpecSHA256   string          `json:"spec_sha256,omitempty"`
	Action       string          `json:"action,omitempty"`
	TargetDigest string          `json:"target_digest,omitempty"`
	MinFencing   uint64          `json:"min_fencing,omitempty"`
}

func loadTrustStoreLocked(ws *sandbox.WorkspaceFS) (trustStore, error) {
	raw, err := ws.ReadFile(trustKeysFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return trustStore{Keys: []TrustKey{}}, nil
		}
		return trustStore{}, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return trustStore{Keys: []TrustKey{}}, nil
	}
	var ts trustStore
	if err := json.Unmarshal(raw, &ts); err != nil {
		return trustStore{}, fmt.Errorf("vow: parse trust store: %w", err)
	}
	return ts, nil
}

func saveTrustStoreLocked(ws *sandbox.WorkspaceFS, ts trustStore) error {
	if ts.Keys == nil {
		ts.Keys = []TrustKey{}
	}
	data, err := json.MarshalIndent(ts, "", "  ")
	if err != nil {
		return err
	}
	return ws.WriteFileAtomic(trustKeysFile, data)
}

// HasTrustStore reports whether .phycord/trust/keys.json exists in the workspace.
func HasTrustStore(ws *sandbox.WorkspaceFS) (bool, error) {
	if ws == nil {
		return false, ErrNilWorkspace
	}
	return ws.Exists(trustKeysFile)
}

// GenerateAndRegisterKey generates a fresh Ed25519 keypair, registers only the
// public key in .phycord/trust/keys.json, and returns the private seed hex to
// the caller without ever writing private key material to disk.
func GenerateAndRegisterKey(ws *sandbox.WorkspaceFS, keyID string, role PrincipalRole, actor string, now time.Time) (privSeedHex string, key TrustKey, err error) {
	if ws == nil {
		return "", TrustKey{}, ErrNilWorkspace
	}
	keyID = strings.TrimSpace(keyID)
	if keyID == "" {
		return "", TrustKey{}, ErrInvalidKeyID
	}
	if !ValidRole(role) {
		return "", TrustKey{}, fmt.Errorf("%w: %q", ErrInvalidRole, role)
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", TrustKey{}, fmt.Errorf("vow: generate ed25519 key: %w", err)
	}
	seed := priv.Seed()
	privSeedHex = hex.EncodeToString(seed)
	pubBase64 := base64.StdEncoding.EncodeToString(pub)

	key, err = RegisterPublicKey(ws, keyID, role, pubBase64, actor, now)
	if err != nil {
		return "", TrustKey{}, err
	}
	return privSeedHex, key, nil
}

// RegisterPublicKey validates and stores an Ed25519 public key in .phycord/trust/keys.json.
func RegisterPublicKey(ws *sandbox.WorkspaceFS, keyID string, role PrincipalRole, publicKeyBase64 string, actor string, now time.Time) (TrustKey, error) {
	if ws == nil {
		return TrustKey{}, ErrNilWorkspace
	}
	keyID = strings.TrimSpace(keyID)
	if keyID == "" {
		return TrustKey{}, ErrInvalidKeyID
	}
	if !ValidRole(role) {
		return TrustKey{}, fmt.Errorf("%w: %q", ErrInvalidRole, role)
	}
	pubBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(publicKeyBase64))
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return TrustKey{}, ErrInvalidPublicKey
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	var key TrustKey
	err = ws.WithLock("trust_keys", func() error {
		trustStoreMu.Lock()
		defer trustStoreMu.Unlock()

		ts, err := loadTrustStoreLocked(ws)
		if err != nil {
			return err
		}
		for _, existing := range ts.Keys {
			if existing.KeyID == keyID {
				return fmt.Errorf("%w: %s", ErrKeyExists, keyID)
			}
		}

		key = TrustKey{
			KeyID:           keyID,
			Role:            role,
			PublicKeyBase64: base64.StdEncoding.EncodeToString(pubBytes),
			Actor:           strings.TrimSpace(actor),
			CreatedAt:       now,
			Active:          true,
		}
		ts.Keys = append(ts.Keys, key)
		return saveTrustStoreLocked(ws, ts)
	})
	if err != nil {
		return TrustKey{}, err
	}
	return key, nil
}

// LookupKey retrieves a registered TrustKey by keyID from .phycord/trust/keys.json.
func LookupKey(ws *sandbox.WorkspaceFS, keyID string) (TrustKey, error) {
	if ws == nil {
		return TrustKey{}, ErrNilWorkspace
	}
	keyID = strings.TrimSpace(keyID)
	if keyID == "" {
		return TrustKey{}, ErrInvalidKeyID
	}

	var found TrustKey
	err := ws.WithLock("trust_keys", func() error {
		trustStoreMu.Lock()
		defer trustStoreMu.Unlock()

		ts, err := loadTrustStoreLocked(ws)
		if err != nil {
			return err
		}
		for _, k := range ts.Keys {
			if k.KeyID == keyID {
				found = k
				return nil
			}
		}
		return fmt.Errorf("%w: %s", ErrKeyNotFound, keyID)
	})
	if err != nil {
		return TrustKey{}, err
	}
	return found, nil
}

// DigestTargets computes a deterministic SHA-256 hex digest over normalized target names.
func DigestTargets(targets []string) string {
	seen := make(map[string]struct{}, len(targets))
	norm := make([]string, 0, len(targets))
	for _, t := range targets {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		norm = append(norm, t)
	}
	sort.Strings(norm)
	h := sha256.New()
	for _, t := range norm {
		var lenBuf [4]byte
		binary.BigEndian.PutUint32(lenBuf[:], uint32(len(t)))
		_, _ = h.Write(lenBuf[:])
		_, _ = h.Write([]byte(t))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func appendCanonicalString(buf *bytes.Buffer, s string) {
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(s)))
	_, _ = buf.Write(lenBuf[:])
	_, _ = buf.WriteString(s)
}

func appendCanonicalUint64(buf *bytes.Buffer, v uint64) {
	var numBuf [8]byte
	binary.BigEndian.PutUint64(numBuf[:], v)
	_, _ = buf.Write(numBuf[:])
}

// CanonicalBytes produces a deterministic, injective, big-endian binary
// representation of all CapabilityToken fields excluding Signature.
func (t CapabilityToken) CanonicalBytes() []byte {
	var buf bytes.Buffer
	appendCanonicalString(&buf, canonicalDomain)
	appendCanonicalUint64(&buf, t.TokenID)
	appendCanonicalString(&buf, t.KeyID)
	appendCanonicalString(&buf, string(t.Role))
	appendCanonicalString(&buf, t.TenantID)
	appendCanonicalString(&buf, t.RunID)
	appendCanonicalString(&buf, t.Module)
	appendCanonicalString(&buf, t.SpecSHA256)
	appendCanonicalString(&buf, t.Action)
	appendCanonicalString(&buf, t.TargetDigest)
	appendCanonicalUint64(&buf, t.FencingToken)
	appendCanonicalUint64(&buf, uint64(t.IssuedAtNs))
	appendCanonicalUint64(&buf, uint64(t.ExpiresAtNs))
	return buf.Bytes()
}

// Digest returns SHA-256(t.CanonicalBytes()).
func (t CapabilityToken) Digest() [32]byte {
	return sha256.Sum256(t.CanonicalBytes())
}

func randomNonZeroTokenID() (uint64, error) {
	var b [8]byte
	for {
		if _, err := rand.Read(b[:]); err != nil {
			return 0, err
		}
		v := binary.BigEndian.Uint64(b[:])
		if v != 0 {
			return v, nil
		}
	}
}

// SignCapability signs SHA-256(tok.CanonicalBytes()) using the Ed25519 private
// seed hex and encodes the resulting token as "phcap_v1_<base64url>".
func SignCapability(privSeedHex string, tok CapabilityToken) (encoded string, signed CapabilityToken, err error) {
	seed, err := hex.DecodeString(strings.TrimSpace(privSeedHex))
	if err != nil || len(seed) != ed25519.SeedSize {
		return "", CapabilityToken{}, ErrInvalidPrivateSeed
	}
	tok.KeyID = strings.TrimSpace(tok.KeyID)
	if tok.KeyID == "" {
		return "", CapabilityToken{}, ErrInvalidKeyID
	}
	if !ValidRole(tok.Role) {
		return "", CapabilityToken{}, fmt.Errorf("%w: %q", ErrInvalidRole, tok.Role)
	}
	if tok.ExpiresAtNs <= 0 {
		return "", CapabilityToken{}, fmt.Errorf("%w: expires_at_ns must be positive", ErrInvalidToken)
	}
	if tok.IssuedAtNs > 0 && tok.ExpiresAtNs < tok.IssuedAtNs {
		return "", CapabilityToken{}, fmt.Errorf("%w: expires_at_ns precedes issued_at_ns", ErrInvalidToken)
	}
	if tok.TokenID == 0 {
		id, err := randomNonZeroTokenID()
		if err != nil {
			return "", CapabilityToken{}, err
		}
		tok.TokenID = id
	}

	priv := ed25519.NewKeyFromSeed(seed)
	digest := tok.Digest()
	tok.Signature = ed25519.Sign(priv, digest[:])

	wire, err := json.Marshal(tok)
	if err != nil {
		return "", CapabilityToken{}, err
	}
	encoded = CapabilityPrefix + base64.RawURLEncoding.EncodeToString(wire)
	return encoded, tok, nil
}

// ParseCapability decodes a "phcap_v1_<base64url>" capability token string.
func ParseCapability(encoded string) (CapabilityToken, error) {
	trimmed := strings.TrimSpace(encoded)
	if !strings.HasPrefix(trimmed, CapabilityPrefix) {
		return CapabilityToken{}, fmt.Errorf("%w: missing %s prefix", ErrInvalidToken, CapabilityPrefix)
	}
	rawPayload := strings.TrimPrefix(trimmed, CapabilityPrefix)
	rawPayload = strings.TrimRight(rawPayload, "=")
	if rawPayload == "" {
		return CapabilityToken{}, fmt.Errorf("%w: empty payload", ErrInvalidToken)
	}
	wire, err := base64.RawURLEncoding.DecodeString(rawPayload)
	if err != nil {
		return CapabilityToken{}, fmt.Errorf("%w: base64url decode: %v", ErrInvalidToken, err)
	}
	var tok CapabilityToken
	if err := json.Unmarshal(wire, &tok); err != nil {
		return CapabilityToken{}, fmt.Errorf("%w: json decode: %v", ErrInvalidToken, err)
	}
	if len(tok.Signature) != ed25519.SignatureSize {
		return CapabilityToken{}, fmt.Errorf("%w: signature length %d", ErrInvalidSignature, len(tok.Signature))
	}
	return tok, nil
}

func matchAllowedRole(actual PrincipalRole, expected VerifyScope) bool {
	if expected.Role != "" && actual != expected.Role {
		return false
	}
	if len(expected.AllowedRoles) > 0 {
		for _, allowed := range expected.AllowedRoles {
			if actual == allowed {
				return true
			}
		}
		return false
	}
	return true
}

func checkExpectedField(name, actual, expected string) error {
	if expected != "" && actual != expected {
		return fmt.Errorf("%w: %s mismatch (got %q, want %q)", ErrScopeMismatch, name, actual, expected)
	}
	return nil
}

// VerifyCapability verifies token structure, expiry, expected scope, trust store
// key status/role, Ed25519 signature over SHA-256(CanonicalBytes()), and
// append-only revocation status.
func VerifyCapability(ws *sandbox.WorkspaceFS, tok CapabilityToken, expectedScope VerifyScope, now time.Time) error {
	if ws == nil {
		return ErrNilWorkspace
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	if tok.TokenID == 0 {
		return fmt.Errorf("%w: zero token_id", ErrInvalidToken)
	}
	if strings.TrimSpace(tok.KeyID) == "" {
		return ErrInvalidKeyID
	}
	if !ValidRole(tok.Role) {
		return fmt.Errorf("%w: %q", ErrInvalidRole, tok.Role)
	}
	if len(tok.Signature) != ed25519.SignatureSize {
		return ErrInvalidSignature
	}
	if tok.ExpiresAtNs <= 0 {
		return fmt.Errorf("%w: missing expiration", ErrInvalidToken)
	}
	if tok.IssuedAtNs > 0 && tok.ExpiresAtNs < tok.IssuedAtNs {
		return fmt.Errorf("%w: expires_at_ns precedes issued_at_ns", ErrInvalidToken)
	}

	nowNs := now.UnixNano()
	if tok.IssuedAtNs > 0 && nowNs < tok.IssuedAtNs {
		return ErrTokenNotYetValid
	}
	if nowNs >= tok.ExpiresAtNs {
		return ErrTokenExpired
	}

	if !matchAllowedRole(tok.Role, expectedScope) {
		return fmt.Errorf("%w: role %q not authorized", ErrScopeMismatch, tok.Role)
	}
	if err := checkExpectedField("tenant_id", tok.TenantID, expectedScope.TenantID); err != nil {
		return err
	}
	if err := checkExpectedField("run_id", tok.RunID, expectedScope.RunID); err != nil {
		return err
	}
	if err := checkExpectedField("module", tok.Module, expectedScope.Module); err != nil {
		return err
	}
	if err := checkExpectedField("spec_sha256", tok.SpecSHA256, expectedScope.SpecSHA256); err != nil {
		return err
	}
	if err := checkExpectedField("action", tok.Action, expectedScope.Action); err != nil {
		return err
	}
	if err := checkExpectedField("target_digest", tok.TargetDigest, expectedScope.TargetDigest); err != nil {
		return err
	}
	if expectedScope.MinFencing > 0 && tok.FencingToken < expectedScope.MinFencing {
		return fmt.Errorf("%w: fencing token %d below minimum %d", ErrFencingRegression, tok.FencingToken, expectedScope.MinFencing)
	}

	key, err := LookupKey(ws, tok.KeyID)
	if err != nil {
		return err
	}
	if !key.Active {
		return fmt.Errorf("%w: %s", ErrKeyInactive, tok.KeyID)
	}
	if !ValidRole(key.Role) || key.Role != tok.Role {
		return fmt.Errorf("%w: token role %q does not match registered key role %q", ErrScopeMismatch, tok.Role, key.Role)
	}

	pubBytes, err := base64.StdEncoding.DecodeString(key.PublicKeyBase64)
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return ErrInvalidPublicKey
	}

	digest := tok.Digest()
	if !ed25519.Verify(ed25519.PublicKey(pubBytes), digest[:], tok.Signature) {
		return ErrInvalidSignature
	}

	revoked, reason, err := IsRevoked(ws, tok.TokenID, tok.KeyID)
	if err != nil {
		return err
	}
	if revoked {
		return fmt.Errorf("%w: %s", ErrTokenRevoked, reason)
	}
	return nil
}

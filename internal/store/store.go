package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Lin830326/phycord/internal/sandbox"
)

var (
	ErrRunNotFound           = errors.New("store: run not found")
	ErrRunExists             = errors.New("store: run already exists")
	ErrInvalidIdentifier     = errors.New("store: identifier must contain only ASCII letters, digits, '_', '-' or '.' (no leading/trailing '.' or '..')")
	ErrCASConflict           = errors.New("store: CAS version conflict")
	ErrInvalidIdempotencyKey = errors.New("store: idempotency key must not be empty")
)

// ValidateID ensures module and run identifiers are single-segment safe names (supports semver dots like v1.1.0).
func ValidateID(id string) error {
	if id == "" {
		return ErrInvalidIdentifier
	}
	if id[0] == '.' || id[len(id)-1] == '.' || strings.Contains(id, "..") {
		return fmt.Errorf("%w: %q", ErrInvalidIdentifier, id)
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isAlpha && !isDigit && c != '_' && c != '-' && c != '.' {
			return fmt.Errorf("%w: %q", ErrInvalidIdentifier, id)
		}
	}
	return nil
}

type HistoryItem struct {
	From      string    `json:"from"`
	To        string    `json:"to"`
	Action    string    `json:"action"`
	Effects   []string  `json:"effects,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

type RunState struct {
	RunID                string         `json:"run_id"`
	Module               string         `json:"module"`
	TenantID             string         `json:"tenant_id,omitempty"`
	SpecSHA256           string         `json:"spec_sha256"`
	State                string         `json:"state"`
	Version              uint64         `json:"version,omitempty"`
	LastCommittedFence   uint64         `json:"last_committed_fence,omitempty"`
	PassedGates          []string            `json:"passed_gates,omitempty"`
	PassedRules          []string            `json:"passed_rules,omitempty"`
	LoopCounts           map[string]int      `json:"loop_counts,omitempty"`
	StageSteps           map[string][]string `json:"stage_steps,omitempty"`
	RunTodos             []string            `json:"run_todos,omitempty"`
	History              []HistoryItem       `json:"history,omitempty"`
	MagneticAxis         []int64        `json:"magnetic_axis,omitempty"`
	MagneticEpoch        int            `json:"magnetic_epoch,omitempty"`
	TargetInclinationPPM int64          `json:"target_inclination_ppm,omitempty"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
}

// IdempotencyRecord persists the cached response payload for an idempotent write.
type IdempotencyRecord struct {
	Key        string          `json:"key"`
	KeySHA256  string          `json:"key_sha256"`
	CreatedAt  time.Time       `json:"created_at"`
	Payload    json.RawMessage `json:"payload,omitempty"`
	RawPayload []byte          `json:"raw_payload,omitempty"`
}

type NoteStatus string

const (
	NoteProposed NoteStatus = "proposed"
	NoteVerified NoteStatus = "verified"
	NoteArchived NoteStatus = "archived"
)

type Note struct {
	ID         string     `json:"id"`
	Module     string     `json:"module"`
	Stage      string     `json:"stage,omitempty"`
	Action     string     `json:"action,omitempty"`
	Content    string     `json:"content"`
	Status     NoteStatus `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	VerifiedAt string     `json:"verified_at,omitempty"`
	VerifiedBy string     `json:"verified_by,omitempty"`
}

// Store abstracts run and note persistence so local file storage can be
// swapped for a database later without touching the engine.
type Store interface {
	SaveRun(run RunState) error
	SaveRunCAS(expectedVersion uint64, run RunState) error
	LoadRun(runID string) (RunState, error)
	ListRuns(module string) ([]RunState, error)
	LoadNotes(module string) ([]Note, error)
	SaveNotes(module string, notes []Note) error
	LoadIdempotent(key string) ([]byte, bool, error)
	SaveIdempotent(key string, payload []byte) error
}

type FileStore struct {
	ws *sandbox.WorkspaceFS
	mu sync.Mutex
}

func NewFileStore(ws *sandbox.WorkspaceFS) *FileStore {
	return &FileStore{ws: ws}
}

func runPath(runID string) string {
	return fmt.Sprintf(".phycord/runs/%s.json", runID)
}

func notesPath(module string) string {
	return fmt.Sprintf(".phycord/notes/%s.json", module)
}

func idempotencyPath(key string) (rel string, sumHex string) {
	sum := sha256.Sum256([]byte(key))
	sumHex = hex.EncodeToString(sum[:])
	return fmt.Sprintf(".phycord/idempotency/%s.json", sumHex), sumHex
}

func (s *FileStore) SaveRun(run RunState) error {
	return s.ws.WithLock("store", func() error {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.saveRunUnlocked(run)
	})
}

func (s *FileStore) saveRunUnlocked(run RunState) error {
	if err := ValidateID(run.RunID); err != nil {
		return err
	}
	if err := ValidateID(run.Module); err != nil {
		return err
	}
	if run.LoopCounts == nil {
		run.LoopCounts = map[string]int{}
	}
	data, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return err
	}
	return s.ws.WriteFileAtomic(runPath(run.RunID), data)
}

// SaveRunCAS performs optimistic compare-and-swap on RunState.Version.
// For newly created runs, expectedVersion must be 0 and Version becomes 1.
func (s *FileStore) SaveRunCAS(expectedVersion uint64, run RunState) error {
	if err := ValidateID(run.RunID); err != nil {
		return err
	}
	if err := ValidateID(run.Module); err != nil {
		return err
	}

	return s.ws.WithLock("store", func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		p := runPath(run.RunID)
		exists, err := s.ws.Exists(p)
		if err != nil {
			return err
		}
		if !exists {
			if expectedVersion != 0 {
				return fmt.Errorf("%w: run %q does not exist (expected version %d)", ErrCASConflict, run.RunID, expectedVersion)
			}
			run.Version = 1
			return s.saveRunUnlocked(run)
		}

		disk, err := s.loadRunUnlocked(run.RunID)
		if err != nil {
			return err
		}
		if disk.Version != expectedVersion {
			return fmt.Errorf("%w: run %q disk version %d != expected %d", ErrCASConflict, run.RunID, disk.Version, expectedVersion)
		}
		run.Version = expectedVersion + 1
		return s.saveRunUnlocked(run)
	})
}

func (s *FileStore) LoadRun(runID string) (RunState, error) {
	var run RunState
	err := s.ws.WithLock("store", func() error {
		s.mu.Lock()
		defer s.mu.Unlock()
		var lerr error
		run, lerr = s.loadRunUnlocked(runID)
		return lerr
	})
	return run, err
}

func (s *FileStore) loadRunUnlocked(runID string) (RunState, error) {
	if err := ValidateID(runID); err != nil {
		return RunState{}, err
	}
	p := runPath(runID)
	exists, err := s.ws.Exists(p)
	if err != nil {
		return RunState{}, err
	}
	if !exists {
		return RunState{}, ErrRunNotFound
	}
	data, err := s.ws.ReadFile(p)
	if err != nil {
		return RunState{}, err
	}
	var run RunState
	if err := json.Unmarshal(data, &run); err != nil {
		return RunState{}, err
	}
	if run.LoopCounts == nil {
		run.LoopCounts = map[string]int{}
	}
	return run, nil
}

func (s *FileStore) ListRuns(module string) ([]RunState, error) {
	if module != "" {
		if err := ValidateID(module); err != nil {
			return nil, err
		}
	}
	var runs []RunState
	err := s.ws.WithLock("store", func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		exists, err := s.ws.Exists(".phycord/runs")
		if err != nil {
			return err
		}
		if !exists {
			return nil
		}
		entries, err := s.ws.ListDir(".phycord/runs")
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			id := strings.TrimSuffix(e.Name(), ".json")
			run, err := s.loadRunUnlocked(id)
			if err != nil {
				return err
			}
			if module == "" || run.Module == module {
				runs = append(runs, run)
			}
		}
		sort.Slice(runs, func(i, j int) bool {
			return runs[i].UpdatedAt.After(runs[j].UpdatedAt)
		})
		return nil
	})
	return runs, err
}

func (s *FileStore) LoadNotes(module string) ([]Note, error) {
	if err := ValidateID(module); err != nil {
		return nil, err
	}
	var notes []Note
	err := s.ws.WithLock("store", func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		p := notesPath(module)
		exists, err := s.ws.Exists(p)
		if err != nil {
			return err
		}
		if !exists {
			return nil
		}
		data, err := s.ws.ReadFile(p)
		if err != nil {
			return err
		}
		return json.Unmarshal(data, &notes)
	})
	return notes, err
}

func (s *FileStore) SaveNotes(module string, notes []Note) error {
	if err := ValidateID(module); err != nil {
		return err
	}
	return s.ws.WithLock("store", func() error {
		s.mu.Lock()
		defer s.mu.Unlock()
		data, err := json.MarshalIndent(notes, "", "  ")
		if err != nil {
			return err
		}
		return s.ws.WriteFileAtomic(notesPath(module), data)
	})
}

// LoadIdempotent loads a cached payload for the given idempotency key.
func (s *FileStore) LoadIdempotent(key string) ([]byte, bool, error) {
	if strings.TrimSpace(key) == "" {
		return nil, false, ErrInvalidIdempotencyKey
	}
	var (
		out   []byte
		found bool
	)
	err := s.ws.WithLock("store", func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		p, _ := idempotencyPath(key)
		exists, err := s.ws.Exists(p)
		if err != nil {
			return err
		}
		if !exists {
			return nil
		}
		data, err := s.ws.ReadFile(p)
		if err != nil {
			return err
		}
		var rec IdempotencyRecord
		if err := json.Unmarshal(data, &rec); err != nil {
			return err
		}
		if rec.Key != key {
			return fmt.Errorf("store: idempotency key mismatch")
		}
		found = true
		if len(rec.Payload) > 0 {
			out = append([]byte(nil), rec.Payload...)
			return nil
		}
		if rec.RawPayload != nil {
			out = append([]byte(nil), rec.RawPayload...)
			return nil
		}
		out = []byte{}
		return nil
	})
	return out, found, err
}

// SaveIdempotent persists a response payload under the SHA-256 digest of key.
func (s *FileStore) SaveIdempotent(key string, payload []byte) error {
	if strings.TrimSpace(key) == "" {
		return ErrInvalidIdempotencyKey
	}
	return s.ws.WithLock("store", func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		p, sumHex := idempotencyPath(key)
		rec := IdempotencyRecord{
			Key:       key,
			KeySHA256: sumHex,
			CreatedAt: time.Now().UTC(),
		}
		if len(payload) > 0 && json.Valid(payload) {
			rec.Payload = append(json.RawMessage(nil), payload...)
		} else if len(payload) > 0 {
			rec.RawPayload = append([]byte(nil), payload...)
		}
		data, err := json.Marshal(rec)
		if err != nil {
			return err
		}
		return s.ws.WriteFileAtomic(p, data)
	})
}

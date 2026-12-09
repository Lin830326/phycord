package vow

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/Lin830326/phycord/internal/sandbox"
)

const fencingFile = ".phycord/trust/fencing.json"

var (
	ErrInvalidScope      = errors.New("vow: fencing scope must be non-empty")
	ErrFencingRegression = errors.New("vow: fencing token regression (token <= last_committed)")
)

var fencingMu sync.Mutex

// FenceScopeState tracks monotonically increasing fencing counters for one scope.
type FenceScopeState struct {
	NextIssued    uint64 `json:"next_issued"`
	LastCommitted uint64 `json:"last_committed"`
}

type fencingLedger struct {
	Scopes map[string]FenceScopeState `json:"scopes"`
}

func loadFencingLedgerLocked(ws *sandbox.WorkspaceFS) (fencingLedger, error) {
	raw, err := ws.ReadFile(fencingFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fencingLedger{Scopes: map[string]FenceScopeState{}}, nil
		}
		return fencingLedger{}, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return fencingLedger{Scopes: map[string]FenceScopeState{}}, nil
	}
	var ledger fencingLedger
	if err := json.Unmarshal(raw, &ledger); err != nil {
		return fencingLedger{}, fmt.Errorf("vow: parse fencing ledger: %w", err)
	}
	if ledger.Scopes == nil {
		ledger.Scopes = map[string]FenceScopeState{}
	}
	return ledger, nil
}

func saveFencingLedgerLocked(ws *sandbox.WorkspaceFS, ledger fencingLedger) error {
	if ledger.Scopes == nil {
		ledger.Scopes = map[string]FenceScopeState{}
	}
	data, err := json.MarshalIndent(ledger, "", "  ")
	if err != nil {
		return err
	}
	return ws.WriteFileAtomic(fencingFile, data)
}

// IssueNextFence allocates and persists the next monotonically increasing
// fencing token for scope (e.g. "<tenant>:<run_id>" or "<module>").
func IssueNextFence(ws *sandbox.WorkspaceFS, scope string) (uint64, error) {
	if ws == nil {
		return 0, ErrNilWorkspace
	}
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return 0, ErrInvalidScope
	}

	var issued uint64
	err := ws.WithLock("trust_fencing", func() error {
		fencingMu.Lock()
		defer fencingMu.Unlock()

		ledger, err := loadFencingLedgerLocked(ws)
		if err != nil {
			return err
		}
		st := ledger.Scopes[scope]
		issued = st.NextIssued
		if issued == 0 {
			issued = 1
		}
		if issued <= st.LastCommitted {
			issued = st.LastCommitted + 1
		}
		st.NextIssued = issued + 1
		ledger.Scopes[scope] = st

		return saveFencingLedgerLocked(ws, ledger)
	})
	if err != nil {
		return 0, err
	}
	return issued, nil
}

// CommitFence records token as the new last_committed fence for scope.
// Any token <= last_committed is rejected with ErrFencingRegression.
func CommitFence(ws *sandbox.WorkspaceFS, scope string, token uint64) error {
	if ws == nil {
		return ErrNilWorkspace
	}
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return ErrInvalidScope
	}

	return ws.WithLock("trust_fencing", func() error {
		fencingMu.Lock()
		defer fencingMu.Unlock()

		ledger, err := loadFencingLedgerLocked(ws)
		if err != nil {
			return err
		}
		st := ledger.Scopes[scope]
		if token <= st.LastCommitted {
			return fmt.Errorf("%w: scope=%q token=%d last_committed=%d", ErrFencingRegression, scope, token, st.LastCommitted)
		}
		st.LastCommitted = token
		if st.NextIssued <= token {
			st.NextIssued = token + 1
		}
		ledger.Scopes[scope] = st

		return saveFencingLedgerLocked(ws, ledger)
	})
}

// LastCommittedFence returns the highest committed fencing token for scope,
// or 0 if no token has been committed yet.
func LastCommittedFence(ws *sandbox.WorkspaceFS, scope string) (uint64, error) {
	if ws == nil {
		return 0, ErrNilWorkspace
	}
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return 0, ErrInvalidScope
	}

	var last uint64
	err := ws.WithLock("trust_fencing", func() error {
		fencingMu.Lock()
		defer fencingMu.Unlock()

		ledger, err := loadFencingLedgerLocked(ws)
		if err != nil {
			return err
		}
		last = ledger.Scopes[scope].LastCommitted
		return nil
	})
	if err != nil {
		return 0, err
	}
	return last, nil
}

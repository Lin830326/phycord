package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/Lin830326/phycord/internal/sandbox"
)

func TestFileStore_RunsAndNotes(t *testing.T) {
	ws, err := sandbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	st := NewFileStore(ws)
	now := time.Date(2026, 12, 7, 14, 0, 0, 0, time.UTC)

	r := RunState{
		RunID:      "rel-1",
		Module:     "release",
		SpecSHA256: "abc123",
		State:      "draft",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := st.SaveRun(r); err != nil {
		t.Fatalf("SaveRun failed: %v", err)
	}

	loaded, err := st.LoadRun("rel-1")
	if err != nil {
		t.Fatalf("LoadRun failed: %v", err)
	}
	if loaded.State != "draft" || loaded.SpecSHA256 != "abc123" {
		t.Fatalf("unexpected loaded run: %+v", loaded)
	}

	runs, err := st.ListRuns("release")
	if err != nil || len(runs) != 1 {
		t.Fatalf("ListRuns expected 1, got %d, err=%v", len(runs), err)
	}

	notes := []Note{{
		ID:        "n1",
		Module:    "release",
		Content:   "Always drain before deploy",
		Status:    NoteProposed,
		CreatedAt: now,
	}}
	if err := st.SaveNotes("release", notes); err != nil {
		t.Fatalf("SaveNotes failed: %v", err)
	}
	gotNotes, err := st.LoadNotes("release")
	if err != nil || len(gotNotes) != 1 || gotNotes[0].ID != "n1" {
		t.Fatalf("LoadNotes unexpected: %+v, err=%v", gotNotes, err)
	}

	badIDs := []string{"", "sub/run1", `sub\run1`, "../escape", "bad space"}
	for _, bad := range badIDs {
		rBad := r
		rBad.RunID = bad
		if err := st.SaveRun(rBad); err == nil {
			t.Errorf("SaveRun with invalid RunID %q should fail", bad)
		}
		if _, err := st.LoadNotes(bad); err == nil {
			t.Errorf("LoadNotes with invalid module %q should fail", bad)
		}
	}
}

func TestFileStore_CASAndIdempotency(t *testing.T) {
	ws, err := sandbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	st := NewFileStore(ws)
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

	r := RunState{
		RunID:              "cas-1",
		Module:             "release",
		TenantID:           "tenant-acme",
		SpecSHA256:         "deadbeef",
		State:              "draft",
		LastCommittedFence: 42,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	// Non-existent run with expectedVersion != 0 must fail with ErrCASConflict.
	if err := st.SaveRunCAS(1, r); !errors.Is(err, ErrCASConflict) {
		t.Fatalf("expected ErrCASConflict for new run with expectedVersion=1, got %v", err)
	}

	// Create with expectedVersion == 0 -> Version becomes 1.
	if err := st.SaveRunCAS(0, r); err != nil {
		t.Fatalf("initial SaveRunCAS failed: %v", err)
	}
	loaded, err := st.LoadRun("cas-1")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Version != 1 || loaded.TenantID != "tenant-acme" || loaded.LastCommittedFence != 42 {
		t.Fatalf("unexpected CAS loaded run: %+v", loaded)
	}

	// Duplicate create with expectedVersion == 0 must fail with ErrCASConflict.
	if err := st.SaveRunCAS(0, loaded); !errors.Is(err, ErrCASConflict) {
		t.Fatalf("expected ErrCASConflict on stale version 0, got %v", err)
	}

	// Valid CAS update 1 -> 2.
	loaded.State = "tested"
	if err := st.SaveRunCAS(1, loaded); err != nil {
		t.Fatalf("SaveRunCAS v1->v2 failed: %v", err)
	}
	v2, err := st.LoadRun("cas-1")
	if err != nil {
		t.Fatal(err)
	}
	if v2.Version != 2 || v2.State != "tested" {
		t.Fatalf("expected version 2 tested, got %+v", v2)
	}

	// Concurrent CAS updates on same version: only 1 should succeed.
	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	conflictCount := 0
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			candidate := v2
			candidate.State = fmt.Sprintf("race-%d", idx)
			err := st.SaveRunCAS(2, candidate)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				successCount++
			} else if errors.Is(err, ErrCASConflict) {
				conflictCount++
			} else {
				t.Errorf("unexpected CAS error: %v", err)
			}
		}(i)
	}
	wg.Wait()
	if successCount != 1 || conflictCount != 5 {
		t.Fatalf("expected 1 success and 5 conflicts, got success=%d conflict=%d", successCount, conflictCount)
	}

	// Idempotency checks.
	if _, ok, err := st.LoadIdempotent("missing-key"); err != nil || ok {
		t.Fatalf("expected missing idempotency key, got ok=%v err=%v", ok, err)
	}
	if err := st.SaveIdempotent("", []byte("{}")); !errors.Is(err, ErrInvalidIdempotencyKey) {
		t.Fatalf("expected ErrInvalidIdempotencyKey, got %v", err)
	}

	jsonPayload := []byte(`{"ok":true,"state":"prod_deployed"}`)
	key := "gate:cas-1:deploy_prod:req-99"
	if err := st.SaveIdempotent(key, jsonPayload); err != nil {
		t.Fatalf("SaveIdempotent failed: %v", err)
	}
	got, ok, err := st.LoadIdempotent(key)
	if err != nil || !ok {
		t.Fatalf("LoadIdempotent failed: ok=%v err=%v", ok, err)
	}
	if !bytes.Equal(bytes.TrimSpace(got), jsonPayload) {
		t.Fatalf("idempotent payload mismatch: got %q want %q", got, jsonPayload)
	}

	sum := sha256.Sum256([]byte(key))
	expectedPath := fmt.Sprintf(".phycord/idempotency/%s.json", hex.EncodeToString(sum[:]))
	if exists, err := ws.Exists(expectedPath); err != nil || !exists {
		t.Fatalf("expected idempotency file at %s, exists=%v err=%v", expectedPath, exists, err)
	}

	rawPayload := []byte("non-json-bytes")
	if err := st.SaveIdempotent("raw-key", rawPayload); err != nil {
		t.Fatalf("SaveIdempotent raw failed: %v", err)
	}
	gotRaw, ok, err := st.LoadIdempotent("raw-key")
	if err != nil || !ok || !bytes.Equal(gotRaw, rawPayload) {
		t.Fatalf("LoadIdempotent raw mismatch: got=%q ok=%v err=%v", gotRaw, ok, err)
	}
}

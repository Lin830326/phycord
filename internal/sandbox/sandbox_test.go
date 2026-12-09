package sandbox

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestWorkspaceFS_ValidOperations(t *testing.T) {
	dir := t.TempDir()
	ws, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer ws.Close()

	if err := ws.WriteFileAtomic(".phycord/runs/r1.json", []byte(`{"ok":true}`)); err != nil {
		t.Fatalf("WriteFileAtomic failed: %v", err)
	}

	exists, err := ws.Exists(".phycord/runs/r1.json")
	if err != nil || !exists {
		t.Fatalf("Exists expected true, got %v, err=%v", exists, err)
	}

	got, err := ws.ReadFile(".phycord/runs/r1.json")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(got) != `{"ok":true}` {
		t.Fatalf("unexpected content: %q", string(got))
	}

	if err := ws.AppendLine(".phycord/signals.jsonl", `{"id":"1"}`); err != nil {
		t.Fatalf("AppendLine 1 failed: %v", err)
	}
	if err := ws.AppendLine(".phycord/signals.jsonl", `{"id":"2"}`); err != nil {
		t.Fatalf("AppendLine 2 failed: %v", err)
	}

	lines, err := ws.ReadFile(".phycord/signals.jsonl")
	if err != nil {
		t.Fatalf("ReadFile signals failed: %v", err)
	}
	want := "{\"id\":\"1\"}\n{\"id\":\"2\"}\n"
	if string(lines) != want {
		t.Fatalf("got %q, want %q", string(lines), want)
	}
}

func TestWorkspaceFS_RejectsPathTraversal(t *testing.T) {
	parent := t.TempDir()
	workspaceDir := filepath.Join(parent, "ws")
	outsideDir := filepath.Join(parent, "outside")
	if err := os.MkdirAll(workspaceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outsideDir, 0o755); err != nil {
		t.Fatal(err)
	}
	victimPath := filepath.Join(outsideDir, "victim.txt")

	ws, err := Open(workspaceDir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer ws.Close()

	badPaths := []string{
		"../../outside/victim.txt",
		"../outside/victim.txt",
		`..\..\outside\victim.txt`,
		`..\outside\victim.txt`,
		victimPath,
		"/etc/passwd",
		`\Windows\System32\drivers\etc\hosts`,
		"",
		".",
		"..",
		"sub/../../outside/victim.txt",
	}

	for _, p := range badPaths {
		if err := ws.AppendLine(p, "pwned"); err == nil {
			t.Errorf("AppendLine(%q) should fail, but succeeded", p)
		}
		if err := ws.WriteFileAtomic(p, []byte("pwned")); err == nil {
			t.Errorf("WriteFileAtomic(%q) should fail, but succeeded", p)
		}
		if _, err := ws.ReadFile(p); err == nil {
			t.Errorf("ReadFile(%q) should fail, but succeeded", p)
		}
	}

	if _, err := os.Stat(victimPath); !os.IsNotExist(err) {
		t.Fatalf("victim file %s should not exist", victimPath)
	}
}

func TestWorkspaceFS_WithLockConcurrentAndCrossHandle(t *testing.T) {
	dir := t.TempDir()
	ws1, err := Open(dir)
	if err != nil {
		t.Fatalf("Open ws1 failed: %v", err)
	}
	defer ws1.Close()

	ws2, err := Open(dir)
	if err != nil {
		t.Fatalf("Open ws2 failed: %v", err)
	}
	defer ws2.Close()

	// Reject unsafe lock scopes.
	for _, bad := range []string{"", "../escape", "a/b", `a\b`, "has space"} {
		if err := ws1.WithLock(bad, func() error { return nil }); !errors.Is(err, ErrInvalidLockScope) {
			t.Fatalf("WithLock(%q) expected ErrInvalidLockScope, got %v", bad, err)
		}
	}

	const workers = 16
	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	// Half workers use ws1 and half use ws2 (two separate WorkspaceFS instances with distinct in-process mutexes),
	// proving OS kernel file lock serializes read-modify-write atomically.
	for i := 0; i < workers; i++ {
		wg.Add(1)
		ws := ws1
		if i%2 == 1 {
			ws = ws2
		}
		go func(w *WorkspaceFS) {
			defer wg.Done()
			err := w.WithLock("counter", func() error {
				cur := 0
				if ok, err := w.Exists(".phycord/counter.txt"); err != nil {
					return err
				} else if ok {
					raw, err := w.ReadFile(".phycord/counter.txt")
					if err != nil {
						return err
					}
					n, err := strconv.Atoi(strings.TrimSpace(string(raw)))
					if err != nil {
						return err
					}
					cur = n
				}
				return w.WriteFileAtomic(".phycord/counter.txt", []byte(strconv.Itoa(cur+1)))
			})
			if err != nil {
				errCh <- err
			}
		}(ws)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent WithLock error: %v", err)
	}

	raw, err := ws1.ReadFile(".phycord/counter.txt")
	if err != nil {
		t.Fatalf("ReadFile counter failed: %v", err)
	}
	if got := strings.TrimSpace(string(raw)); got != strconv.Itoa(workers) {
		t.Fatalf("expected counter=%d, got %q", workers, got)
	}
}

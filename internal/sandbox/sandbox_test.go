package sandbox

import (
	"os"
	"path/filepath"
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

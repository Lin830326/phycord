package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIInfo(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "phycord.exe")
	build := exec.Command("go", "build", "-ldflags", "-X main.Version=test-build", "-o", exe, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, arg := range []string{"version", "--version", "-v"} {
		out, err := exec.Command(exe, arg).Output()
		if err != nil || strings.TrimSpace(string(out)) != "phycord test-build" {
			t.Errorf("%s: got %q, %v", arg, out, err)
		}
	}
	for _, arg := range []string{"help", "--help", "-h"} {
		out, err := exec.Command(exe, arg).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "Usage:") || !strings.Contains(string(out), "--version") {
			t.Errorf("%s: expected usage and version flag, got %v", arg, err)
		}
	}
	if err := exec.Command(exe, "unknown-command").Run(); err == nil {
		t.Error("unknown command succeeded")
	}
}

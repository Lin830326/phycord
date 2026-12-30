package sandbox

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

var (
	ErrInvalidPath     = errors.New("sandbox: invalid or unsafe relative path")
	ErrSymlinkEscaped  = errors.New("sandbox: path escapes workspace root")
	ErrWorkspaceClosed = errors.New("sandbox: workspace is closed")
	ErrInvalidLockScope = errors.New("sandbox: lock scope must contain only ASCII letters, digits, '_' or '-'")
)

// WorkspaceFS wraps Go's os.Root to guarantee all file reads and writes remain
// strictly confined within the workspace root directory.
type WorkspaceFS struct {
	rootDir    string
	root       *os.Root
	lockMu     sync.Mutex
	scopeLocks map[string]*sync.Mutex
}

// Open opens a workspace root using os.OpenRoot for OS-level path containment.
func Open(rootDir string) (*WorkspaceFS, error) {
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("sandbox: resolve root: %w", err)
	}
	r, err := os.OpenRoot(abs)
	if err != nil {
		return nil, fmt.Errorf("sandbox: open root %q: %w", abs, err)
	}
	return &WorkspaceFS{
		rootDir:    abs,
		root:       r,
		scopeLocks: make(map[string]*sync.Mutex),
	}, nil
}

// RootDir returns the absolute workspace root path.
func (w *WorkspaceFS) RootDir() string {
	return w.rootDir
}

// Close releases the underlying os.Root handle.
func (w *WorkspaceFS) Close() error {
	if w.root == nil {
		return nil
	}
	err := w.root.Close()
	w.root = nil
	return err
}

// validateRelPath rejects empty paths, absolute paths, Windows drive letters,
// backslashes used for traversal, and any ".." segment.
func validateRelPath(rel string) (string, error) {
	if rel == "" {
		return "", ErrInvalidPath
	}
	if strings.ContainsRune(rel, 0) {
		return "", ErrInvalidPath
	}
	// Reject Windows-style drive letters or UNC prefixes.
	if len(rel) >= 2 && rel[1] == ':' {
		return "", ErrInvalidPath
	}
	if strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, `\`) {
		return "", ErrInvalidPath
	}

	normalized := strings.ReplaceAll(rel, `\`, "/")
	parts := strings.Split(normalized, "/")
	for _, p := range parts {
		if p == "" || p == "." || p == ".." {
			return "", ErrInvalidPath
		}
	}

	cleaned := path.Clean(normalized)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", ErrInvalidPath
	}
	return cleaned, nil
}

// ReadFile reads a file strictly inside the workspace root.
func (w *WorkspaceFS) ReadFile(rel string) ([]byte, error) {
	if w.root == nil {
		return nil, ErrWorkspaceClosed
	}
	clean, err := validateRelPath(rel)
	if err != nil {
		return nil, err
	}
	f, err := w.root.Open(clean)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// Exists reports whether a relative path exists inside the workspace root.
func (w *WorkspaceFS) Exists(rel string) (bool, error) {
	if w.root == nil {
		return false, ErrWorkspaceClosed
	}
	clean, err := validateRelPath(rel)
	if err != nil {
		return false, err
	}
	_, err = w.root.Stat(clean)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}

// ListDir lists entries in a directory inside the workspace root.
func (w *WorkspaceFS) ListDir(rel string) ([]fs.DirEntry, error) {
	if w.root == nil {
		return nil, ErrWorkspaceClosed
	}
	target := "."
	if rel != "" && rel != "." {
		clean, err := validateRelPath(rel)
		if err != nil {
			return nil, err
		}
		target = clean
	}
	f, err := w.root.Open(target)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.ReadDir(-1)
}

func (w *WorkspaceFS) ensureParentDirs(clean string) error {
	dir := path.Dir(clean)
	if dir == "." || dir == "" {
		return nil
	}
	return w.root.MkdirAll(dir, 0o755)
}

// WriteFileAtomic writes data to a temporary file in the same directory inside
// os.Root and renames it atomically onto rel.
func (w *WorkspaceFS) WriteFileAtomic(rel string, data []byte) error {
	if w.root == nil {
		return ErrWorkspaceClosed
	}
	clean, err := validateRelPath(rel)
	if err != nil {
		return err
	}
	if err := w.ensureParentDirs(clean); err != nil {
		return err
	}

	var randBuf [6]byte
	if _, err := rand.Read(randBuf[:]); err != nil {
		return err
	}
	dir := path.Dir(clean)
	base := path.Base(clean)
	tmpName := fmt.Sprintf(".%s.tmp.%s", base, hex.EncodeToString(randBuf[:]))
	tmpRel := tmpName
	if dir != "." && dir != "" {
		tmpRel = path.Join(dir, tmpName)
	}

	f, err := w.root.OpenFile(tmpRel, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		_ = w.root.Remove(tmpRel)
		return err
	}
	if err := f.Close(); err != nil {
		_ = w.root.Remove(tmpRel)
		return err
	}
	if err := w.root.Rename(tmpRel, clean); err != nil {
		_ = w.root.Remove(tmpRel)
		return err
	}
	return nil
}

// AppendLine appends a single line (adding a trailing '\n' if missing) to rel
// strictly inside the workspace root.
func (w *WorkspaceFS) AppendLine(rel, line string) error {
	if w.root == nil {
		return ErrWorkspaceClosed
	}
	clean, err := validateRelPath(rel)
	if err != nil {
		return err
	}
	if err := w.ensureParentDirs(clean); err != nil {
		return err
	}
	f, err := w.root.OpenFile(clean, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if !strings.HasSuffix(line, "\n") {
		line += "\n"
	}
	_, err = f.WriteString(line)
	return err
}

func validateLockScope(scope string) error {
	if scope == "" || len(scope) > 128 {
		return ErrInvalidLockScope
	}
	for i := 0; i < len(scope); i++ {
		c := scope[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isAlpha && !isDigit && c != '_' && c != '-' {
			return fmt.Errorf("%w: %q", ErrInvalidLockScope, scope)
		}
	}
	return nil
}

func (w *WorkspaceFS) scopeMutex(scope string) *sync.Mutex {
	w.lockMu.Lock()
	defer w.lockMu.Unlock()
	if w.scopeLocks == nil {
		w.scopeLocks = make(map[string]*sync.Mutex)
	}
	m, ok := w.scopeLocks[scope]
	if !ok {
		m = &sync.Mutex{}
		w.scopeLocks[scope] = m
	}
	return m
}

// WithLock acquires both an in-process mutex and an OS kernel-level cross-process file lock for the given scope
// (using a companion .phycord/locks/<scope>.lock file to avoid rename conflicts on Windows),
// ensuring zero TOCTOU races when multiple IDE windows or concurrent processes perform CAS/WAL/Fencing writes.
func (w *WorkspaceFS) WithLock(scope string, fn func() error) error {
	if w.root == nil {
		return ErrWorkspaceClosed
	}
	if err := validateLockScope(scope); err != nil {
		return err
	}
	if fn == nil {
		return nil
	}

	mu := w.scopeMutex(scope)
	mu.Lock()
	defer mu.Unlock()

	if w.root == nil {
		return ErrWorkspaceClosed
	}

	lockRel := path.Join(".phycord/locks", scope+".lock")
	if err := w.ensureParentDirs(lockRel); err != nil {
		return err
	}
	f, err := w.root.OpenFile(lockRel, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return fmt.Errorf("sandbox: open lock file %s: %w", lockRel, err)
	}
	if err := lockFile(f); err != nil {
		_ = f.Close()
		return err
	}
	defer func() {
		_ = unlockFile(f)
		_ = f.Close()
	}()

	return fn()
}

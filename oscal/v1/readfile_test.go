package oscal

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadFileReadsAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.json")
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := readFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "{}" {
		t.Errorf("readFile = %q, want %q", got, "{}")
	}
}

func TestReadFileMissingPathIsNotFound(t *testing.T) { // ERR-006.01, ERR-006.02
	path := filepath.Join(t.TempDir(), "missing.json")
	_, err := readFile(path)
	if err == nil {
		t.Fatal("readFile gave no error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = false for %v", err)
	}
	if errors.Is(err, ErrParse) {
		t.Errorf("errors.Is(err, ErrParse) = true for %v", err)
	}
	if errors.Is(err, ErrRead) {
		t.Errorf("errors.Is(err, ErrRead) = true for %v", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("message %q does not name the path %q", err.Error(), path)
	}
}

// requireReadError checks that err is a read error for path, as [ERR-012] says.
func requireReadError(t *testing.T, path string, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("readFile gave no error")
	}
	if !errors.Is(err, ErrRead) {
		t.Errorf("errors.Is(err, ErrRead) = false for %v", err)
	}
	if errors.Is(err, ErrParse) {
		t.Errorf("errors.Is(err, ErrParse) = true for %v", err)
	}
	if errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = true for %v", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("message %q does not name the path %q", err.Error(), path)
	}
}

func TestReadFileDirectoryIsAReadError(t *testing.T) { // ERR-012.01, ERR-012.03
	path := t.TempDir()
	_, err := readFile(path)
	requireReadError(t, path, err)
}

func TestReadFileWithoutPermissionIsAReadError(t *testing.T) { // ERR-012.02
	if os.Geteuid() == 0 {
		t.Skip("the user id 0 can read each file")
	}
	path := filepath.Join(t.TempDir(), "secret.json")
	if err := os.WriteFile(path, []byte("{}"), 0o000); err != nil {
		t.Fatal(err)
	}
	_, err := readFile(path)
	requireReadError(t, path, err)
}

func TestReadFileSymbolicLinkLoopIsAReadError(t *testing.T) { // ERR-012.03
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	if err := os.Symlink(b, a); err != nil {
		t.Skipf("the platform cannot make a symbolic link: %v", err)
	}
	if err := os.Symlink(a, b); err != nil {
		t.Fatal(err)
	}
	_, err := readFile(a)
	requireReadError(t, a, err)
}

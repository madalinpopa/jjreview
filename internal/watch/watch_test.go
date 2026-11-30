package watch_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/madalinpopa/jjreview/internal/watch"
)

const (
	delay   = 50 * time.Millisecond
	settle  = 400 * time.Millisecond
	timeout = 5 * time.Second
)

type tracked struct {
	mu    sync.Mutex
	files []string
}

func (tr *tracked) set(files ...string) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.files = files
}

func (tr *tracked) list(context.Context) ([]string, error) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return tr.files, nil
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}

func start(t *testing.T, dir string, tr *tracked) *watch.Watcher {
	t.Helper()
	w, err := watch.New(t.Context(), dir, delay, tr.list)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return w
}

func expectChange(t *testing.T, w *watch.Watcher) {
	t.Helper()
	select {
	case _, ok := <-w.Changes():
		if !ok {
			t.Fatal("Changes() closed, want a change")
		}
	case <-time.After(timeout):
		t.Fatal("Changes() sent nothing, want a change")
	}
}

func expectQuiet(t *testing.T, w *watch.Watcher) {
	t.Helper()
	select {
	case <-w.Changes():
		t.Fatal("Changes() sent a change, want none")
	case <-time.After(settle):
	}
}

func TestWatcher_success(t *testing.T) {
	t.Parallel()

	t.Run("reports a write to a tracked file", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		write(t, filepath.Join(dir, "a.txt"), "a")
		tr := &tracked{}
		tr.set("a.txt")
		w := start(t, dir, tr)

		write(t, filepath.Join(dir, "a.txt"), "changed")

		expectChange(t, w)
	})

	t.Run("reports a write in a nested tracked directory", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		write(t, filepath.Join(dir, "sub", "deep", "a.txt"), "a")
		tr := &tracked{}
		tr.set(filepath.Join("sub", "deep", "a.txt"))
		w := start(t, dir, tr)

		write(t, filepath.Join(dir, "sub", "new.txt"), "new")

		expectChange(t, w)
	})

	t.Run("coalesces a burst of writes into one change", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		write(t, filepath.Join(dir, "a.txt"), "a")
		tr := &tracked{}
		tr.set("a.txt")
		w := start(t, dir, tr)

		for _, content := range []string{"1", "2", "3", "4", "5"} {
			write(t, filepath.Join(dir, "a.txt"), content)
		}

		expectChange(t, w)
		expectQuiet(t, w)
	})

	t.Run("watches a directory once its files are tracked", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		write(t, filepath.Join(dir, "a.txt"), "a")
		tr := &tracked{}
		tr.set("a.txt")
		w := start(t, dir, tr)
		tr.set("a.txt", filepath.Join("sub", "b.txt"))

		write(t, filepath.Join(dir, "sub", "b.txt"), "b")
		expectChange(t, w)
		write(t, filepath.Join(dir, "sub", "b.txt"), "changed")

		expectChange(t, w)
	})

	t.Run("watches a tracked directory again after it is recreated", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		sub := filepath.Join(dir, "sub")
		write(t, filepath.Join(sub, "b.txt"), "b")
		tr := &tracked{}
		tr.set(filepath.Join("sub", "b.txt"))
		w := start(t, dir, tr)

		if err := os.RemoveAll(sub); err != nil {
			t.Fatalf("RemoveAll() error = %v", err)
		}
		write(t, filepath.Join(sub, "b.txt"), "back")
		expectChange(t, w)
		write(t, filepath.Join(sub, "b.txt"), "changed")

		expectChange(t, w)
	})

	t.Run("closes Changes when the context ends", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(t.Context())
		tr := &tracked{}
		w, err := watch.New(ctx, t.TempDir(), delay, tr.list)
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		cancel()

		select {
		case _, ok := <-w.Changes():
			if ok {
				t.Error("Changes() sent a change, want it closed")
			}
		case <-time.After(timeout):
			t.Error("Changes() still open after the context ended")
		}
	})
}

func TestWatcher_quiet(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"an untracked directory": filepath.Join("build", "out.bin"),
		"the .jj directory":      filepath.Join(".jj", "repo", "op"),
		"the .git directory":     filepath.Join(".git", "HEAD"),
	}
	for name, path := range tests {
		t.Run("ignores a write in "+name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			write(t, filepath.Join(dir, "a.txt"), "a")
			write(t, filepath.Join(dir, path), "old")
			tr := &tracked{}
			tr.set("a.txt")
			w := start(t, dir, tr)

			write(t, filepath.Join(dir, path), "new")

			expectQuiet(t, w)
		})
	}

	t.Run("ignores creating the .jj and .git directories", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		tr := &tracked{}
		w := start(t, dir, tr)

		write(t, filepath.Join(dir, ".jj", "x"), "x")
		write(t, filepath.Join(dir, ".git", "x"), "x")

		expectQuiet(t, w)
	})
}

func TestNew_failed(t *testing.T) {
	t.Parallel()

	t.Run("returns the error of listing the tracked files", func(t *testing.T) {
		t.Parallel()
		errList := errors.New("jj failed")

		_, err := watch.New(t.Context(), t.TempDir(), delay, func(context.Context) ([]string, error) { return nil, errList })

		if !errors.Is(err, errList) {
			t.Errorf("New() error = %v, want %v", err, errList)
		}
	})

	t.Run("fails for a missing directory", func(t *testing.T) {
		t.Parallel()
		tr := &tracked{}

		_, err := watch.New(t.Context(), filepath.Join(t.TempDir(), "missing"), delay, tr.list)

		if err == nil {
			t.Error("New() error = nil, want an error")
		}
	})
}

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/madalinpopa/jjreview/internal/tui"
)

func TestRepoWatcher_files(t *testing.T) {
	t.Parallel()
	t.Run("a new root replaces the watched one", func(t *testing.T) {
		t.Parallel()
		first, second := t.TempDir(), t.TempDir()
		for _, dir := range []string{first, second} {
			if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o600); err != nil {
				t.Fatalf("WriteFile() error = %v", err)
			}
		}
		changes := make(chan string, 8)
		w := &repoWatcher{
			ctx: t.Context(),
			list: func(string) func(context.Context) ([]string, error) {
				return func(context.Context) ([]string, error) { return []string{"a.txt"}, nil }
			},
			send: func(tea.Msg) { changes <- "changed" },
		}
		if err := w.watch(first).Files; err != nil {
			t.Fatalf("watch(%q) error = %v", first, err)
		}

		if err := w.watch(second).Files; err != nil {
			t.Fatalf("watch(%q) error = %v", second, err)
		}
		if err := os.WriteFile(filepath.Join(first, "a.txt"), []byte("old root"), 0o600); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}

		select {
		case <-changes:
			t.Fatal("watcher reported a change in the replaced root")
		case <-time.After(4 * watchDelay):
		}
		if err := os.WriteFile(filepath.Join(second, "a.txt"), []byte("new root"), 0o600); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
		select {
		case <-changes:
		case <-time.After(5 * time.Second):
			t.Fatal("watcher reported no change in the new root")
		}
	})
}

func operationRepo(t *testing.T) (string, func(args ...string)) {
	t.Helper()
	if _, err := exec.LookPath("jj"); err != nil {
		t.Skip("jj not found on PATH")
	}
	dir, config := t.TempDir(), filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(config, nil, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	jj := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "jj", append([]string{"--no-pager"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "JJ_CONFIG="+config, "JJ_USER=Test", "JJ_EMAIL=test@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("jj %v: %v: %s", args, err, out)
		}
	}
	jj("git", "init", ".")
	return dir, jj
}

func noFiles(string) func(context.Context) ([]string, error) {
	return func(context.Context) ([]string, error) { return nil, nil }
}

func expectOperation(t *testing.T, messages <-chan tea.Msg) {
	t.Helper()
	for {
		select {
		case msg := <-messages:
			if _, ok := msg.(tui.OperationsChangedMsg); ok {
				return
			}
		case <-time.After(5 * time.Second):
			t.Fatal("watcher reported no jj operation")
		}
	}
}

func TestRepoWatcher_operations(t *testing.T) {
	t.Parallel()
	for name, secondary := range map[string]bool{"main workspace": false, "secondary workspace": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root, jj := operationRepo(t)
			if secondary {
				root = filepath.Join(t.TempDir(), "other")
				jj("workspace", "add", root)
			}
			messages := make(chan tea.Msg, 8)
			w := &repoWatcher{ctx: t.Context(), list: noFiles, send: func(msg tea.Msg) { messages <- msg }}
			if got := w.watch(root); got.Files != nil || got.Operations != nil {
				t.Fatalf("watch() = %+v, want no errors", got)
			}

			jj("new", "-m", "outside")

			expectOperation(t, messages)
		})
	}

	t.Run("a new root replaces the watched repository", func(t *testing.T) {
		t.Parallel()
		first, jjFirst := operationRepo(t)
		second, jjSecond := operationRepo(t)
		messages := make(chan tea.Msg, 8)
		w := &repoWatcher{ctx: t.Context(), list: noFiles, send: func(msg tea.Msg) { messages <- msg }}
		w.watch(first)
		w.watch(second)

		jjFirst("new")

		select {
		case msg := <-messages:
			t.Fatalf("watcher sent %T for the replaced repository", msg)
		case <-time.After(4 * watchDelay):
		}
		jjSecond("new")
		expectOperation(t, messages)
	})

	t.Run("files are watched without an operation log", func(t *testing.T) {
		t.Parallel()
		w := &repoWatcher{ctx: t.Context(), list: noFiles, send: func(tea.Msg) {}}

		got := w.watch(t.TempDir())

		if got.Files != nil || got.Operations == nil {
			t.Errorf("watch() = %+v, want only an operations error", got)
		}
	})
}

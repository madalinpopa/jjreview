package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestFileWatcher_success(t *testing.T) {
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
		w := &fileWatcher{
			ctx: t.Context(),
			list: func(string) func(context.Context) ([]string, error) {
				return func(context.Context) ([]string, error) { return []string{"a.txt"}, nil }
			},
			send: func(msg tea.Msg) { changes <- "changed" },
		}
		if err := w.watch(first); err != nil {
			t.Fatalf("watch(%q) error = %v", first, err)
		}

		if err := w.watch(second); err != nil {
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

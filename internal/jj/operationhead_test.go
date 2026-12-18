package jj_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/madalinpopa/jjreview/internal/jj"
)

func TestOperationHeads_success(t *testing.T) {
	dir := newRepo(t)
	other := filepath.Join(t.TempDir(), "other")
	runJJ(t, dir, "workspace", "add", "--name", "feature", other)
	op, err := newClient(t, dir).CurrentOperation(t.Context())
	if err != nil {
		t.Fatalf("CurrentOperation() error = %v", err)
	}

	for name, root := range map[string]string{"main workspace": dir, "secondary workspace": other} {
		t.Run(name, func(t *testing.T) {
			heads, err := jj.OperationHeads(root)
			if err != nil {
				t.Fatalf("OperationHeads() error = %v", err)
			}

			entries, err := os.ReadDir(heads)
			if err != nil {
				t.Fatalf("ReadDir() error = %v", err)
			}
			if len(entries) != 1 || entries[0].Name() != op {
				t.Errorf("operation heads = %v, want only %s", entries, op)
			}
		})
	}
}

func TestOperationHeads_failed(t *testing.T) {
	t.Parallel()

	if got, err := jj.OperationHeads(t.TempDir()); err == nil {
		t.Errorf("OperationHeads() = %q, want an error", got)
	}
}

func TestCurrentOperation_success(t *testing.T) {
	dir := newRepo(t)
	client := newClient(t, dir)
	operation := func(read func() (string, error)) string {
		t.Helper()
		id, err := read()
		if err != nil {
			t.Fatalf("read operation: %v", err)
		}
		return id
	}
	current := func() string {
		return operation(func() (string, error) { return client.CurrentOperation(t.Context()) })
	}
	before := current()
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("new\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if got := current(); got != before {
		t.Errorf("CurrentOperation() after an edit = %s, want %s without a snapshot", got, before)
	}
	snapshot := operation(func() (string, error) { return client.SnapshotOperation(t.Context()) })
	if snapshot == before {
		t.Error("SnapshotOperation() returned the operation before the edit")
	}
	if got := current(); got != snapshot {
		t.Errorf("CurrentOperation() after the snapshot = %s, want %s", got, snapshot)
	}
}

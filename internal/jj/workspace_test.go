package jj_test

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/madalinpopa/jjreview/internal/jj"
)

func TestWorkspaces_success(t *testing.T) {
	t.Run("lists every workspace with its root and working-copy change", func(t *testing.T) {
		dir := newRepo(t)
		runJJ(t, dir, "describe", "-m", "main work")
		other := filepath.Join(t.TempDir(), "other")
		runJJ(t, dir, "workspace", "add", "--name", "feature", other)
		runJJ(t, other, "describe", "-m", "feature work")
		client := newClient(t, dir)
		mainWC, err := client.Change(t.Context(), "@")
		if err != nil {
			t.Fatalf("Change(@) error = %v", err)
		}
		featureWC, err := newClient(t, other).Change(t.Context(), "@")
		if err != nil {
			t.Fatalf("Change(@) in feature error = %v", err)
		}

		got, err := client.Workspaces(t.Context())
		if err != nil {
			t.Fatalf("Workspaces() error = %v", err)
		}

		want := []jj.Workspace{
			{Name: "default", Root: resolve(t, dir), ChangeID: mainWC.ChangeID, Description: "main work\n", Current: true},
			{Name: "feature", Root: resolve(t, other), ChangeID: featureWC.ChangeID, Description: "feature work\n"},
		}
		if len(got) != len(want) {
			t.Fatalf("Workspaces() = %+v, want %+v", got, want)
		}
		for i := range want {
			got[i].Root = resolve(t, got[i].Root)
			if got[i] != want[i] {
				t.Errorf("Workspaces()[%d] = %+v, want %+v", i, got[i], want[i])
			}
		}
	})
}

func TestWorkspacesCurrent_success(t *testing.T) {
	t.Run("marks the workspace jj runs in as current", func(t *testing.T) {
		dir := newRepo(t)
		other := filepath.Join(t.TempDir(), "other")
		runJJ(t, dir, "workspace", "add", "--name", "feature", other)

		got, err := newClient(t, dir).At(other).Workspaces(t.Context())
		if err != nil {
			t.Fatalf("At(%q).Workspaces() error = %v", other, err)
		}

		current := map[string]bool{}
		for _, w := range got {
			current[w.Name] = w.Current
		}
		if want := map[string]bool{"default": false, "feature": true}; !maps.Equal(current, want) {
			t.Errorf("At(%q).Workspaces() current = %v, want %v", other, current, want)
		}
	})
}

func TestAt_success(t *testing.T) {
	t.Run("runs jj in the given workspace", func(t *testing.T) {
		dir := newRepo(t)
		other := filepath.Join(t.TempDir(), "other")
		runJJ(t, dir, "workspace", "add", "--name", "feature", other)
		client := newClient(t, dir)

		got, err := client.At(other).WorkspaceRoot(t.Context())
		if err != nil {
			t.Fatalf("At(%q).WorkspaceRoot() error = %v", other, err)
		}

		if resolve(t, got) != resolve(t, other) {
			t.Errorf("At(%q).WorkspaceRoot() = %q, want %q", other, got, other)
		}
	})
}

func resolve(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("EvalSymlinks(%q) error = %v", path, err)
	}
	return resolved
}

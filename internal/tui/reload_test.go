package tui_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/madalinpopa/jjreview/internal/diff"
	"github.com/madalinpopa/jjreview/internal/jj"
	"github.com/madalinpopa/jjreview/internal/tui"
)

func TestReload_success(t *testing.T) {
	t.Run("loads the new changes of the revision", func(t *testing.T) {
		src := newSource()
		m := loaded(t, src)
		src.files = append(src.files, diff.File{OldPath: "notes.txt", NewPath: "notes.txt", Binary: true})

		m = filesChanged(t, m)

		assertContains(t, view(m), "notes.txt")
	})

	t.Run("loads the reviewed change only while it is the working copy", func(t *testing.T) {
		src := newSource()
		m := loaded(t, src)

		filesChanged(t, m)

		if got, want := src.changeRevs[len(src.changeRevs)-1], jj.WorkingCopyRevset("kxyzabcdefgh"); got != want {
			t.Errorf("Change() last rev = %q, want %q", got, want)
		}
	})

	t.Run("keeps the current file", func(t *testing.T) {
		m := filesChanged(t, press(t, loaded(t, newSource()), "tab", "j", "tab"))

		if got := m.CurrentFile(); got != "src/main.go" {
			t.Errorf("CurrentFile() = %q, want %q", got, "src/main.go")
		}
	})

	t.Run("reloads the revision left after a commit", func(t *testing.T) {
		src := newSource()
		m := press(t, loaded(t, src), "tab", "j", "tab", "space", "c", "ctrl+s")

		filesChanged(t, m)

		if got, want := src.changeRevs[len(src.changeRevs)-1], jj.WorkingCopyRevset("rest1zzzzzzzzzz"); got != want {
			t.Errorf("Change() last rev = %q, want %q", got, want)
		}
	})

	t.Run("@ retries after a failed load", func(t *testing.T) {
		src := newSource()
		src.err = errors.New("revision not found")
		m := loaded(t, src)
		src.err = nil

		m = press(t, m, "@")

		assertMissing(t, view(m), "revision not found")
		if got := m.CurrentFile(); got != "src/ui/view.go" {
			t.Errorf("CurrentFile() = %q, want %q", got, "src/ui/view.go")
		}
	})
}

func TestReload_workingCopyMoved(t *testing.T) {
	src := newSource()
	m := press(t, loaded(t, src), "tab", "j", "tab")
	src.revErrs = map[string]error{jj.WorkingCopyRevset("kxyzabcdefgh"): fmt.Errorf("jj log: %w", jj.ErrNoRevision)}
	src.files = []diff.File{imageFile()}

	m = filesChanged(t, m)

	got := view(m)
	assertContains(t, got, "working copy moved; press @ to review it", "README.md")
	assertMissing(t, got, "no commits")
	if file := m.CurrentFile(); file != "src/main.go" {
		t.Errorf("CurrentFile() = %q, want %q", file, "src/main.go")
	}
}

func TestReload_reloading(t *testing.T) {
	t.Run("c does not open the commit modal until the reload arrives", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab", "space")
		m, reload := update(t, m, tui.FilesChangedMsg{})

		m = press(t, m, "c")

		if m.ModalOpen() {
			t.Fatal("ModalOpen() = true during reload, want false")
		}
		assertContains(t, view(m), "reloading change…")

		m = press(t, run(t, m, reload), "c")

		if !m.ModalOpen() {
			t.Error("ModalOpen() = false after reload, want true")
		}
	})
}

func TestReload_workingCopyMovedNotWorkingCopy(t *testing.T) {
	t.Run("e does not open the editor", func(t *testing.T) {
		var opened []string
		src := newSource()
		m := withEditor(press(t, loaded(t, src), "tab", "j", "tab"), &opened)
		src.revErrs = map[string]error{jj.WorkingCopyRevset("kxyzabcdefgh"): fmt.Errorf("jj log: %w", jj.ErrNoRevision)}
		m = filesChanged(t, m)

		m = press(t, m, "e")

		if len(opened) != 0 {
			t.Errorf("opened = %v, want nothing", opened)
		}
		assertContains(t, view(m), "not the working copy; press @ to edit files")
	})
}

func TestReload_workingCopyMovedAfterFailedReload(t *testing.T) {
	src := newSource()
	m := press(t, loaded(t, src), "tab", "j", "tab")
	src.err = errors.New("jj exploded")
	m = filesChanged(t, m)
	src.err = nil
	src.revErrs = map[string]error{jj.WorkingCopyRevset("kxyzabcdefgh"): fmt.Errorf("jj log: %w", jj.ErrNoRevision)}

	m = filesChanged(t, m)

	got := view(m)
	assertMissing(t, got, "jj exploded")
	assertContains(t, got, "working copy moved; press @ to review it", "new line")
	if file := m.CurrentFile(); file != "src/main.go" {
		t.Errorf("CurrentFile() = %q, want %q", file, "src/main.go")
	}
}

func TestReload_diffLookupFailed(t *testing.T) {
	src := newSource()
	m := loaded(t, src)
	src.diffErrs = map[string]error{"commit1": fmt.Errorf("jj diff: %w", jj.ErrNoRevision)}

	m = filesChanged(t, m)

	got := view(m)
	assertMissing(t, got, "working copy moved")
	assertContains(t, got, "load diff")
}

func TestReload_openAfterFailedReload(t *testing.T) {
	src := revisionSource()
	m := loaded(t, src)
	src.err = errors.New("jj exploded")
	m = filesChanged(t, m)
	assertContains(t, view(m), "jj exploded")
	src.err = nil

	m = press(t, m, "2", "g", "enter")

	assertReviewTab(t, m)
	assertMissing(t, view(m), "jj exploded")
	assertContains(t, view(m), "src/ui/view.go")
}

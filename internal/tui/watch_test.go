package tui_test

import (
	"testing"

	"github.com/madalinpopa/jjreview/internal/diff"
	"github.com/madalinpopa/jjreview/internal/tui"
)

func filesChanged(t *testing.T, m tui.Model) tui.Model {
	t.Helper()
	m, cmd := update(t, m, tui.FilesChangedMsg{})
	return run(t, m, cmd)
}

func TestFilesChanged_success(t *testing.T) {
	t.Run("reloads the working copy", func(t *testing.T) {
		src := newSource()
		m := loaded(t, src)
		src.files = append(src.files, diff.File{OldPath: "notes.txt", NewPath: "notes.txt", Binary: true})

		m = filesChanged(t, m)

		assertContains(t, view(m), "notes.txt")
	})

	t.Run("keeps the current file and the cursor", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab", "j")
		before := m.Cursor()

		m = filesChanged(t, m)

		if got := m.CurrentFile(); got != "src/main.go" {
			t.Errorf("CurrentFile() = %q, want %q", got, "src/main.go")
		}
		if got := m.Cursor(); got != before {
			t.Errorf("Cursor() = %d, want %d", got, before)
		}
	})

	t.Run("keeps the selection while it reloads", func(t *testing.T) {
		src := newSource()
		m := press(t, loaded(t, src), "tab", "j", "tab", "space")
		src.files = append(src.files, diff.File{OldPath: "notes.txt", NewPath: "notes.txt", Binary: true})

		m = filesChanged(t, m)

		assertContains(t, view(m), "notes.txt", "1 hunk selected")
	})

	t.Run("reports the selected lines an edit changed", func(t *testing.T) {
		src := newSource()
		m := press(t, loaded(t, src), "tab", "j", "tab", "space")
		edited := mainFile()
		edited.Hunks[0].Lines[2].Text = "edited line"
		src.files = []diff.File{edited}

		m = filesChanged(t, m)

		assertContains(t, view(m), "1 hunk selected (1 line)", "1 selected line changed and was unselected")
	})

	t.Run("keeps an open line range and reloads after it ends", func(t *testing.T) {
		for _, k := range []string{"v", "V"} {
			src := newSource()
			m := press(t, loaded(t, src), "tab", "j", "tab", k, "j")
			src.files = append(src.files, diff.File{OldPath: "notes.txt", NewPath: "notes.txt", Binary: true})

			m = filesChanged(t, m)
			ranging := view(m)
			m = press(t, m, "esc")

			assertMissing(t, ranging, "notes.txt")
			assertContains(t, ranging, "a range")
			assertContains(t, view(m), "notes.txt")
		}
	})

	t.Run("reloads after the commit dialog closes", func(t *testing.T) {
		src := newSource()
		m := press(t, loaded(t, src), "tab", "j", "tab", "space", "c")
		m = filesChanged(t, m)
		src.files = append(src.files, diff.File{OldPath: "notes.txt", NewPath: "notes.txt", Binary: true})

		m = press(t, m, "esc", "space")

		assertContains(t, view(m), "notes.txt")
	})

	t.Run("keeps the cursor in the full file", func(t *testing.T) {
		m := press(t, onMain(t, fullSource()), "f", "G")
		before := m.Cursor()

		m = filesChanged(t, m)

		if got := m.Cursor(); got != before {
			t.Errorf("Cursor() = %d, want %d", got, before)
		}
	})

	t.Run("keeps the cursor in the full file across back-to-back reloads", func(t *testing.T) {
		m := press(t, onMain(t, fullSource()), "f", "G")
		before := m.Cursor()

		m, first := update(t, m, tui.FilesChangedMsg{})
		m, _ = update(t, m, tui.FilesChangedMsg{})
		m = run(t, m, first)

		if got := m.Cursor(); got != before {
			t.Errorf("Cursor() = %d, want %d", got, before)
		}
	})

	t.Run("@ clears the pending change", func(t *testing.T) {
		src := newSource()
		m := filesChanged(t, press(t, loaded(t, src), "tab", "j", "tab", "v"))
		loads := len(src.changeRevs)

		press(t, m, "@")

		if got := len(src.changeRevs) - loads; got != 1 {
			t.Errorf("Change() calls after @ = %d, want 1", got)
		}
	})

	t.Run("waits for the review tab", func(t *testing.T) {
		src := newSource()
		m := press(t, loaded(t, src), "2")
		loads := len(src.changeRevs)

		m = filesChanged(t, m)
		waiting := len(src.changeRevs)
		press(t, m, "1")

		if waiting != loads {
			t.Errorf("Change() calls on the log tab = %d, want %d", waiting-loads, 0)
		}
		if got := len(src.changeRevs); got != loads+1 {
			t.Errorf("Change() calls after returning = %d, want %d", got-loads, 1)
		}
	})

	t.Run("reloads once a change arrives during a load", func(t *testing.T) {
		src := newSource()
		m := loaded(t, src)
		m, reload := update(t, m, tui.FilesChangedMsg{})
		stale := reload()
		src.files = append(src.files, diff.File{OldPath: "notes.txt", NewPath: "notes.txt", Binary: true})

		m = filesChanged(t, m)
		m, cmd := update(t, m, stale)
		m = run(t, m, cmd)

		assertContains(t, view(m), "notes.txt")
	})
}

func TestFilesChanged_ignored(t *testing.T) {
	t.Run("leaves a revision that is not the working copy alone", func(t *testing.T) {
		src := revisionSource()
		m := press(t, loaded(t, src), reviewParent()...)
		loads := len(src.changeRevs)

		filesChanged(t, m)

		if got := len(src.changeRevs); got != loads {
			t.Errorf("Change() calls = %d, want %d", got, loads)
		}
	})

	t.Run("leaves the open commit dialog alone", func(t *testing.T) {
		src := newSource()
		m := press(t, loaded(t, src), "tab", "j", "tab", "space", "c")
		loads := len(src.changeRevs)

		m = filesChanged(t, m)

		if got := len(src.changeRevs); got != loads {
			t.Errorf("Change() calls = %d, want %d", got, loads)
		}
		if !m.ModalOpen() {
			t.Error("the commit dialog closed, want it open")
		}
	})
}

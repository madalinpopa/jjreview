package tui_test

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/madalinpopa/jjreview/internal/tui"
)

func quits(t *testing.T, m tui.Model, k string) bool {
	t.Helper()
	_, cmd := update(t, m, keyMsg(k))
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestDiscard_quit(t *testing.T) {
	t.Run("q with selected hunks asks before quitting", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "space")

		if quits(t, m, "q") {
			t.Fatal("q quit with a selected hunk, want a warning first")
		}
		m = press(t, m, "q")
		assertContains(t, view(m), "press q again to drop 1 selected hunk", "1 hunk selected")
		if !quits(t, m, "q") {
			t.Error("second q did not quit")
		}
	})

	t.Run("q counts the hunks selected in other changes", func(t *testing.T) {
		m := press(t, loaded(t, revisionSource()), "space")
		m = press(t, m, reviewParent()...)

		if quits(t, m, "q") {
			t.Fatal("q quit with a hunk selected in another change, want a warning first")
		}
		assertContains(t, view(press(t, m, "q")), "press q again to drop 1 selected hunk (1 in other changes)")
		assertContains(t, view(press(t, m, "space", "q")), "press q again to drop 2 selected hunks (1 in other changes)")
	})

	t.Run("another key cancels the pending quit", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "space", "q", "j")

		if quits(t, m, "q") {
			t.Error("q after j quit, want a new warning")
		}
	})

	t.Run("ctrl+c quits with selected hunks", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "space")

		if !quits(t, m, "ctrl+c") {
			t.Error("ctrl+c did not quit")
		}
	})
}

func TestDiscard_load(t *testing.T) {
	t.Run("@ leaves another revision at once and remembers its selected hunks", func(t *testing.T) {
		src := revisionSource()
		m := press(t, press(t, loaded(t, src), reviewParent()...), "space")

		m = press(t, m, "@")

		assertContains(t, view(m), "@ kxyzabcd", "nothing selected")
		m = press(t, m, reviewParent()...)
		assertContains(t, view(m), "@ pqrspare", "1 hunk selected")
	})

	t.Run("R keeps the selected hunks and loads at once", func(t *testing.T) {
		src := revisionSource()
		m := press(t, loaded(t, src), "space")
		calls := len(src.changeRevs)

		m = press(t, m, "R")

		if got := len(src.changeRevs); got != calls+1 {
			t.Errorf("Change() calls = %d, want %d", got, calls+1)
		}
		assertContains(t, view(m), "1 hunk selected")
	})

	t.Run("loads at once without selected hunks", func(t *testing.T) {
		src := revisionSource()
		m := loaded(t, src)
		calls := len(src.changeRevs)

		press(t, m, "R")

		if got := len(src.changeRevs); got != calls+1 {
			t.Errorf("Change() calls = %d, want %d", got, calls+1)
		}
	})
}

func TestDiscard_edit(t *testing.T) {
	t.Run("e with selected hunks opens the editor and keeps them", func(t *testing.T) {
		var opened []string
		m := withEditor(answered(t, press(t, loaded(t, newSource()), "space")), &opened)

		m = press(t, m, "e")
		m, reload := update(t, m, tui.EditorFinishedMsg{})
		m = run(t, m, reload)

		if len(opened) != 1 {
			t.Errorf("opened = %v after one e, want one file", opened)
		}
		assertContains(t, view(m), "1 hunk selected")
	})

	t.Run("e where editing is impossible does not ask", func(t *testing.T) {
		var opened []string
		m := withEditor(press(t, press(t, loaded(t, revisionSource()), reviewParent()...), "space"), &opened)

		got := view(press(t, m, "e"))

		assertContains(t, got, "not the working copy", "1 hunk selected")
		assertMissing(t, got, "press e again")
	})
}

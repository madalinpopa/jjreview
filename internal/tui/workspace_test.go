package tui_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/madalinpopa/jjreview/internal/diff"
	"github.com/madalinpopa/jjreview/internal/jj"
	"github.com/madalinpopa/jjreview/internal/theme"
	"github.com/madalinpopa/jjreview/internal/tui"
)

type workspaceSetup struct {
	main     *fakeSource
	feature  *fakeSource
	opened   []string
	watched  []string
	watchErr tui.WatchedMsg
}

func newWorkspaceSetup() *workspaceSetup {
	main := newSource()
	main.workspaces = []jj.Workspace{
		{Name: "default", Root: "/repo", ChangeID: "kxyzabcdefgh", Description: "wip\n", Current: true},
		{Name: "feature", Root: "/feature", ChangeID: "fyyyfeature1", Description: "feature work\n"},
	}
	feature := newSource()
	feature.root = "/feature"
	feature.workspaces = []jj.Workspace{
		{Name: "default", Root: "/repo", ChangeID: "kxyzabcdefgh", Description: "wip\n"},
		{Name: "feature", Root: "/feature", ChangeID: "fyyyfeature1", Description: "feature work\n", Current: true},
	}
	feature.change = jj.Change{ChangeID: "fyyyfeature1", CommitID: "fcommit1", Parents: []string{"parent1"}, Description: "feature work", WorkingCopy: true}
	feature.files = []diff.File{{OldPath: "feature.txt", NewPath: "feature.txt", Binary: true}}
	feature.head = "fcommit1"
	feature.wcCommit = "fcommit1"
	return &workspaceSetup{main: main, feature: feature}
}

func (w *workspaceSetup) start(t *testing.T) tui.Model {
	t.Helper()
	open := func(root string) tui.Source {
		w.opened = append(w.opened, root)
		if root == "/feature" {
			return w.feature
		}
		return w.main
	}
	watch := func(root string) tui.WatchedMsg {
		w.watched = append(w.watched, root)
		return w.watchErr
	}
	m := tui.New(t.Context(), w.main, nil, "@").
		WithToastTimer(func(time.Duration, tea.Msg) tea.Cmd { return nil }).
		WithWorkspaces(open, watch)
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 120, Height: 30})
	return run(t, m, m.Init())
}

func topLine(m tui.Model) string {
	line, _, _ := strings.Cut(view(m), "\n")
	return line
}

func TestWorkspaces_success(t *testing.T) {
	t.Run("W lists every workspace with its working-copy change", func(t *testing.T) {
		m := newWorkspaceSetup().start(t)

		m = press(t, m, "W")

		screen := view(m)
		assertContains(t, screen, "Workspaces", "feature work", "fyyyfeat")
		assertContains(t, lineWith(t, screen, "●"), "default", "kxyzabcd", "wip")
	})

	t.Run("enter reviews the working copy of the chosen workspace", func(t *testing.T) {
		w := newWorkspaceSetup()
		m := w.start(t)

		m = press(t, m, "W", "j", "enter")

		screen := view(m)
		assertContains(t, screen, "feature.txt", "feature work")
		if strings.Contains(screen, "img.png") {
			t.Errorf("View() still shows the default workspace diff:\n%s", screen)
		}
	})

	t.Run("switching watches the files of the chosen workspace", func(t *testing.T) {
		w := newWorkspaceSetup()
		m := w.start(t)

		press(t, m, "W", "j", "enter")

		if len(w.watched) != 1 || w.watched[0] != "/feature" {
			t.Errorf("watched roots = %q, want [/feature]", w.watched)
		}
	})

	t.Run("the top bar names the workspace when there are several", func(t *testing.T) {
		m := newWorkspaceSetup().start(t)

		before := topLine(m)
		after := topLine(press(t, m, "W", "j", "enter"))

		assertContains(t, before, "default@ kxyzabcd")
		assertContains(t, after, "feature@ fyyyfeat")
	})

	t.Run("the current workspace is recognised without a recorded root", func(t *testing.T) {
		w := newWorkspaceSetup()
		for i := range w.main.workspaces {
			w.main.workspaces[i].Root = ""
		}

		m := w.start(t)

		assertContains(t, topLine(m), "default@ kxyzabcd")
		assertContains(t, lineWith(t, view(press(t, m, "W")), "●"), "default")
	})

	t.Run("the top bar omits the name of a sole workspace", func(t *testing.T) {
		w := newWorkspaceSetup()
		w.main.workspaces = w.main.workspaces[:1]

		m := w.start(t)

		if line := topLine(m); strings.Contains(line, "default@") {
			t.Errorf("top bar = %q, want no workspace name", line)
		}
	})

	t.Run("the log tab lists revisions from the chosen workspace", func(t *testing.T) {
		w := newWorkspaceSetup()
		m := press(t, w.start(t), "2")
		mainCalls := w.main.logCalls

		press(t, m, "W", "j", "enter", "2")

		if w.feature.logCalls == 0 {
			t.Error("feature Log() calls = 0, want the log reloaded from the chosen workspace")
		}
		if w.main.logCalls != mainCalls {
			t.Errorf("default Log() calls = %d, want %d", w.main.logCalls, mainCalls)
		}
	})

	t.Run("esc closes the list without switching", func(t *testing.T) {
		w := newWorkspaceSetup()

		m := press(t, w.start(t), "W", "j", "esc")

		screen := view(m)
		if strings.Contains(screen, "Workspaces") {
			t.Errorf("View() still shows the workspace list:\n%s", screen)
		}
		assertContains(t, screen, "img.png")
		if len(w.watched) != 0 {
			t.Errorf("watched roots = %q, want none", w.watched)
		}
	})

	t.Run("choosing the current workspace keeps the review", func(t *testing.T) {
		w := newWorkspaceSetup()
		m := press(t, w.start(t), "tab", "j")

		m = press(t, m, "W", "enter")

		if got := m.CurrentFile(); got != "src/main.go" {
			t.Errorf("CurrentFile() = %q, want %q", got, "src/main.go")
		}
		if len(w.watched) != 0 {
			t.Errorf("watched roots = %q, want none", w.watched)
		}
	})

	t.Run("W keeps the selected hunks of both workspaces", func(t *testing.T) {
		m := press(t, newWorkspaceSetup().start(t), "tab", "j", "tab", "space")

		m = press(t, m, "W", "j", "enter")

		assertContains(t, topLine(m), "feature@")
		assertContains(t, view(m), "nothing selected")
		m = press(t, m, "W", "k", "enter")
		assertContains(t, topLine(m), "default@", "1 hunk selected")
		if got := m.CurrentFile(); got != "src/main.go" {
			t.Errorf("CurrentFile() = %q, want %q", got, "src/main.go")
		}
	})
}

func TestWorkspaces_failed(t *testing.T) {
	t.Run("W reports a sole workspace", func(t *testing.T) {
		w := newWorkspaceSetup()
		w.main.workspaces = w.main.workspaces[:1]

		m := press(t, w.start(t), "W")

		assertContains(t, statusLine(m), "only one workspace")
	})

	t.Run("W reports a failure to list workspaces", func(t *testing.T) {
		w := newWorkspaceSetup()
		m := w.start(t)
		w.main.workspacesErr = errors.New("jj workspace list: boom")

		m = press(t, m, "W")

		assertContains(t, statusLine(m), "boom")
	})

	t.Run("a failed load keeps the current workspace", func(t *testing.T) {
		w := newWorkspaceSetup()
		w.feature.err = errors.New("revision not found")
		m := w.start(t)

		m = press(t, m, "W", "j", "enter")

		assertContains(t, statusLine(m), "revision not found")
		assertContains(t, view(m), "img.png")
		assertContains(t, topLine(m), "default@")
		if len(w.watched) != 0 {
			t.Errorf("watched roots = %q, want none", w.watched)
		}
	})

	t.Run("choosing a workspace without a recorded root keeps the current workspace", func(t *testing.T) {
		w := newWorkspaceSetup()
		w.main.workspaces[1].Root = ""
		m := w.start(t)

		m = press(t, m, "W", "j", "enter")

		assertContains(t, statusLine(m), "workspace feature has no recorded root")
		assertContains(t, view(m), "img.png")
		assertContains(t, topLine(m), "default@")
		if len(w.opened) != 0 || len(w.watched) != 0 {
			t.Errorf("opened roots = %q, watched roots = %q, want none", w.opened, w.watched)
		}
	})

	t.Run("a failure to watch operations falls back to checking on focus", func(t *testing.T) {
		w := newWorkspaceSetup()
		w.watchErr.Operations = errors.New("no op_heads")
		m := w.start(t).WithTheme(profiles(theme.ModeDark))
		if m.View().ReportFocus {
			t.Fatal("View().ReportFocus = true before the failure, want false")
		}
		m = press(t, m, "W", "j", "enter")
		assertContains(t, view(m), "feature.txt", "not watching jj operations")
		if !m.View().ReportFocus {
			t.Error("View().ReportFocus = false, want focus reports")
		}
		w.feature.op = "op2"
		w.feature.files = append(w.feature.files, diff.File{OldPath: "later.txt", NewPath: "later.txt", Binary: true})
		w.feature.change.CommitID = "fcommit2"

		m, cmd := update(t, m, tea.FocusMsg{})
		m = run(t, m, cmd)

		assertContains(t, view(m), "later.txt")
		w.watchErr.Operations = nil
		m = press(t, m, "W", "k", "enter")
		if m.View().ReportFocus {
			t.Error("View().ReportFocus = true after watching works again, want false")
		}
	})

	t.Run("a failure to watch files still switches", func(t *testing.T) {
		w := newWorkspaceSetup()
		w.watchErr.Files = errors.New("too many open files")
		m := w.start(t)

		m = press(t, m, "W", "j", "enter")

		assertContains(t, view(m), "feature.txt")
		assertContains(t, statusLine(m), "not watching files: too many open files")
	})
}

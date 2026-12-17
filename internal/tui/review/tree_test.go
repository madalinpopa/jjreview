package review_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/madalinpopa/jjreview/internal/diff"
	"github.com/madalinpopa/jjreview/internal/tui/review"
)

func filesPane(t *testing.T, m review.Model, e review.Env) string {
	t.Helper()
	lines := strings.Split(ansi.Strip(m.View(e)), "\n")
	head, _, _ := strings.Cut(lines[0], " ╭")
	width := ansi.StringWidth(head)
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "")
	}
	return strings.Join(lines, "\n")
}

func TestFilesPane_minimumWidth(t *testing.T) {
	t.Parallel()
	e := env(change())
	m := review.New(t.Context(), &fakeSource{}, nil)
	m.Load(nil, "", e)

	first, _, _ := strings.Cut(ansi.Strip(m.View(e)), "\n")
	files, _, _ := strings.Cut(first, " ╭")

	if got := ansi.StringWidth(files); got < 30 {
		t.Errorf("files pane width = %d, want at least 30:\n%s", got, first)
	}
}

func TestFolderCollapse_success(t *testing.T) {
	t.Parallel()

	t.Run("enter on a folder hides its files", func(t *testing.T) {
		t.Parallel()
		e := env(change())
		m := loaded(t, &fakeSource{}, e, "")
		m.Key(press("tab"), e)
		m.Key(press("k"), e)

		m.Key(press("enter"), e)

		got := filesPane(t, m, e)
		if !strings.Contains(got, "▸ b/") || strings.Contains(got, "x.go") {
			t.Errorf("files pane after collapsing b/ = \n%s\nwant ▸ b/ without x.go", got)
		}
	})

	t.Run("enter again shows the files", func(t *testing.T) {
		t.Parallel()
		e := env(change())
		m := loaded(t, &fakeSource{}, e, "")
		m.Key(press("tab"), e)
		m.Key(press("k"), e)
		m.Key(press("enter"), e)

		m.Key(press("enter"), e)

		got := filesPane(t, m, e)
		if !strings.Contains(got, "▾ b/") || !strings.Contains(got, "x.go") {
			t.Errorf("files pane after expanding b/ = \n%s\nwant ▾ b/ with x.go", got)
		}
	})

	t.Run("moving down skips the hidden files", func(t *testing.T) {
		t.Parallel()
		e := env(change())
		m := loaded(t, &fakeSource{}, e, "")
		m.Key(press("tab"), e)
		m.Key(press("k"), e)
		m.Key(press("enter"), e)

		m.Key(press("j"), e)

		if got, _ := m.CurrentFile(); got.Path() != "a.go" {
			t.Errorf("CurrentFile() = %q, want a.go", got.Path())
		}
	})

	t.Run("moving to a hidden file opens its folder", func(t *testing.T) {
		t.Parallel()
		e := env(change())
		m := loaded(t, &fakeSource{}, e, "")
		m.Key(press("tab"), e)
		m.Key(press("k"), e)
		m.Key(press("enter"), e)
		m.Key(press("j"), e)

		m.Key(press("K"), e)

		got := filesPane(t, m, e)
		if file, _ := m.CurrentFile(); file.Path() != "b/x.go" || !strings.Contains(got, "x.go") {
			t.Errorf("CurrentFile() = %q, files pane = \n%s\nwant b/x.go shown", file.Path(), got)
		}
	})

	t.Run("a reload keeps the folder collapsed", func(t *testing.T) {
		t.Parallel()
		e := env(change())
		m := loaded(t, &fakeSource{}, e, "")
		m.Key(press("tab"), e)
		m.Key(press("k"), e)
		m.Key(press("enter"), e)

		m.Load(files(), "b/x.go", e)

		if got := filesPane(t, m, e); !strings.Contains(got, "▸ b/") {
			t.Errorf("files pane after reload = \n%s\nwant ▸ b/", got)
		}
	})
}

func TestFolderSelect_ignored(t *testing.T) {
	t.Parallel()
	e := env(change())
	m := loaded(t, &fakeSource{}, e, "")
	m.Key(press("tab"), e)
	m.Key(press("k"), e)

	m.Key(press("space"), e)

	if got := m.Picked(); got != 0 {
		t.Errorf("Picked() after space on a folder = %d, want 0", got)
	}
}

func TestFolderBottom_success(t *testing.T) {
	t.Parallel()
	e := env(change())
	m := review.New(t.Context(), &fakeSource{}, nil)
	m.Load([]diff.File{file("a/b/c/x.go", hunk(1, "x")), file("d/e/f/y.go", hunk(1, "y"))}, "", e)
	m.Key(press("tab"), e)
	m.Key(press("g"), e)

	m.Key(press("G"), e)

	if got, _ := m.CurrentFile(); got.Path() != "d/e/f/y.go" {
		t.Errorf("CurrentFile() after G = %q, want d/e/f/y.go", got.Path())
	}
}

func TestFolderFileJump_success(t *testing.T) {
	t.Parallel()

	t.Run("J goes to the first file after the folder", func(t *testing.T) {
		t.Parallel()
		e := env(change())
		m := loaded(t, &fakeSource{}, e, "")
		m.Key(press("tab"), e)
		m.Key(press("k"), e)

		m.Key(press("J"), e)

		if got, _ := m.CurrentFile(); got.Path() != "b/x.go" {
			t.Errorf("CurrentFile() after J on b/ = %q, want b/x.go", got.Path())
		}
	})

	t.Run("K goes to the last file before the folder", func(t *testing.T) {
		t.Parallel()
		e := env(change())
		m := review.New(t.Context(), &fakeSource{}, nil)
		m.Load([]diff.File{file("a/x.go", hunk(1, "x")), file("b/y.go", hunk(1, "y"))}, "a/x.go", e)
		m.Key(press("tab"), e)
		m.Key(press("j"), e)

		m.Key(press("K"), e)
		m.Key(press("space"), e)

		if got, _ := m.CurrentFile(); got.Path() != "a/x.go" || m.Picked() == 0 {
			t.Errorf("CurrentFile() after K on b/ = %q, Picked() = %d, want a/x.go selectable", got.Path(), m.Picked())
		}
	})
}

func TestFolderHunkKeys_ignored(t *testing.T) {
	t.Parallel()
	e := env(change())
	m := loaded(t, &fakeSource{}, e, "")
	m.Key(press("tab"), e)
	m.Key(press("k"), e)

	_, eff := m.Key(press("d"), e)

	if eff.Status != "" {
		t.Errorf("Key(d) on a folder Status = %q, want empty", eff.Status)
	}
}

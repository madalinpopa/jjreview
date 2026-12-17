package tui_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/madalinpopa/jjreview/internal/diff"
)

func assertMissing(t *testing.T, got string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if strings.Contains(got, u) {
			t.Errorf("View() shows %q:\n%s", u, got)
		}
	}
}

func trimSource() *fakeSource {
	src := newSource()
	src.files = []diff.File{{OldPath: "src/trim.go", NewPath: "src/trim.go", OldMode: "100644", NewMode: "100644", Hunks: []diff.Hunk{
		{OldStart: 2, OldLines: 2, NewStart: 1, NewLines: 0, Lines: []diff.Line{
			{Kind: diff.LineRemoved, Text: "drop a", OldNo: 2},
			{Kind: diff.LineRemoved, Text: "drop b", OldNo: 3},
		}},
	}}}
	src.contents["commit1:src/trim.go"] = "a\nz\n"
	return src
}

func twoEditsSource() *fakeSource {
	src := newSource()
	src.files = []diff.File{{OldPath: "src/two.go", NewPath: "src/two.go", OldMode: "100644", NewMode: "100644", Hunks: []diff.Hunk{
		{OldStart: 2, OldLines: 1, NewStart: 2, NewLines: 1, Lines: []diff.Line{
			{Kind: diff.LineRemoved, Text: "first old", OldNo: 2},
			{Kind: diff.LineAdded, Text: "first new", NewNo: 2},
		}},
		{OldStart: 9, OldLines: 1, NewStart: 9, NewLines: 1, Lines: []diff.Line{
			{Kind: diff.LineRemoved, Text: "second old", OldNo: 9},
			{Kind: diff.LineAdded, Text: "second new", NewNo: 9},
		}},
	}}}
	src.contents["commit1:src/two.go"] = "a\nfirst new\nc\nd\ne\nf\ng\nh\nsecond new\nj\n"
	return src
}

func TestDiffViewRemovedAll_success(t *testing.T) {
	t.Parallel()

	t.Run("D shows the removed lines of every hunk in the file", func(t *testing.T) {
		t.Parallel()

		m := press(t, loaded(t, twoEditsSource()), "D")

		assertContains(t, view(m), "- first old", "- second old")
	})

	t.Run("D twice hides them again", func(t *testing.T) {
		t.Parallel()

		m := press(t, loaded(t, twoEditsSource()), "D", "D")

		assertMissing(t, view(m), "first old", "second old")
	})

	t.Run("D shows every hunk when only some show removed lines", func(t *testing.T) {
		t.Parallel()

		m := press(t, loaded(t, twoEditsSource()), "d", "D")

		assertContains(t, view(m), "- first old", "- second old")
	})

	t.Run("D works from the file pane", func(t *testing.T) {
		t.Parallel()

		m := press(t, loaded(t, twoEditsSource()), "tab", "D")

		assertContains(t, view(m), "- first old", "- second old")
	})

	t.Run("D shows removed lines in full file mode", func(t *testing.T) {
		t.Parallel()

		m := press(t, loaded(t, twoEditsSource()), "f", "D")

		assertContains(t, view(m), "- first old", "- second old", "+ first new", "+ second new")
	})

	t.Run("D applies to folded hunks once unfolded", func(t *testing.T) {
		t.Parallel()

		m := press(t, loaded(t, twoEditsSource()), "Z", "D", "Z")

		assertContains(t, view(m), "- first old", "- second old")
	})

	t.Run("D keeps the lines of a hunk that only deletes", func(t *testing.T) {
		t.Parallel()

		m := press(t, loaded(t, trimSource()), "D", "D")

		assertContains(t, view(m), "- drop a", "- drop b")
	})

	t.Run("D keeps the cursor on the same line", func(t *testing.T) {
		t.Parallel()
		m := press(t, loaded(t, twoEditsSource()), "]")
		before := m.Cursor()

		m = press(t, m, "j", "D")

		if got := m.Cursor(); got != before+3 {
			t.Errorf("Cursor() = %d, want %d, still on the second new line below both shown removed lines", got, before+3)
		}
	})

	t.Run("hiding removed lines keeps the cursor in its hunk", func(t *testing.T) {
		t.Parallel()
		src := twoEditsSource()
		src.files[0].Hunks[0].Lines = []diff.Line{
			{Kind: diff.LineAdded, Text: "first new", NewNo: 2},
			{Kind: diff.LineRemoved, Text: "first old", OldNo: 2},
		}
		m := press(t, loaded(t, src), "D", "j")

		m = press(t, m, "D")

		if got := m.Cursor(); got != 2 {
			t.Errorf("Cursor() = %d, want 2, on the new line before the hidden removed line", got)
		}
	})

	t.Run("D hides shown lines when the other hunks have no removed lines", func(t *testing.T) {
		t.Parallel()
		src := twoEditsSource()
		src.files[0].Hunks[0] = diff.Hunk{OldStart: 2, OldLines: 0, NewStart: 2, NewLines: 1, Lines: []diff.Line{
			{Kind: diff.LineAdded, Text: "first new", NewNo: 2},
		}}
		m := press(t, loaded(t, src), "]", "d")
		assertContains(t, view(m), "- second old")

		m = press(t, m, "D")

		assertMissing(t, view(m), "second old")
	})

	t.Run("D ignores folded hunks when the diff shows changes only", func(t *testing.T) {
		t.Parallel()
		m := press(t, loaded(t, twoEditsSource()), "d", "]", "z")
		assertContains(t, view(m), "- first old")

		m = press(t, m, "D")

		assertMissing(t, view(m), "first old")
	})

	t.Run("footer lists D in the file pane", func(t *testing.T) {
		t.Parallel()

		m := press(t, loaded(t, twoEditsSource()), "tab")

		assertContains(t, view(m), "D diff")
	})

	t.Run("help lists D", func(t *testing.T) {
		t.Parallel()

		got := view(press(t, loaded(t, newSource()), "?"))

		assertContains(t, got, "show removed lines of all hunks")
	})
}

func TestDiffView_success(t *testing.T) {
	t.Run("hides removed lines by default", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab")

		got := view(m)

		assertContains(t, got, "@@ -3,2 +3,2 @@", "keep", "+ new line")
		assertMissing(t, got, "old line")
	})

	t.Run("d shows the removed lines of the hunk under the cursor", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab", "d")

		assertContains(t, view(m), "- old line", "+ new line")
	})

	t.Run("d twice hides them again", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab", "d", "d")

		assertMissing(t, view(m), "old line")
	})

	t.Run("d keeps the cursor on the same line", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab")
		before := m.Cursor()

		m = press(t, m, "d")

		if got := m.Cursor(); got != before+1 {
			t.Errorf("Cursor() = %d, want %d, still on the new line below the shown removed line", got, before+1)
		}
	})

	t.Run("d leaves other hunks alone", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab", "j", "j", "j", "d")

		assertMissing(t, view(m), "old line")
	})

	t.Run("d does nothing in the file pane", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "d")

		assertMissing(t, view(m), "old line")
	})

	t.Run("d shows removed lines in full file mode", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab", "f")
		assertMissing(t, view(m), "old line")

		m = press(t, m, "d")

		assertContains(t, view(m), "- old line", "+ new line")
	})

	t.Run("shows the lines of a deleted file", func(t *testing.T) {
		src := newSource()
		src.files = []diff.File{{OldPath: "gone.txt", OldMode: "100644", Status: diff.StatusDeleted, Hunks: []diff.Hunk{
			{OldStart: 1, OldLines: 1, NewStart: 0, NewLines: 0, Lines: []diff.Line{{Kind: diff.LineRemoved, Text: "bye", OldNo: 1}}},
		}}}

		assertContains(t, view(loaded(t, src)), "- bye")
	})

	t.Run("shows the lines of a hunk that only deletes", func(t *testing.T) {
		m := loaded(t, trimSource())

		assertContains(t, view(m), "- drop a", "- drop b")
	})

	t.Run("shows the lines of a hunk that only deletes in full file mode", func(t *testing.T) {
		m := press(t, loaded(t, trimSource()), "f")

		assertContains(t, view(m), "a", "- drop a", "- drop b", "z")
	})

	t.Run("d does nothing on a hunk that only deletes", func(t *testing.T) {
		m := press(t, loaded(t, trimSource()), "d")

		assertContains(t, view(m), "- drop a", "- drop b")
	})

	t.Run("d does nothing on a folded hunk", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab", "z", "d", "enter")

		assertMissing(t, view(m), "old line")
	})

	t.Run("d shows removed lines of a folded hunk in full file mode", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab", "z", "f", "d")

		assertContains(t, view(m), "- old line", "+ new line")

		m = press(t, m, "d")

		assertMissing(t, view(m), "old line")
	})

	t.Run("hiding removed lines moves the cursor to the next line still shown", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "tab", "d", "k", "d")

		if got := m.Cursor(); got != 3 {
			t.Errorf("Cursor() = %d, want 3, on the new line after the hidden removed line", got)
		}
	})

	t.Run("hiding trailing removed lines moves the cursor to the line shown before them", func(t *testing.T) {
		src := newSource()
		src.files = []diff.File{{OldPath: "tail.go", NewPath: "tail.go", OldMode: "100644", NewMode: "100644", Hunks: []diff.Hunk{
			{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 2, Lines: []diff.Line{
				{Kind: diff.LineAdded, Text: "new", NewNo: 1},
				{Kind: diff.LineContext, Text: "keep", OldNo: 1, NewNo: 2},
				{Kind: diff.LineRemoved, Text: "old", OldNo: 2},
			}},
		}}}
		m := press(t, loaded(t, src), "d", "j", "j", "j", "j", "d")

		if got := m.Cursor(); got != 2 {
			t.Errorf("Cursor() = %d, want 2, on the line before the hidden removed line", got)
		}
	})

	t.Run("d in the file pane points to the diff pane", func(t *testing.T) {
		m := press(t, loaded(t, newSource()), "tab", "j", "d")

		assertContains(t, view(m), "d works in the diff pane; press tab")
		assertMissing(t, view(m), "old line")
	})

	t.Run("help lists d", func(t *testing.T) {
		got := view(press(t, loaded(t, newSource()), "?"))

		assertContains(t, got, "show removed lines of the hunk")
	})
}

func BenchmarkToggleRemoved(b *testing.B) {
	const n = 32000
	lines := make([]diff.Line, 0, 2*n)
	for i := range n {
		lines = append(lines, diff.Line{Kind: diff.LineContext, Text: "same", OldNo: i + 1, NewNo: i + 1})
	}
	for i := range n {
		lines = append(lines, diff.Line{Kind: diff.LineRemoved, Text: "gone", OldNo: n + i + 1})
	}
	src := newSource()
	src.files = []diff.File{{OldPath: "big.go", NewPath: "big.go", OldMode: "100644", NewMode: "100644", Hunks: []diff.Hunk{
		{OldStart: 1, OldLines: 2 * n, NewStart: 1, NewLines: n, Lines: lines},
	}}}
	m := start(b, src, &fakeGenerator{}, 120, 4*n)
	m, _ = update(b, m, keyMsg("ctrl+d"))

	for b.Loop() {
		for _, k := range []string{"d", "j", "d"} {
			m, _ = update(b, m, keyMsg(k))
		}
	}
	if got := m.Cursor(); got != n {
		b.Fatalf("Cursor() = %d, want %d", got, n)
	}
}

func assertRows(t *testing.T, screen string, rows ...string) {
	t.Helper()
	lines := strings.Split(screen, "\n")
	start := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, rows[0]) })
	if start < 0 || start+len(rows) > len(lines) {
		t.Fatalf("View() has no rows %q:\n%s", rows, screen)
	}
	for i, want := range rows {
		if !strings.Contains(lines[start+i], want) {
			t.Errorf("View() row %d = %q, want it to contain %q:\n%s", start+i, lines[start+i], want, screen)
		}
	}
}

func TestReviewPaths_escaped(t *testing.T) {
	src := newSource()
	f := mainFile()
	f.OldPath, f.NewPath = "dir\nx/a\nb.go", "dir\nx/a\nb.go"
	src.files = []diff.File{f}

	got := view(start(t, src, nil, 120, 30))

	assertRows(t, got, `UNIFIED DIFF`, "├")
	assertContains(t, lineWith(t, got, "UNIFIED DIFF"), `dir\nx/a\nb.go`)
	assertRows(t, got, `▾ dir\nx/`, `○ a\nb.go`, "│                            │")
}

func TestReviewPaths_controlBytesEscaped(t *testing.T) {
	src := newSource()
	src.files = nil
	for _, path := range []string{"a\tb.go", "a    b.go", "c\x1bd.go", "e\x7ff.go", "g\u0085h.go"} {
		f := mainFile()
		f.OldPath, f.NewPath = path, path
		src.files = append(src.files, f)
	}

	got := view(start(t, src, nil, 120, 30))

	assertContains(t, got, `a\tb.go`, "a    b.go", `c\x1bd.go`, `e\x7ff.go`, `g\u0085h.go`)
}

package review

import (
	"strings"
	"testing"

	"github.com/madalinpopa/jjreview/internal/diff"
	"github.com/madalinpopa/jjreview/internal/jj"
	"github.com/madalinpopa/jjreview/internal/theme"
)

func parsed(t *testing.T, text string) []diff.File {
	t.Helper()
	files, err := diff.Parse(strings.NewReader(text))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return files
}

func carryEnv(changeID string, parents ...string) Env {
	env := Env{Loaded: true, Change: jj.Change{ChangeID: changeID, CommitID: "commit", Parents: parents}}
	env.Theme, env.Width, env.ListHeight = theme.Default(), 80, 20
	return env
}

func pickWhere(m *Model, texts ...string) {
	for i, f := range m.files {
		if wholeOnly(f) {
			m.reviews[i].toggleFile()
			continue
		}
		for k, h := range f.Hunks {
			for n, l := range h.Lines {
				for _, text := range texts {
					if l.Kind != diff.LineContext && l.Text == text {
						m.reviews[i].lines[k][n] = linePicked
					}
				}
			}
		}
	}
}

func pickedText(m Model) string {
	var out []string
	for i, f := range m.files {
		if wholeOnly(f) {
			if m.reviews[i].state() == stateAll {
				out = append(out, f.Path())
			}
			continue
		}
		for k, h := range f.Hunks {
			for n, l := range h.Lines {
				if m.reviews[i].lines[k][n] == linePicked {
					out = append(out, map[diff.LineKind]string{diff.LineAdded: "+", diff.LineRemoved: "-"}[l.Kind]+l.Text)
				}
			}
		}
	}
	return strings.Join(out, " ")
}

const (
	textHeader = "diff --git a/f b/f\nindex 1111111111..2222222222 100644\n--- a/f\n+++ b/f\n"
	newHeader  = "diff --git a/f b/f\nnew file mode 100644\nindex 0000000000..2222222222\n--- /dev/null\n+++ b/f\n"
)

func TestLoadPicks_sameParent(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		before string
		pick   []string
		after  string
		want   string
		status string
	}{
		"an unchanged diff keeps its picks": {
			before: textHeader + "@@ -1,2 +1,2 @@\n a\n-b\n+B\n",
			pick:   []string{"b", "B"},
			after:  textHeader + "@@ -1,2 +1,2 @@\n a\n-b\n+B\n",
			want:   "-b +B",
		},
		"a line added to a picked hunk stays open": {
			before: textHeader + "@@ -1,2 +1,2 @@\n a\n-b\n+B\n",
			pick:   []string{"b", "B"},
			after:  textHeader + "@@ -1,2 +1,3 @@\n a\n-b\n+B\n+new\n",
			want:   "-b +B",
		},
		"a modified line is unselected": {
			before: textHeader + "@@ -1,2 +1,2 @@\n a\n-b\n+B\n",
			pick:   []string{"b", "B"},
			after:  textHeader + "@@ -1,2 +1,2 @@\n a\n-b\n+B2\n",
			want:   "-b",
			status: "1 selected line changed and was unselected",
		},
		"hunks merged by an edit between them keep their picks": {
			before: textHeader + "@@ -1,1 +1,2 @@\n a\n+x\n@@ -9,1 +10,2 @@\n i\n+y\n",
			pick:   []string{"x", "y"},
			after:  textHeader + "@@ -1,9 +1,12 @@\n a\n+x\n b\n c\n d\n+mid\n e\n f\n g\n h\n i\n+y\n",
			want:   "+x +y",
		},
		"lines moved to another gap are unselected": {
			before: textHeader + "@@ -1,2 +1,4 @@\n a\n+x\n+y\n b\n",
			pick:   []string{"x", "y"},
			after:  textHeader + "@@ -1,2 +1,4 @@\n a\n b\n+x\n+y\n",
			status: "2 selected lines changed and were unselected",
		},
		"a repeated line added next to a picked one is ambiguous": {
			before: textHeader + "@@ -1,1 +1,2 @@\n a\n+x\n",
			pick:   []string{"x"},
			after:  textHeader + "@@ -1,1 +1,3 @@\n a\n+x\n+x\n",
			status: "1 selected line changed and was unselected",
		},
		"repeated lines of a new file keep their picks around an edit": {
			before: newHeader + "@@ -0,0 +1,6 @@\n+one\n+}\n+two\n+}\n+three\n+}\n",
			pick:   []string{"one", "two", "three", "}"},
			after:  newHeader + "@@ -0,0 +1,7 @@\n+one\n+}\n+two\n+more\n+}\n+three\n+}\n",
			want:   "+one +} +two +} +three +}",
		},
		"the remaining copy of a partly picked pair is ambiguous": {
			before: newHeader + "@@ -0,0 +1,3 @@\n+x\n+y\n+y\n",
			pick:   []string{"y"},
			after:  newHeader + "@@ -0,0 +1,2 @@\n+x\n+y\n",
			status: "2 selected lines changed and were unselected",
		},
		"a line that lost its newline is unselected": {
			before: newHeader + "@@ -0,0 +1,1 @@\n+x\n",
			pick:   []string{"x"},
			after:  newHeader + "@@ -0,0 +1,1 @@\n+x\n\\ No newline at end of file\n",
			status: "1 selected line changed and was unselected",
		},
		"a file gone from the change loses its picks": {
			before: textHeader + "@@ -1,1 +1,2 @@\n a\n+x\n",
			pick:   []string{"x"},
			status: "1 selected line changed and was unselected",
		},
		"a new mode change unselects the lines it would ride along with": {
			before: textHeader + "@@ -1,1 +1,2 @@\n a\n+x\n",
			pick:   []string{"x"},
			after:  "diff --git a/f b/f\nold mode 100644\nnew mode 100755\nindex 1111111111..2222222222\n--- a/f\n+++ b/f\n@@ -1,1 +1,2 @@\n a\n+x\n",
			status: "1 selected line changed and was unselected",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := New(t.Context(), nil, nil)
			m.Load(parsed(t, tt.before), "", carryEnv("a", "p"))
			pickWhere(&m, tt.pick...)

			_, status := m.Load(parsed(t, tt.after), "", carryEnv("a", "p"))

			if got := pickedText(m); got != tt.want || status != tt.status {
				t.Errorf("after Load() picks = %q, status %q, want %q, %q", got, status, tt.want, tt.status)
			}
		})
	}
}

func TestLoadPicks_parentChanged(t *testing.T) {
	t.Parallel()
	moved := strings.Replace(textHeader, "1111111111", "3333333333", 1)
	tests := map[string]struct {
		before string
		after  string
		want   string
		status string
	}{
		"an identical hunk moved by the parent keeps its picks": {
			before: textHeader + "@@ -5,2 +5,2 @@\n a\n-b\n+B\n",
			after:  moved + "@@ -8,2 +8,2 @@\n a\n-b\n+B\n",
			want:   "-b +B",
		},
		"a hunk with other lines loses them": {
			before: textHeader + "@@ -5,2 +5,2 @@\n a\n-b\n+B\n",
			after:  moved + "@@ -5,2 +5,3 @@\n a\n-b\n+B\n+C\n",
			status: "2 selected lines changed and were unselected",
		},
		"a repeated hunk is ambiguous": {
			before: textHeader + "@@ -5,2 +5,2 @@\n a\n-b\n+B\n",
			after:  moved + "@@ -5,2 +5,2 @@\n a\n-b\n+B\n@@ -9,2 +9,2 @@\n a\n-b\n+B\n",
			status: "2 selected lines changed and were unselected",
		},
		"a parent that left the file alone is matched by line": {
			before: textHeader + "@@ -5,2 +5,2 @@\n a\n-b\n+B\n",
			after:  textHeader + "@@ -5,2 +5,3 @@\n a\n-b\n+B\n+C\n",
			want:   "-b +B",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := New(t.Context(), nil, nil)
			m.Load(parsed(t, tt.before), "", carryEnv("a", "p"))
			pickWhere(&m, "b", "B")

			_, status := m.Load(parsed(t, tt.after), "", carryEnv("a", "q"))

			if got := pickedText(m); got != tt.want || status != tt.status {
				t.Errorf("after Load() picks = %q, status %q, want %q, %q", got, status, tt.want, tt.status)
			}
		})
	}
}

func TestLoadPicks_wholeFile(t *testing.T) {
	t.Parallel()
	const (
		lost    = "1 selected file changed and was unselected"
		mode    = "diff --git a/s b/s\nold mode 100644\nnew mode 100755\n"
		rename  = "diff --git a/o b/n\nrename from o\nrename to n\n"
		binary  = "diff --git a/b b/b\nindex 1111111111..2222222222 100644\nBinary files a/b and b/b differ\n"
		symlink = "diff --git a/l b/l\nindex 1111111111..2222222222 120000\n--- a/l\n+++ b/l\n@@ -1,1 +1,1 @@\n-x\n\\ No newline at end of file\n+y\n\\ No newline at end of file\n"
		empty   = "diff --git a/e b/e\nnew file mode 100644\nindex 0000000000..e69de29bb2\n"
		gone    = "diff --git a/e b/e\ndeleted file mode 100644\nindex e69de29bb2..0000000000\n"
	)
	conflicted := strings.Replace(binary, "2222222222", "0000000000", 1)
	tests := map[string]struct {
		before string
		after  string
		want   string
		status string
	}{
		"the same binary":                         {before: binary, after: binary, want: "b"},
		"another binary":                          {before: binary, after: strings.Replace(binary, "2222222222", "3333333333", 1), status: lost},
		"a binary on another base":                {before: binary, after: strings.Replace(binary, "1111111111", "3333333333", 1), status: lost},
		"a conflicted binary has no known hash":   {before: conflicted, after: conflicted, status: lost},
		"a binary without an index line":          {before: "diff --git a/b b/b\nBinary files a/b and b/b differ\n", after: "diff --git a/b b/b\nBinary files a/b and b/b differ\n", status: lost},
		"the same symlink":                        {before: symlink, after: symlink, want: "l"},
		"another symlink target":                  {before: symlink, after: strings.Replace(symlink, "2222222222", "3333333333", 1), status: lost},
		"the same mode change":                    {before: mode, after: mode, want: "s"},
		"a mode change that gained content":       {before: mode, after: mode + "index 1111111111..2222222222\n--- a/s\n+++ b/s\n@@ -1,0 +2,1 @@\n+x\n", status: lost},
		"the same pure rename":                    {before: rename, after: rename, want: "n"},
		"a rename from another file":              {before: rename, after: strings.ReplaceAll(strings.Replace(rename, "a/o", "a/p", 1), "from o", "from p"), status: lost},
		"the same empty new file":                 {before: empty, after: empty, want: "e"},
		"the same deleted empty file":             {before: gone, after: gone, want: "e"},
		"a file that is no longer part of change": {before: binary, status: lost},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for _, parent := range []string{"p", "q"} {
				m := New(t.Context(), nil, nil)
				m.Load(parsed(t, tt.before), "", carryEnv("a", "p"))
				pickWhere(&m)

				_, status := m.Load(parsed(t, tt.after), "", carryEnv("a", parent))

				if got := pickedText(m); got != tt.want || status != tt.status {
					t.Errorf("after Load() on parent %s picks = %q, status %q, want %q, %q", parent, got, status, tt.want, tt.status)
				}
			}
		})
	}
}

func TestLoadCursor_followsLine(t *testing.T) {
	t.Parallel()
	before := textHeader + "@@ -1,1 +1,2 @@\n a\n+x\n@@ -9,2 +10,3 @@\n i\n+y\n j\n"
	tests := map[string]string{
		"lines added above":            textHeader + "@@ -1,1 +1,4 @@\n a\n+x\n+x2\n+x3\n@@ -9,2 +12,3 @@\n i\n+y\n j\n",
		"a hunk gone above":            textHeader + "@@ -9,2 +9,3 @@\n i\n+y\n j\n",
		"a closer equal line":          textHeader + "@@ -1,1 +1,3 @@\n a\n+x\n+y\n@@ -9,2 +11,3 @@\n i\n+y\n j\n",
		"the line turned into context": textHeader + "@@ -9,3 +10,4 @@\n i\n y\n+z\n j\n",
	}
	for name, after := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			env := carryEnv("a", "p")
			m := New(t.Context(), nil, nil)
			m.Load(parsed(t, before), "", env)
			m.moveCursor(env, 4)
			if got := m.rows(env)[m.cursor].line; got.Text != "y" {
				t.Fatalf("cursor on %+v before Load(), want y", got)
			}

			m.Load(parsed(t, after), "f", env)

			got := m.rows(env)[m.cursor].line
			if got.Text != "y" || got.NewNo < 10 {
				t.Errorf("cursor on %+v after Load(), want the line y of the last hunk", got)
			}
		})
	}
}

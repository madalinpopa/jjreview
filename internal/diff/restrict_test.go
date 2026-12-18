package diff_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/madalinpopa/jjreview/internal/diff"
)

const twoHunks = "@@ -1,3 +1,4 @@\n a\n-b\n+x\n+y\n c\n@@ -10,3 +11,3 @@ j\n j\n-k\n+K\n l\n"

func hunksText(f diff.File) string {
	_, hunks, _ := strings.Cut(diff.Format([]diff.File{f}), "+++ b/f.txt\n")
	return hunks
}

func TestRestrict_success(t *testing.T) {
	t.Parallel()
	const (
		pair      = "@@ -1,3 +1,3 @@\n a\n-b\n+B\n c\n"
		newFile   = "@@ -0,0 +1,3 @@\n+a\n+b\n+c\n"
		deleted   = "@@ -1,3 +0,0 @@\n-a\n-b\n-c\n"
		growNoEOL = "@@ -1,2 +1,3 @@\n a\n-b\n\\ No newline at end of file\n+b\n+c\n\\ No newline at end of file\n"
	)
	tests := map[string]struct {
		body  string
		taken []int
		want  string
	}{
		"added line next to the line it replaces": {body: pair, taken: []int{2}, want: "@@ -1,3 +1,4 @@\n a\n b\n+B\n c\n"},
		"removed line without its replacement":    {body: pair, taken: []int{1}, want: "@@ -1,3 +1,2 @@\n a\n-b\n c\n"},
		"part of a new file":                      {body: newFile, taken: []int{1}, want: "@@ -0,0 +1,1 @@\n+b\n"},
		"part of a deleted file":                  {body: deleted, taken: []int{0, 2}, want: "@@ -1,3 +1,1 @@\n-a\n b\n-c\n"},
		"line that stops being the last one":      {body: growNoEOL, taken: []int{3}, want: "@@ -1,2 +1,3 @@\n a\n-b\n\\ No newline at end of file\n+b\n+c\n\\ No newline at end of file\n"},
		"newline added to the last line":          {body: growNoEOL, taken: []int{2}, want: "@@ -1,2 +1,3 @@\n a\n-b\n\\ No newline at end of file\n+b\n+b\n"},
		"second hunk after a partly taken first":  {body: twoHunks, taken: []int{1, 6, 7}, want: "@@ -1,3 +1,2 @@\n a\n-b\n c\n@@ -10,3 +9,3 @@ j\n j\n-k\n+K\n l\n"},
		"second hunk without the first":           {body: twoHunks, taken: []int{6, 7}, want: "@@ -10,3 +10,3 @@ j\n j\n-k\n+K\n l\n"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := parseOne(t, tt.body)

			got := restrict(t, f, flatMask(f, tt.taken))

			if text := hunksText(got); text != tt.want {
				t.Errorf("Restrict() hunks = %q, want %q", text, tt.want)
			}
		})
	}
}

func restrict(t *testing.T, f diff.File, taken [][]bool) diff.File {
	t.Helper()
	step, err := diff.Restrict(f, taken)
	if err != nil {
		t.Fatalf("Restrict() error = %v", err)
	}
	return step
}

func flatMask(f diff.File, lines []int) [][]bool {
	sel := make([][]bool, len(f.Hunks))
	offset := 0
	for i, h := range f.Hunks {
		sel[i] = make([]bool, len(h.Lines))
		for _, n := range lines {
			if n >= offset && n < offset+len(h.Lines) {
				sel[i][n-offset] = true
			}
		}
		offset += len(h.Lines)
	}
	return sel
}

func TestRestrict_untouchedHunks(t *testing.T) {
	t.Parallel()
	f := parseOne(t, twoHunks)

	t.Run("returns every fully taken hunk unchanged", func(t *testing.T) {
		t.Parallel()

		got := restrict(t, f, lineMasks(f, true))

		if !reflect.DeepEqual(got, f) {
			t.Errorf("Restrict() = %+v, want %+v", got, f)
		}
	})

	t.Run("drops hunks without taken lines", func(t *testing.T) {
		t.Parallel()

		got := restrict(t, f, make([][]bool, len(f.Hunks)))

		if len(got.Hunks) != 0 {
			t.Errorf("Restrict() hunks = %+v, want none", got.Hunks)
		}
	})

	t.Run("keeps the file header", func(t *testing.T) {
		t.Parallel()
		renamed := f
		renamed.OldPath, renamed.Status, renamed.NewMode = "old.txt", diff.StatusRenamed, "100755"

		got := restrict(t, renamed, flatMask(f, []int{7}))

		if got.OldPath != "old.txt" || got.NewPath != "f.txt" || got.Status != diff.StatusRenamed || got.NewMode != "100755" {
			t.Errorf("Restrict() = %+v, want the header of %+v", got, renamed)
		}
	})

	t.Run("leaves the source hunks alone", func(t *testing.T) {
		t.Parallel()
		source := parseOne(t, twoHunks)

		restrict(t, source, flatMask(source, []int{2, 7}))

		if !reflect.DeepEqual(source, f) {
			t.Errorf("Restrict() changed its input to %+v, want %+v", source, f)
		}
	})
}

func TestRestrict_roundTrip(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		body    string
		oldText string
	}{
		"replacement":        {body: "@@ -1,3 +1,3 @@\n a\n-b\n+B\n c\n", oldText: "a\nb\nc\n"},
		"separate blocks":    {body: "@@ -1,5 +1,5 @@\n-a\n+A\n b\n-c\n+C\n d\n-e\n+E\n", oldText: "a\nb\nc\nd\ne\n"},
		"uneven block":       {body: "@@ -1,4 +1,5 @@\n a\n-b\n-c\n+B\n+C\n+D\n d\n", oldText: "a\nb\nc\nd\n"},
		"two hunks":          {body: twoHunks, oldText: "a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\nl\n"},
		"new file":           {body: "@@ -0,0 +1,3 @@\n+a\n+b\n+c\n", oldText: ""},
		"deleted file":       {body: "@@ -1,3 +0,0 @@\n-a\n-b\n-c\n", oldText: "a\nb\nc\n"},
		"insertion at start": {body: "@@ -1,1 +1,3 @@\n+x\n+y\n a\n", oldText: "a\n"},
		"insertion at end":   {body: "@@ -1,2 +1,4 @@\n a\n b\n+c\n+d\n", oldText: "a\nb\n"},
		"carriage returns":   {body: "@@ -1,3 +1,4 @@\n a\r\n-b\n+B\r\n+x\n c\r\n", oldText: "a\r\nb\nc\r\n"},
		"newline added":      {body: "@@ -1,2 +1,2 @@\n a\n-b\n\\ No newline at end of file\n+b\n", oldText: "a\nb"},
		"newline removed":    {body: "@@ -1,2 +1,2 @@\n a\n-b\n+b\n\\ No newline at end of file\n", oldText: "a\nb\n"},
		"grown without one":  {body: "@@ -1,2 +1,3 @@\n a\n-b\n\\ No newline at end of file\n+b\n+c\n\\ No newline at end of file\n", oldText: "a\nb"},
		"shrunk without one": {body: "@@ -1,3 +1,2 @@\n a\n-b\n-c\n\\ No newline at end of file\n+B\n\\ No newline at end of file\n", oldText: "a\nb\nc"},
		"context at the end": {body: "@@ -1,2 +1,3 @@\n+x\n a\n b\n\\ No newline at end of file\n", oldText: "a\nb"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := parseOne(t, tt.body)

			for taken := range lineChoices(f) {
				want, err := diff.ApplyLines(tt.oldText, f, taken)
				if err != nil {
					t.Fatalf("ApplyLines(%v) error = %v", taken, err)
				}

				step := restrict(t, f, taken)

				got, err := diff.ApplyLines(tt.oldText, step, lineMasks(step, true))
				if err != nil {
					t.Fatalf("ApplyLines(Restrict(%v)) error = %v", taken, err)
				}
				if got != want {
					t.Fatalf("ApplyLines(Restrict(%v)) = %q, want %q", taken, got, want)
				}
				if len(step.Hunks) == 0 {
					continue
				}
				parsed, err := diff.Parse(strings.NewReader(diff.Format([]diff.File{step})))
				if err != nil {
					t.Fatalf("Parse(Format(Restrict(%v))) error = %v", taken, err)
				}
				if !reflect.DeepEqual(parsed, []diff.File{step}) {
					t.Fatalf("Parse(Format(Restrict(%v))) = %+v, want %+v", taken, parsed, step)
				}
			}
		})
	}
}

func lineChoices(f diff.File) func(yield func(taken [][]bool) bool) {
	type position struct{ hunk, line int }
	var changed []position
	for i, h := range f.Hunks {
		for n, l := range h.Lines {
			if l.Kind != diff.LineContext {
				changed = append(changed, position{i, n})
			}
		}
	}
	return func(yield func(taken [][]bool) bool) {
		for code := range 1 << len(changed) {
			taken := lineMasks(f, false)
			for i, p := range changed {
				taken[p.hunk][p.line] = code>>i&1 == 1
			}
			if !yield(taken) {
				return
			}
		}
	}
}

func TestRestrict_header(t *testing.T) {
	t.Parallel()
	const (
		newFile = "@@ -0,0 +1,3 @@\n+a\n+b\n+c\n"
		deleted = "@@ -1,3 +0,0 @@\n-a\n-b\n-c\n"
		edit    = "@@ -1,3 +1,3 @@\n a\n-b\n+B\n c\n"
	)
	added := diff.File{NewPath: "f.txt", NewMode: "100755", Status: diff.StatusAdded}
	removed := diff.File{OldPath: "f.txt", OldMode: "100755", Status: diff.StatusDeleted}
	renamed := diff.File{OldPath: "old.txt", NewPath: "f.txt", OldMode: "100644", NewMode: "100755", Status: diff.StatusRenamed}
	tests := map[string]struct {
		header diff.File
		body   string
		taken  []int
		want   diff.File
	}{
		"lines of a new file create it":          {header: added, body: newFile, taken: []int{0}, want: added},
		"some lines of a deleted file modify it": {header: removed, body: deleted, taken: []int{0}, want: diff.File{OldPath: "f.txt", NewPath: "f.txt", OldMode: "100755", NewMode: "100755"}},
		"every line of a deleted file drops it":  {header: removed, body: deleted, taken: []int{0, 1, 2}, want: removed},
		"lines of a rename carry it":             {header: renamed, body: edit, taken: []int{1}, want: renamed},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := tt.header
			f.Hunks = parseOne(t, tt.body).Hunks

			got := restrict(t, f, flatMask(f, tt.taken))

			got.Hunks = nil
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Restrict() header = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRestrict_failed(t *testing.T) {
	t.Parallel()
	f := parseOne(t, twoHunks)
	short := lineMasks(f, false)
	short[1] = short[1][:2]
	tests := map[string][][]bool{
		"no masks":         nil,
		"too few masks":    lineMasks(f, false)[:1],
		"too many masks":   append(lineMasks(f, true), nil),
		"a mask too short": short,
		"an empty mask":    {{}, nil},
	}

	for name, taken := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := diff.Restrict(f, taken)

			if err == nil {
				t.Errorf("Restrict() = %+v, want an error", got)
			}
		})
	}
}

package review

import (
	"reflect"
	"testing"

	"github.com/madalinpopa/jjreview/internal/diff"
	"github.com/madalinpopa/jjreview/internal/jj"
	"github.com/madalinpopa/jjreview/internal/theme"
)

func reviewFile() diff.File {
	return diff.File{OldPath: "f.txt", NewPath: "f.txt", Hunks: []diff.Hunk{
		{OldStart: 1, OldLines: 3, NewStart: 1, NewLines: 3, Lines: []diff.Line{
			{Kind: diff.LineContext, Text: "a", OldNo: 1, NewNo: 1},
			{Kind: diff.LineRemoved, Text: "b", OldNo: 2},
			{Kind: diff.LineAdded, Text: "B", NewNo: 2},
			{Kind: diff.LineContext, Text: "c", OldNo: 3, NewNo: 3},
		}},
		{OldStart: 10, OldLines: 1, NewStart: 10, NewLines: 2, Lines: []diff.Line{
			{Kind: diff.LineContext, Text: "j", OldNo: 10, NewNo: 10},
			{Kind: diff.LineAdded, Text: "k", NewNo: 11},
		}},
	}}
}

func TestNewReview_lineStates(t *testing.T) {
	t.Parallel()

	t.Run("marks changed lines open and the rest context", func(t *testing.T) {
		t.Parallel()

		r := newReview(reviewFile())

		want := [][]lineState{{lineContext, lineOpen, lineOpen, lineContext}, {lineContext, lineOpen}}
		if !reflect.DeepEqual(r.lines, want) {
			t.Errorf("newReview() lines = %v, want %v", r.lines, want)
		}
	})

	t.Run("gives a whole-only file one open line", func(t *testing.T) {
		t.Parallel()

		r := newReview(diff.File{OldPath: "x.bin", NewPath: "x.bin", Binary: true})

		if want := [][]lineState{{lineOpen}}; !reflect.DeepEqual(r.lines, want) {
			t.Errorf("newReview() lines = %v, want %v", r.lines, want)
		}
	})
}

func TestFileReview_state(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		lines    [][]lineState
		want     fileState
		units    []fileState
		picked   []int
		included [][]bool
		complete bool
	}{
		"nothing picked": {
			lines:    [][]lineState{{lineContext, lineOpen, lineOpen, lineContext}, {lineContext, lineOpen}},
			want:     stateNone,
			units:    []fileState{stateNone, stateNone},
			included: [][]bool{nil, nil},
		},
		"one hunk picked": {
			lines:    [][]lineState{{lineContext, linePicked, linePicked, lineContext}, {lineContext, lineOpen}},
			want:     stateSome,
			units:    []fileState{stateAll, stateNone},
			picked:   []int{0},
			included: [][]bool{{false, true, true, false}, nil},
		},
		"one line short of whole": {
			lines:    [][]lineState{{lineContext, linePicked, lineOpen, lineContext}, {lineContext, linePicked}},
			want:     stateSome,
			units:    []fileState{stateSome, stateAll},
			picked:   []int{0, 1},
			included: [][]bool{{false, true, false, false}, {false, true}},
		},
		"every line picked": {
			lines:    [][]lineState{{lineContext, linePicked, linePicked, lineContext}, {lineContext, linePicked}},
			want:     stateAll,
			units:    []fileState{stateAll, stateAll},
			picked:   []int{0, 1},
			included: [][]bool{{false, true, true, false}, {false, true}},
			complete: true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newReview(reviewFile())
			r.lines = tt.lines

			if got := r.state(); got != tt.want {
				t.Errorf("state() = %v, want %v", got, tt.want)
			}
			for k, want := range tt.units {
				if got := r.unitState(k); got != want {
					t.Errorf("unitState(%d) = %v, want %v", k, got, want)
				}
			}
			if got := r.picked(); !reflect.DeepEqual(got, tt.picked) {
				t.Errorf("picked() = %v, want %v", got, tt.picked)
			}
			if got := r.included(); !reflect.DeepEqual(got, tt.included) {
				t.Errorf("included() = %v, want %v", got, tt.included)
			}
			if got := r.complete(); got != tt.complete {
				t.Errorf("complete() = %v, want %v", got, tt.complete)
			}
		})
	}
}

func TestFileReview_toggle(t *testing.T) {
	t.Parallel()

	t.Run("a hunk picks its open lines and then releases them", func(t *testing.T) {
		t.Parallel()
		r := newReview(reviewFile())

		r.toggleUnit(0)
		picked := r.unitState(0)
		r.toggleUnit(0)

		if picked != stateAll || r.unitState(0) != stateNone {
			t.Errorf("unitState(0) = %v then %v, want %v then %v", picked, r.unitState(0), stateAll, stateNone)
		}
	})

	t.Run("a partly picked hunk is completed first", func(t *testing.T) {
		t.Parallel()
		r := newReview(reviewFile())
		r.lines[0][1] = linePicked

		r.toggleUnit(0)

		if want := []lineState{lineContext, linePicked, linePicked, lineContext}; !reflect.DeepEqual(r.lines[0], want) {
			t.Errorf("lines[0] = %v, want %v", r.lines[0], want)
		}
	})

	t.Run("an unknown hunk is ignored", func(t *testing.T) {
		t.Parallel()
		r := newReview(reviewFile())

		r.toggleUnit(-1)
		r.toggleUnit(2)

		if got := r.state(); got != stateNone {
			t.Errorf("state() = %v, want %v", got, stateNone)
		}
	})

	t.Run("the file completes a partial selection and then clears it", func(t *testing.T) {
		t.Parallel()
		r := newReview(reviewFile())
		r.lines[0][2] = linePicked

		r.toggleFile()
		all := r.state()
		r.toggleFile()

		if all != stateAll || r.state() != stateNone {
			t.Errorf("state() = %v then %v, want %v then %v", all, r.state(), stateAll, stateNone)
		}
	})
}

func TestFileReview_toggleLine(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		before lineState
		want   lineState
	}{
		"picks an open line":           {before: lineOpen, want: linePicked},
		"releases a picked line":       {before: linePicked, want: lineOpen},
		"leaves a context line as is":  {before: lineContext, want: lineContext},
		"leaves other lines untouched": {before: lineOpen, want: linePicked},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newReview(reviewFile())
			r.lines[0][1] = tt.before

			r.toggleLine(0, 1)

			want := [][]lineState{{lineContext, tt.want, lineOpen, lineContext}, {lineContext, lineOpen}}
			if !reflect.DeepEqual(r.lines, want) {
				t.Errorf("after toggleLine(0, 1) lines = %v, want %v", r.lines, want)
			}
		})
	}
}

func TestFileReview_partial(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		lines   []lineState
		removed bool
		want    bool
		shown   bool
	}{
		"nothing picked":                 {lines: []lineState{lineContext, lineOpen, lineOpen, lineContext}},
		"every line picked":              {lines: []lineState{lineContext, linePicked, linePicked, lineContext}},
		"one line picked":                {lines: []lineState{lineContext, lineOpen, linePicked, lineContext}, want: true, shown: true},
		"removed lines shown on request": {lines: []lineState{lineContext, lineOpen, lineOpen, lineContext}, removed: true, shown: true},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newReview(reviewFile())
			r.lines[0] = tt.lines
			r.removed[0] = tt.removed

			if got := r.partial(0); got != tt.want {
				t.Errorf("partial(0) = %v, want %v", got, tt.want)
			}
			if got := r.showsRemoved(0); got != tt.shown {
				t.Errorf("showsRemoved(0) = %v, want %v", got, tt.shown)
			}
		})
	}
}

func TestFileReview_toggleRemovedAll(t *testing.T) {
	t.Parallel()

	t.Run("hides every removed line when a partly selected hunk already shows its own", func(t *testing.T) {
		t.Parallel()
		f := diff.File{OldPath: "f.txt", NewPath: "f.txt", Hunks: []diff.Hunk{
			{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1, Lines: []diff.Line{
				{Kind: diff.LineRemoved, Text: "a", OldNo: 1},
				{Kind: diff.LineAdded, Text: "A", NewNo: 1},
			}},
			{OldStart: 10, OldLines: 1, NewStart: 10, NewLines: 1, Lines: []diff.Line{
				{Kind: diff.LineRemoved, Text: "j", OldNo: 10},
				{Kind: diff.LineAdded, Text: "J", NewNo: 10},
			}},
		}}
		r := newReview(f)
		r.lines[0][1] = linePicked
		r.removed[1] = true

		r.toggleRemovedAll(f, true)

		if r.showsRemoved(1) {
			t.Errorf("showsRemoved(1) = true after toggleRemovedAll, want false")
		}
		r.lines[0][1] = lineOpen
		if r.showsRemoved(0) {
			t.Errorf("showsRemoved(0) = true once hunk 0 is no longer partly selected, want false")
		}
	})
}

func TestFileReview_pickedLines(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		lines   [][]lineState
		want    int
		partial bool
	}{
		"nothing picked":     {lines: [][]lineState{{lineContext, lineOpen, lineOpen}, {lineOpen}}},
		"a whole hunk":       {lines: [][]lineState{{lineContext, linePicked, linePicked}, {lineOpen}}, want: 2},
		"one line of a hunk": {lines: [][]lineState{{lineContext, linePicked, lineOpen}, {linePicked}}, want: 2, partial: true},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := fileReview{lines: tt.lines}

			got, partial := r.pickedLines()

			if got != tt.want || partial != tt.partial {
				t.Errorf("pickedLines() = %d, %v, want %d, %v", got, partial, tt.want, tt.partial)
			}
		})
	}
}

func TestStatsText_success(t *testing.T) {
	t.Parallel()
	h := reviewFile().Hunks[0]
	tests := map[string]struct {
		lines []lineState
		want  string
	}{
		"nothing picked":    {lines: []lineState{lineContext, lineOpen, lineOpen, lineContext}, want: "+1 −1"},
		"every line picked": {lines: []lineState{lineContext, linePicked, linePicked, lineContext}, want: "+1 −1"},
		"the added line":    {lines: []lineState{lineContext, lineOpen, linePicked, lineContext}, want: "+1 −0 of +1 −1"},
		"the removed line":  {lines: []lineState{lineContext, linePicked, lineOpen, lineContext}, want: "+0 −1 of +1 −1"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := statsText(h, tt.lines); got != tt.want {
				t.Errorf("statsText() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadCursor_success(t *testing.T) {
	t.Parallel()
	lines := make([]diff.Line, 0, 6)
	for i := range 6 {
		lines = append(lines, diff.Line{Kind: diff.LineAdded, Text: "x", NewNo: i + 1})
	}
	files := []diff.File{{NewPath: "f.txt", Status: diff.StatusAdded, Hunks: []diff.Hunk{{NewStart: 1, NewLines: 6, Lines: lines}}}}
	envFor := func(changeID string) Env {
		env := Env{Loaded: true, Change: jj.Change{ChangeID: changeID, CommitID: changeID + "-commit"}}
		env.Theme, env.Width, env.ListHeight = theme.Default(), 80, 20
		return env
	}

	t.Run("keeps the cursor when the same change reloads", func(t *testing.T) {
		t.Parallel()
		m := New(t.Context(), nil, nil)
		m.Load(files, "", envFor("a"))
		m.moveCursor(envFor("a"), 4)
		before := m.cursor

		m.Load(files, "f.txt", envFor("a"))

		if m.cursor != before {
			t.Errorf("cursor = %d, want %d", m.cursor, before)
		}
	})

	t.Run("starts at the first change of another change", func(t *testing.T) {
		t.Parallel()
		m := New(t.Context(), nil, nil)
		m.Load(files, "", envFor("a"))
		want := m.cursor
		m.moveCursor(envFor("a"), 4)

		m.Load(files, "", envFor("b"))

		if m.cursor != want {
			t.Errorf("cursor = %d, want %d", m.cursor, want)
		}
	})
}

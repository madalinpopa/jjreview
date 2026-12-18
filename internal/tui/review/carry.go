package review

import (
	"fmt"
	"slices"
	"strings"

	"github.com/madalinpopa/jjreview/internal/diff"
	"github.com/madalinpopa/jjreview/internal/tui/ui"
)

type lostPicks struct {
	lines int
	files int
}

func (l lostPicks) String() string {
	var parts []string
	if l.lines > 0 {
		parts = append(parts, lostNote(l.lines, "line"))
	}
	if l.files > 0 {
		parts = append(parts, lostNote(l.files, "file"))
	}
	return strings.Join(parts, "; ")
}

func lostNote(n int, unit string) string {
	verb := "was"
	if n > 1 {
		verb = "were"
	}
	return fmt.Sprintf("%d selected %s changed and %s unselected", n, ui.Plural(n, unit), verb)
}

func (l *lostPicks) add(f diff.File, lines int) {
	if wholeOnly(f) {
		l.files += lines
		return
	}
	l.lines += lines
}

func (r fileReview) carryPicks(f, prev diff.File, prevReview fileReview, sameParent bool) int {
	had, _ := prevReview.pickedLines()
	if had == 0 {
		return 0
	}
	switch {
	case !sameHeader(f, prev) || wholeOnly(f) != wholeOnly(prev):
	case wholeOnly(f):
		if sameContent(f, prev) {
			r.setUnit(0, linePicked)
		}
	case sameParent || sameBase(f, prev):
		r.carryLines(f, prev, prevReview)
	default:
		r.carryHunks(f, prev, prevReview)
	}
	kept, _ := r.pickedLines()
	return had - kept
}

func sameHeader(a, b diff.File) bool {
	return a.OldPath == b.OldPath && a.NewPath == b.NewPath && a.OldMode == b.OldMode && a.NewMode == b.NewMode &&
		a.Status == b.Status && a.Binary == b.Binary
}

func sameContent(a, b diff.File) bool {
	if a.NewHash == "" && b.NewHash == "" {
		return !a.Binary && len(a.Hunks) == 0 && len(b.Hunks) == 0
	}
	return sameBase(a, b) && (a.Status == diff.StatusDeleted || sameBlob(a.NewHash, b.NewHash))
}

func sameBase(a, b diff.File) bool {
	return a.Status == diff.StatusAdded || sameBlob(a.OldHash, b.OldHash)
}

func sameBlob(a, b string) bool {
	return a == b && strings.Trim(a, "0") != ""
}

type linePos struct {
	hunk  int
	index int
}

type changedLines struct {
	removed map[int]linePos
	added   map[int][]linePos
}

func changedLinesOf(f diff.File) changedLines {
	out := changedLines{removed: map[int]linePos{}, added: map[int][]linePos{}}
	for k, h := range f.Hunks {
		old := oldBegin(h) - 1
		for n, l := range h.Lines {
			pos := linePos{hunk: k, index: n}
			switch l.Kind {
			case diff.LineAdded:
				out.added[old] = append(out.added[old], pos)
				continue
			case diff.LineRemoved:
				out.removed[l.OldNo] = pos
			}
			old = l.OldNo
		}
	}
	return out
}

func (r fileReview) carryLines(f, prev diff.File, prevReview fileReview) {
	now, before := changedLinesOf(f), changedLinesOf(prev)
	carry := func(to, from linePos) {
		r.lines[to.hunk][to.index] = prevReview.lines[from.hunk][from.index]
	}
	for no, to := range now.removed {
		if from, ok := before.removed[no]; ok && sameLine(diffLineAt(f, to), diffLineAt(prev, from)) {
			carry(to, from)
		}
	}
	for gap, to := range now.added {
		from := before.added[gap]
		for _, p := range matchLines(linesAt(prev, from), linesAt(f, to)) {
			carry(to[p.now], from[p.before])
		}
	}
}

func diffLineAt(f diff.File, p linePos) diff.Line {
	return f.Hunks[p.hunk].Lines[p.index]
}

func linesAt(f diff.File, at []linePos) []diff.Line {
	lines := make([]diff.Line, len(at))
	for i, p := range at {
		lines[i] = diffLineAt(f, p)
	}
	return lines
}

type linePair struct {
	before int
	now    int
}

func matchLines(before, now []diff.Line) []linePair {
	var pairs []linePair
	if slices.EqualFunc(before, now, sameLine) {
		for i := range before {
			pairs = append(pairs, linePair{before: i, now: i})
		}
		return pairs
	}
	anchors := uniquePairs(before, now)
	if len(anchors) == 0 {
		return nil
	}
	from := linePair{}
	for _, a := range append(anchors, linePair{before: len(before), now: len(now)}) {
		for _, p := range matchLines(before[from.before:a.before], now[from.now:a.now]) {
			pairs = append(pairs, linePair{before: from.before + p.before, now: from.now + p.now})
		}
		if a.before < len(before) {
			pairs = append(pairs, a)
		}
		from = linePair{before: a.before + 1, now: a.now + 1}
	}
	return pairs
}

func uniquePairs(before, now []diff.Line) []linePair {
	type content struct {
		text      string
		noNewline bool
	}
	index := func(lines []diff.Line) map[content]int {
		at := make(map[content]int, len(lines))
		for i, l := range lines {
			c := content{text: l.Text, noNewline: l.NoNewline}
			if _, seen := at[c]; seen {
				at[c] = -1
				continue
			}
			at[c] = i
		}
		return at
	}
	then, there := index(before), index(now)
	var pairs []linePair
	for i, l := range before {
		c := content{text: l.Text, noNewline: l.NoNewline}
		if j, ok := there[c]; ok && j >= 0 && then[c] == i {
			pairs = append(pairs, linePair{before: i, now: j})
		}
	}
	return longestOrdered(pairs)
}

func longestOrdered(pairs []linePair) []linePair {
	var tails []int
	prev := make([]int, len(pairs))
	for i, p := range pairs {
		n, _ := slices.BinarySearchFunc(tails, p.now, func(t, now int) int { return pairs[t].now - now })
		prev[i] = -1
		if n > 0 {
			prev[i] = tails[n-1]
		}
		if n == len(tails) {
			tails = append(tails, i)
		} else {
			tails[n] = i
		}
	}
	if len(tails) == 0 {
		return nil
	}
	out := make([]linePair, len(tails))
	for n, i := len(tails)-1, tails[len(tails)-1]; i >= 0; n, i = n-1, prev[i] {
		out[n] = pairs[i]
	}
	return out
}

func (r fileReview) carryHunks(f, prev diff.File, prevReview fileReview) {
	for k, h := range f.Hunks {
		from, ok := onlyHunk(prev, h)
		if _, unique := onlyHunk(f, h); ok && unique {
			copy(r.lines[k], prevReview.lines[from])
		}
	}
}

func onlyHunk(f diff.File, h diff.Hunk) (int, bool) {
	at := -1
	for k, other := range f.Hunks {
		if !sameLines(other, h) {
			continue
		}
		if at >= 0 {
			return -1, false
		}
		at = k
	}
	return at, at >= 0
}

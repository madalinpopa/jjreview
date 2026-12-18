package diff

import "fmt"

type stepLine struct {
	line Line
	from bool
	to   bool
}

func Restrict(f File, taken [][]bool) (File, error) {
	if err := checkMasks(f, taken); err != nil {
		return File{}, err
	}
	out := f
	if f.Status == StatusDeleted && leavesLines(f, taken) {
		out.NewPath, out.NewMode, out.Status = f.OldPath, f.OldMode, StatusModified
	}
	out.Hunks = nil
	shift := 0
	for i, h := range f.Hunks {
		lines := stepLines(h, taken[i])
		first := firstLine(h.OldStart, h.OldLines)
		if hunk, ok := stepHunk(h.Section, lines, first, first+shift); ok {
			out.Hunks = append(out.Hunks, hunk)
		}
		shift += toLines(lines) - h.OldLines
	}
	return out, nil
}

func checkMasks(f File, masks [][]bool) error {
	if len(masks) != len(f.Hunks) {
		return fmt.Errorf("restrict: %d line masks for %d hunks", len(masks), len(f.Hunks))
	}
	for i, mask := range masks {
		if mask != nil && len(mask) != len(f.Hunks[i].Lines) {
			return fmt.Errorf("restrict hunk %d: mask of %d lines for %d lines", i, len(mask), len(f.Hunks[i].Lines))
		}
	}
	return nil
}

func leavesLines(f File, taken [][]bool) bool {
	for i, h := range f.Hunks {
		for n, l := range h.Lines {
			if l.Kind != LineContext && !isTaken(taken[i], n) {
				return true
			}
		}
	}
	return false
}

func isTaken(mask []bool, n int) bool {
	return mask != nil && mask[n]
}

func stepLines(h Hunk, taken []bool) []stepLine {
	var lines []stepLine
	for n, l := range h.Lines {
		s := stepLine{line: l, from: true, to: true}
		switch l.Kind {
		case LineAdded:
			s.from, s.to = false, isTaken(taken, n)
		case LineRemoved:
			s.to = !isTaken(taken, n)
		}
		if s.from || s.to {
			lines = append(lines, s)
		}
	}
	return lines
}

func toLines(lines []stepLine) int {
	n := 0
	for _, s := range lines {
		if s.to {
			n++
		}
	}
	return n
}

func stepHunk(section string, lines []stepLine, oldNo, newNo int) (Hunk, bool) {
	h := Hunk{Section: section}
	lastFrom, lastTo := -1, -1
	changed := false
	for n, s := range lines {
		if s.from {
			lastFrom = n
		}
		if s.to {
			lastTo = n
		}
		changed = changed || s.from != s.to
	}
	if !changed {
		return Hunk{}, false
	}
	oldFirst, newFirst := oldNo, newNo
	for n, s := range lines {
		fromEnd := n == lastFrom && s.line.NoNewline
		toEnd := n == lastTo && s.line.NoNewline
		if s.from && s.to && fromEnd == toEnd {
			h.Lines = append(h.Lines, Line{Kind: LineContext, Text: s.line.Text, OldNo: oldNo, NewNo: newNo, NoNewline: fromEnd})
			oldNo++
			newNo++
			continue
		}
		if s.from {
			h.Lines = append(h.Lines, Line{Kind: LineRemoved, Text: s.line.Text, OldNo: oldNo, NoNewline: fromEnd})
			oldNo++
		}
		if s.to {
			h.Lines = append(h.Lines, Line{Kind: LineAdded, Text: s.line.Text, NewNo: newNo, NoNewline: toEnd})
			newNo++
		}
	}
	h.OldLines, h.NewLines = oldNo-oldFirst, newNo-newFirst
	h.OldStart, h.NewStart = hunkStart(oldFirst, h.OldLines), hunkStart(newFirst, h.NewLines)
	return h, true
}

func hunkStart(first, count int) int {
	if count == 0 {
		return first - 1
	}
	return first
}

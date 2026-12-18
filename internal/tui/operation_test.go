package tui_test

import (
	"errors"
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/madalinpopa/jjreview/internal/diff"
	"github.com/madalinpopa/jjreview/internal/jj"
	"github.com/madalinpopa/jjreview/internal/tui"
)

func operationsChanged(t *testing.T, m tui.Model) tui.Model {
	t.Helper()
	m, cmd := update(t, m, tui.OperationsChangedMsg{})
	return run(t, m, cmd)
}

func refreshing(t *testing.T, m tui.Model, src *fakeSource) (tui.Model, tea.Cmd) {
	t.Helper()
	src.op += "+"
	m, check := update(t, m, tui.OperationsChangedMsg{})
	return update(t, m, check())
}

func refreshed(t *testing.T, m tui.Model, src *fakeSource) tui.Model {
	t.Helper()
	m, refresh := refreshing(t, m, src)
	return run(t, m, refresh)
}

func tracedSource() *fakeSource {
	src := revisionSource()
	src.op = "op1"
	return src
}

type loadCounts struct{ changes, diffs, logs int }

func countLoads(src *fakeSource) loadCounts {
	return loadCounts{changes: len(src.changeRevs), diffs: src.diffCalls, logs: src.logCalls}
}

func TestOperationsChanged_ignored(t *testing.T) {
	t.Run("the operation jjr loaded from reloads nothing", func(t *testing.T) {
		src := tracedSource()
		m := press(t, loaded(t, src), "2")
		before := countLoads(src)

		operationsChanged(t, m)

		if got := countLoads(src); got != before {
			t.Errorf("loads = %+v, want %+v", got, before)
		}
	})

	t.Run("an operation of jjr itself reloads nothing again", func(t *testing.T) {
		src := tracedSource()
		m := press(t, loaded(t, src), "2", "j", "a")
		src.op = "op2"
		m = press(t, m, "y")
		before := countLoads(src)

		operationsChanged(t, m)

		if got := countLoads(src); got != before {
			t.Errorf("loads = %+v, want %+v", got, before)
		}
	})

	t.Run("a snapshot taken by showing a tab reloads nothing", func(t *testing.T) {
		src := tracedSource()
		m := loaded(t, src)
		src.op = "op2"
		m = press(t, m, "2")
		before := countLoads(src)

		operationsChanged(t, m)

		if got := countLoads(src); got != before {
			t.Errorf("loads = %+v, want %+v", got, before)
		}
	})

	t.Run("a second event for the same operation reloads nothing", func(t *testing.T) {
		src := tracedSource()
		m := press(t, loaded(t, src), "2")
		src.op = "op2"
		m = operationsChanged(t, m)
		before := countLoads(src)

		operationsChanged(t, m)

		if got := countLoads(src); got != before {
			t.Errorf("loads = %+v, want %+v", got, before)
		}
	})
}

func TestOperationsChanged_tabs(t *testing.T) {
	t.Run("refreshes the visible tab and the others when shown", func(t *testing.T) {
		src := tracedSource()
		src.bookmarks = []jj.Bookmark{{Name: "main", CommitID: "parentcommit"}}
		m := press(t, loaded(t, src), "3", "4", "2")
		src.op = "op2"
		src.log = withoutEntry(logLines(), "childcommit")
		src.bookmarks = append(src.bookmarks, jj.Bookmark{Name: "outside", CommitID: "childcommit"})
		src.ops = []jj.Operation{{ID: "ffff9999ffff", Description: "new empty commit", Current: true}}

		m = operationsChanged(t, m)

		assertMissing(t, view(m), "child feature")
		assertContains(t, view(press(t, m, "3")), "outside")
		assertContains(t, view(press(t, m, "4")), "new empty commit")
	})

	t.Run("waits for an open prompt", func(t *testing.T) {
		src := tracedSource()
		m := press(t, loaded(t, src), "2", "j", "a")
		src.op = "op2"
		logs := src.logCalls

		m = operationsChanged(t, m)

		if src.logCalls != logs {
			t.Errorf("Log() calls = %d, want %d while the prompt is open", src.logCalls, logs)
		}
		press(t, m, "esc")
		if src.logCalls != logs+1 {
			t.Errorf("Log() calls = %d, want %d after the prompt closed", src.logCalls, logs+1)
		}
	})
}

func TestOperationsChanged_workingCopy(t *testing.T) {
	t.Run("reloads a rewritten working copy and keeps the selection", func(t *testing.T) {
		src := tracedSource()
		m := press(t, loaded(t, src), "tab", "j", "tab", "space", "2")
		src.op = "op2"
		src.change.CommitID, src.change.Description = "commit2", "described outside"
		src.revFiles["commit2"] = []diff.File{mainFile(), readmeFile()}

		m = press(t, operationsChanged(t, m), "1")

		assertContains(t, view(m), "@ kxyzabcd", "described outside", "1 hunk selected")
		if got := m.CurrentFile(); got != "src/main.go" {
			t.Errorf("CurrentFile() = %q, want %q", got, "src/main.go")
		}
	})

	t.Run("keeps the diff when the working copy moved", func(t *testing.T) {
		src := tracedSource()
		m := press(t, loaded(t, src), "space")
		src.op = "op2"
		src.revErrs = map[string]error{jj.WorkingCopyRevset("kxyzabcdefgh"): noRevision()}
		diffs := src.diffCalls

		m = operationsChanged(t, m)

		assertContains(t, view(m), "working copy moved; press @ to review it", "@ kxyzabcd", "1 hunk selected")
		if src.diffCalls != diffs {
			t.Errorf("Diff() calls = %d, want %d", src.diffCalls, diffs)
		}
	})

	t.Run("loads again after a failed load", func(t *testing.T) {
		src := tracedSource()
		src.err = errors.New("working copy is stale")
		m := loaded(t, src)
		assertContains(t, view(m), "working copy is stale")
		src.err, src.op = nil, "op2"

		m = operationsChanged(t, m)

		assertContains(t, view(m), "src/ui/view.go")
	})

	t.Run("blocks commits when the reviewed change cannot be read", func(t *testing.T) {
		src := tracedSource()
		m := press(t, loaded(t, src), "space")
		src.op = "op2"
		src.revErrs = map[string]error{jj.WorkingCopyRevset("kxyzabcdefgh"): errors.New("working copy is stale")}

		m = operationsChanged(t, m)

		assertContains(t, view(m), "working copy is stale", "1 hunk selected")
		if press(t, m, "c").ModalOpen() {
			t.Error("ModalOpen() = true, want the commit blocked")
		}
		src.op, src.revErrs = "op3", nil
		m = operationsChanged(t, m)
		if !press(t, m, "c").ModalOpen() {
			t.Error("ModalOpen() = false, want the commit possible after recovery")
		}
	})
}

func TestOperationsChanged_revision(t *testing.T) {
	const parent = "pqrsparent00"
	reviewed := jj.VisibleRevset(jj.ChangeRevset(parent))
	reviewing := func(t *testing.T) (*fakeSource, tui.Model) {
		t.Helper()
		src := tracedSource()
		src.revisions[reviewed] = src.revisions[jj.VisibleCommitRevset("parentcommit")]
		return src, press(t, press(t, loaded(t, src), reviewParent()...), "space")
	}

	t.Run("reloads a rewritten revision and keeps the selection", func(t *testing.T) {
		src, m := reviewing(t)
		rewritten := src.revisions[reviewed]
		rewritten.CommitID, rewritten.Description = "parentcommit2", "reworded outside"
		src.revisions[reviewed], src.revisions[jj.VisibleCommitRevset("parentcommit2")] = rewritten, rewritten
		src.revFiles["parentcommit2"] = src.revFiles["parentcommit"]
		src.op = "op2"

		m = operationsChanged(t, m)

		assertContains(t, view(m), "reworded outside", "1 hunk selected")
	})

	t.Run("follows a revision that became immutable without loading its diff", func(t *testing.T) {
		src, m := reviewing(t)
		published := src.revisions[reviewed]
		published.Immutable = true
		src.revisions[reviewed] = published
		src.op = "op2"
		diffs := src.diffCalls

		m = operationsChanged(t, m)

		if press(t, m, "c").ModalOpen() || src.diffCalls != diffs {
			t.Errorf("commit allowed or Diff() calls = %d, want a read-only review with %d calls", src.diffCalls, diffs)
		}
	})

	t.Run("marks an abandoned revision out of date", func(t *testing.T) {
		src, m := reviewing(t)
		src.revErrs = map[string]error{reviewed: noRevision()}
		src.op = "op2"

		m = operationsChanged(t, m)

		assertContains(t, view(m), "review out of date; press @ to review the working copy")
	})

	t.Run("keeps the reviewed copy of a change that became divergent", func(t *testing.T) {
		src, m := reviewing(t)
		src.revErrs = map[string]error{reviewed: fmt.Errorf("jj log: %w", jj.ErrMultipleRevisions)}
		src.op = "op2"
		diffs := src.diffCalls

		m = operationsChanged(t, m)

		assertContains(t, view(m), "@ pqrspare", "1 hunk selected")
		assertMissing(t, view(m), "out of date")
		if src.diffCalls != diffs {
			t.Errorf("Diff() calls = %d, want %d", src.diffCalls, diffs)
		}
	})
}

func TestOperationsChanged_repository(t *testing.T) {
	dir, client := newSplitRepo(t)
	writeSplitFile(t, dir+"/file.txt", "one\n", 0o644)
	m := press(t, loaded(t, client), "space")

	runSplitJJ(t, dir, "describe", "-m", "described outside")
	m = operationsChanged(t, m)
	assertContains(t, view(m), "described outside", "1 hunk selected")

	runSplitJJ(t, dir, "new", "-m", "next work")
	m = operationsChanged(t, m)
	assertContains(t, view(m), "working copy moved; press @ to review it", "+ one", "1 hunk selected")

	m = press(t, m, "@")
	assertContains(t, view(m), "next work", "no changes")
}

func TestOperationsChanged_whileChecking(t *testing.T) {
	src := tracedSource()
	m := press(t, loaded(t, src), "space")
	src.op = "op2"
	src.change.CommitID = "commit2"
	src.revFiles["commit2"] = []diff.File{viewFile(), readmeFile()}
	m, check := update(t, m, tui.OperationsChangedMsg{})
	m = press(t, m, "c")

	m = run(t, m, check)

	if !m.ModalOpen() || len(src.diffRevs) != 1 {
		t.Fatalf("ModalOpen() = %v, Diff() revs = %q, want the dialog open and no reload under it", m.ModalOpen(), src.diffRevs)
	}
	press(t, m, "esc")
	if got := src.diffRevs[len(src.diffRevs)-1]; got != "commit2" {
		t.Errorf("Diff() last rev = %q, want commit2 after the dialog closed", got)
	}
}

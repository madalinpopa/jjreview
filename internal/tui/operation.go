package tui

import (
	"context"
	"errors"

	tea "charm.land/bubbletea/v2"
	"github.com/madalinpopa/jjreview/internal/jj"
	"github.com/madalinpopa/jjreview/internal/tui/review"
)

type OperationsChangedMsg struct{}

type observedMsg struct {
	op   string
	next tea.Msg
}

type operationMsg struct {
	op     string
	target string
	head   string
	change jj.Change
	err    error
}

func (m *Model) updateOperations(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case OperationsChangedMsg:
		m.opsChanged = true
	case observedMsg:
		return m.applyObserved(msg)
	case operationMsg:
		return m.applyOperation(msg)
	}
	return nil
}

func (m *Model) observed(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	m.observing++
	ctx, src := m.ctx, m.src
	return func() tea.Msg {
		op, err := src.SnapshotOperation(ctx)
		if err != nil {
			op = ""
		}
		return observedMsg{op: op, next: cmd()}
	}
}

func (m *Model) applyObserved(msg observedMsg) tea.Cmd {
	m.observing--
	if msg.op != "" && msg.op != m.seenOp {
		m.seenOp = msg.op
		for _, t := range m.registry() {
			if t.view != m.view {
				t.tab.MarkStale()
			}
		}
	}
	return func() tea.Msg { return msg.next }
}

func (m *Model) loadedAt(op string) {
	if _, ok := m.active(); ok || op == "" || op == m.seenOp {
		return
	}
	m.seenOp = op
	m.markStale()
}

func (m *Model) operationHeld() bool {
	if t, ok := m.active(); ok && (t.tab.OverlayOpen() || t.tab.Captures()) {
		return true
	}
	return m.lock().Busy || m.checkingOp || m.observing > 0 || m.edit != editIdle ||
		m.toast.Running() || m.review.Holding() || m.bookmarks.OverlayOpen()
}

func (m *Model) checkOperation() tea.Cmd {
	m.opsChanged, m.checkingOp = false, true
	ctx, src, seen, target, head, workingCopy := m.ctx, m.src, m.seenOp, m.target, m.targetHead, m.change.WorkingCopy
	return func() tea.Msg {
		msg := operationMsg{target: target, head: head}
		op, err := src.CurrentOperation(ctx)
		if err != nil || op == seen {
			return msg
		}
		if snapshot, err := src.SnapshotOperation(ctx); err == nil {
			op = snapshot
		}
		msg.op = op
		if target != "" {
			msg.change, msg.err = reviewedChange(ctx, src, target, head, workingCopy)
		}
		return msg
	}
}

func reviewedChange(ctx context.Context, src Source, target, head string, workingCopy bool) (jj.Change, error) {
	if workingCopy {
		return src.Change(ctx, jj.WorkingCopyRevset(target))
	}
	change, err := src.Change(ctx, jj.VisibleRevset(jj.ChangeRevset(target)))
	if errors.Is(err, jj.ErrMultipleRevisions) {
		return src.Change(ctx, jj.VisibleCommitRevset(head))
	}
	return change, err
}

func (m *Model) applyOperation(msg operationMsg) tea.Cmd {
	m.checkingOp = false
	if msg.op == "" {
		return nil
	}
	if m.operationHeld() || msg.target != m.target || msg.head != m.targetHead {
		m.opsChanged = true
		return nil
	}
	m.seenOp = msg.op
	cmd := m.followOperation(msg)
	return tea.Batch(cmd, m.refreshTabs())
}

func (m *Model) followOperation(msg operationMsg) tea.Cmd {
	switch {
	case m.blocked:
		return nil
	case m.err != nil:
		return m.reload()
	case errors.Is(msg.err, jj.ErrNoRevision) && m.change.WorkingCopy:
		m.change.WorkingCopy = false
		m.status = movedStatus
	case errors.Is(msg.err, jj.ErrNoRevision):
		m.outdated = true
		m.status = review.OutdatedStatus
	case msg.err != nil:
		m.outdated = true
		m.status = msg.err.Error()
	case msg.change.CommitID == m.targetHead && !m.outdated:
		m.change = msg.change
	case m.change.WorkingCopy:
		return m.reload()
	default:
		m.outdated = true
		return m.loadRevision(reviewedStep, jj.VisibleCommitRevset(msg.change.CommitID))
	}
	return nil
}

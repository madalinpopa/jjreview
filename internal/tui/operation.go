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
	view view
	op   string
	next tea.Msg
}

type operationMsg struct {
	seen   string
	op     string
	target string
	head   string
	change jj.Change
	moved  bool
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
	ctx, src, from := m.ctx, m.src, m.view
	return func() tea.Msg {
		op, err := src.SnapshotOperation(ctx)
		if err != nil {
			op = ""
		}
		return observedMsg{view: from, op: op, next: cmd()}
	}
}

func (m *Model) applyObserved(msg observedMsg) tea.Cmd {
	m.observing--
	if msg.op != "" && msg.op != m.tabsOp {
		for _, t := range m.registry() {
			if t.view != msg.view {
				t.tab.MarkStale()
			}
		}
		if _, ok := m.active(); !ok || m.view == msg.view {
			m.tabsOp = msg.op
		}
	}
	if msg.op != "" && (msg.op != m.reviewOp || msg.op != m.tabsOp) {
		m.opsChanged = true
	}
	return func() tea.Msg { return msg.next }
}

func (m *Model) loadedAt(op string) {
	if op == "" {
		return
	}
	m.reviewOp = op
	if _, ok := m.active(); ok || op == m.tabsOp {
		return
	}
	m.tabsOp = op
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
	ctx, src, seen, tabs, target, head, workingCopy := m.ctx, m.src, m.reviewOp, m.tabsOp, m.target, m.targetHead, m.change.WorkingCopy
	return func() tea.Msg {
		msg := operationMsg{seen: seen, target: target, head: head}
		op, err := src.CurrentOperation(ctx)
		if err != nil || op == seen && op == tabs {
			return msg
		}
		if snapshot, err := src.SnapshotOperation(ctx); err == nil {
			op = snapshot
		}
		msg.op = op
		if target != "" && op != seen {
			msg.change, msg.moved, msg.err = reviewedChange(ctx, src, target, head, workingCopy)
		}
		return msg
	}
}

func reviewedChange(ctx context.Context, src Source, target, head string, workingCopy bool) (jj.Change, bool, error) {
	if workingCopy {
		change, err := src.Change(ctx, jj.WorkingCopyRevset(target))
		if !errors.Is(err, jj.ErrNoRevision) {
			return change, false, err
		}
	}
	change, err := src.Change(ctx, jj.VisibleRevset(jj.ChangeRevset(target)))
	if errors.Is(err, jj.ErrMultipleRevisions) {
		change, err = src.Change(ctx, jj.VisibleCommitRevset(head))
	}
	return change, workingCopy, err
}

func (m *Model) applyOperation(msg operationMsg) tea.Cmd {
	m.checkingOp = false
	if msg.op == "" {
		return nil
	}
	if m.operationHeld() || msg.seen != m.reviewOp || msg.target != m.target || msg.head != m.targetHead {
		m.opsChanged = true
		return nil
	}
	var cmd tea.Cmd
	if msg.op != m.reviewOp {
		m.reviewOp = msg.op
		cmd = m.followOperation(msg)
	}
	if msg.op != m.tabsOp {
		m.tabsOp = msg.op
		if m.view == logView {
			m.log.HoldCursor()
		}
		cmd = tea.Batch(cmd, m.refreshTabs())
	}
	return cmd
}

func (m *Model) followOperation(msg operationMsg) tea.Cmd {
	switch {
	case m.blocked:
		return nil
	case m.err != nil:
		return m.reloadReview()
	}
	if msg.moved {
		m.change.WorkingCopy = false
		m.status = movedStatus
	}
	switch {
	case errors.Is(msg.err, jj.ErrNoRevision) && m.status == movedStatus:
		m.outdated = true
		m.status = joinStatus("working copy moved", review.OutdatedStatus)
	case errors.Is(msg.err, jj.ErrNoRevision):
		m.outdated = true
		m.status = review.OutdatedStatus
	case msg.err != nil:
		m.outdated = true
		m.status = msg.err.Error()
	case msg.change.CommitID == m.targetHead && !m.outdated:
		m.change = msg.change
	case m.change.WorkingCopy:
		return m.reloadReview()
	default:
		m.outdated = true
		return m.loadRevision(reviewedStep, jj.VisibleCommitRevset(msg.change.CommitID))
	}
	return nil
}

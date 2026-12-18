package tui

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/madalinpopa/jjreview/internal/diff"
	"github.com/madalinpopa/jjreview/internal/jj"
)

const movedStatus = "working copy moved; press @ to review it"

type loadedMsg struct {
	change jj.Change
	files  []diff.File
	root   string
	op     string
	moved  bool
	err    error
}

func load(ctx context.Context, src Source, rev string) tea.Cmd {
	return func() tea.Msg {
		return fetch(ctx, src, rev)
	}
}

func (m *Model) canReload() bool {
	if !m.canLoad() {
		return false
	}
	if m.err == nil && !m.change.WorkingCopy {
		m.status = "not the working copy; press @ to reload"
		return false
	}
	return true
}

func (m *Model) reload() tea.Cmd {
	m.reloading = true
	m.changed = false
	m.markStale()
	rev := m.rev
	if m.target != "" {
		rev = jj.WorkingCopyRevset(m.target)
	}
	return load(m.ctx, m.src, rev)
}

type workingCopyMsg struct {
	commitID string
	moved    bool
}

func (m *Model) checkWorkingCopy() tea.Cmd {
	ctx, src, target, head := m.ctx, m.src, m.target, m.targetHead
	return func() tea.Msg {
		change, err := src.Change(ctx, jj.WorkingCopyRevset(target))
		return workingCopyMsg{commitID: head, moved: errors.Is(err, jj.ErrNoRevision) || err == nil && change.CommitID != head}
	}
}

func (m *Model) applyWorkingCopy(msg workingCopyMsg) {
	if msg.moved && msg.commitID == m.targetHead && m.change.WorkingCopy {
		m.change.WorkingCopy = false
		m.status = movedStatus
	}
}

func fetch(ctx context.Context, src Source, rev string) loadedMsg {
	op, err := src.SnapshotOperation(ctx)
	if err != nil {
		op = ""
	}
	msg := fetchChange(ctx, src, rev)
	msg.op = op
	return msg
}

func fetchChange(ctx context.Context, src Source, rev string) loadedMsg {
	change, err := src.Change(ctx, rev)
	if err != nil {
		return loadedMsg{err: fmt.Errorf("load change %s: %w", rev, err), moved: errors.Is(err, jj.ErrNoRevision)}
	}
	files, err := src.Diff(ctx, change.CommitID)
	if err != nil {
		return loadedMsg{err: fmt.Errorf("load diff %s: %w", rev, err)}
	}
	root, err := src.WorkspaceRoot(ctx)
	if err != nil {
		return loadedMsg{err: fmt.Errorf("find workspace root: %w", err)}
	}
	return loadedMsg{change: change, files: files, root: root}
}

type FilesChangedMsg struct{}

func (m *Model) filesChanged() tea.Cmd {
	if m.lock().Busy {
		return nil
	}
	if m.err == nil && !m.change.WorkingCopy {
		m.changed = false
		return nil
	}
	if m.reloadHeld() {
		return nil
	}
	m.changed = false
	return m.reload()
}

func (m Model) reloadHeld() bool {
	return m.view != reviewView || m.blocked || m.edit != editIdle || m.review.Holding()
}

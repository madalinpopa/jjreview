package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/madalinpopa/jjreview/internal/tui/tab"
)

func (m *Model) reviewKey(msg tea.KeyPressMsg) tea.Cmd {
	m.status = ""
	armed := m.armed
	m.armed = ""
	if !m.review.Searching() {
		if m.dismissKey(msg) {
			return nil
		}
		if cmd, ok := m.globalKey(msg, armed); ok {
			m.review.CancelRange()
			return cmd
		}
	}
	cmd, eff := m.review.Key(msg, m.reviewEnv())
	switch {
	case eff.WorkingCopy:
		if m.canLoad() {
			return m.loadRevision(workingCopyStep, "@")
		}
	case eff.Reload:
		if m.canReload() {
			return m.reload()
		}
	case eff.Edit:
		if path, ok := m.editablePath(); ok {
			return m.startEdit(path)
		}
	default:
		return m.applyReview(cmd, eff)
	}
	return nil
}

func (m *Model) confirmQuit(armed string) bool {
	total := 0
	for _, n := range m.review.PickedByChange() {
		total += n
	}
	quit := m.keys.quit.Help().Key
	if total == 0 || armed == quit {
		return true
	}
	m.armed = quit
	m.status = tab.DropPrompt(quit, total)
	if others := total - m.review.Picked(); others > 0 {
		m.status += fmt.Sprintf(" (%d in other changes)", others)
	} else {
		m.status += m.review.LineNote()
	}
	return false
}

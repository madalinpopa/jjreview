package tui

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/madalinpopa/jjreview/internal/jj"
	"github.com/madalinpopa/jjreview/internal/tui/ui"
)

const (
	soleWorkspaceStatus = "only one workspace"
	pickerChrome        = 6
)

type workspacePicker struct {
	list   []jj.Workspace
	cursor int
}

type workspacesMsg struct {
	list []jj.Workspace
	err  error
	pick bool
}

type workspaceMsg struct {
	src    Source
	name   string
	loaded loadedMsg
}

type WatchedMsg struct {
	Files      error
	Operations error
}

func (m Model) WithWorkspaces(open func(root string) Source, watch func(root string) WatchedMsg) Model {
	m.open, m.watch = open, watch
	return m
}

func (m *Model) updateWorkspaces(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case workspacesMsg:
		m.applyWorkspaces(msg)
	case workspaceMsg:
		return m.applyWorkspace(msg)
	case WatchedMsg:
		m.applyWatched(msg)
	}
	return nil
}

func (m *Model) applyWatched(msg WatchedMsg) {
	m.pollOps = msg.Operations != nil
	var failed []string
	if msg.Files != nil {
		failed = append(failed, "not watching files: "+msg.Files.Error())
	}
	if msg.Operations != nil {
		failed = append(failed, "not watching jj operations, checking when the terminal gains focus: "+msg.Operations.Error())
	}
	if len(failed) > 0 {
		m.status = joinStatus(failed...)
	}
}

func (m *Model) listWorkspaces(pick bool) tea.Cmd {
	ctx, src := m.ctx, m.src
	return func() tea.Msg {
		list, err := src.Workspaces(ctx)
		return workspacesMsg{list: list, err: err, pick: pick}
	}
}

func (m *Model) applyWorkspaces(msg workspacesMsg) {
	if msg.err != nil {
		if msg.pick {
			m.status = msg.err.Error()
		}
		return
	}
	m.workspaces = msg.list
	if !msg.pick {
		return
	}
	if len(msg.list) < 2 {
		m.status = soleWorkspaceStatus
		return
	}
	m.picker = &workspacePicker{list: msg.list, cursor: max(slices.IndexFunc(msg.list, isCurrent), 0)}
}

func isCurrent(w jj.Workspace) bool {
	return w.Current
}

func (m Model) workspaceName() string {
	if len(m.workspaces) < 2 {
		return ""
	}
	if i := slices.IndexFunc(m.workspaces, isCurrent); i >= 0 {
		return m.workspaces[i].Name
	}
	return ""
}

func (m *Model) pickerKey(msg tea.KeyPressMsg) tea.Cmd {
	p := m.picker
	switch {
	case key.Matches(msg, m.keys.scrollDown):
		p.cursor = min(p.cursor+1, len(p.list)-1)
	case key.Matches(msg, m.keys.scrollUp):
		p.cursor = max(p.cursor-1, 0)
	case key.Matches(msg, m.keys.open):
		m.picker = nil
		w := p.list[p.cursor]
		switch {
		case w.Current:
		case w.Root == "":
			m.status = "workspace " + w.Name + " has no recorded root"
		case m.canLoad():
			return m.switchWorkspace(w)
		}
	case key.Matches(msg, m.keys.closePicker):
		m.picker = nil
	}
	return nil
}

func (m *Model) switchWorkspace(w jj.Workspace) tea.Cmd {
	m.reloading = true
	ctx, src := m.ctx, m.open(w.Root)
	return func() tea.Msg {
		return workspaceMsg{src: src, name: w.Name, loaded: fetch(ctx, src, "@")}
	}
}

func (m *Model) applyWorkspace(msg workspaceMsg) tea.Cmd {
	if err := msg.loaded.err; err != nil {
		m.reloading = false
		m.status = "switch to workspace " + msg.name + ": " + err.Error()
		return nil
	}
	m.src = msg.src
	m.workspaces = slices.Clone(m.workspaces)
	for i := range m.workspaces {
		m.workspaces[i].Current = m.workspaces[i].Name == msg.name
	}
	m.review.SetSource(msg.src)
	m.log.SetSource(msg.src)
	m.bookmarks.SetSource(msg.src)
	m.operations.SetSource(msg.src)
	m.rev = "@"
	m.target, m.targetHead = "", ""
	m.blocked, m.outdated, m.changed = false, false, false
	m.armed = ""
	m.view = reviewView
	m.review.ChangesOnly(m.reviewEnv())
	cmd := m.applyLoad(msg.loaded)
	return tea.Batch(cmd, m.invalidate(), m.listWorkspaces(false), m.watchRoot(msg.loaded.root))
}

func (m *Model) watchRoot(root string) tea.Cmd {
	watch := m.watch
	if watch == nil {
		return nil
	}
	return func() tea.Msg {
		return watch(root)
	}
}

func (m Model) pickerView() string {
	p, pk := m.pal, m.picker
	width := m.modalWidth() - 4
	nameWidth := 0
	for _, w := range pk.list {
		nameWidth = max(nameWidth, lipgloss.Width(w.Name))
	}
	rows := max(m.height-pickerChrome, 1)
	top := max(pk.cursor-rows+1, 0)
	lines := []string{ui.Paint(width, p.Card, []ui.Seg{ui.Span(ui.Fg(p.Title).Bold(true), "Workspaces")}, nil), ui.Blank(width, p.Card)}
	for i, w := range pk.list[top:min(top+rows, len(pk.list))] {
		bg := p.Card
		if top+i == pk.cursor {
			bg = p.CursorBg
		}
		marker := " "
		if w.Current {
			marker = "●"
		}
		segs := []ui.Seg{
			ui.Span(ui.Fg(p.Key).Background(bg), marker+" "),
			ui.Span(ui.Fg(p.Strong).Background(bg).Bold(true), w.Name+strings.Repeat(" ", nameWidth-lipgloss.Width(w.Name))+"  "),
			ui.Span(ui.Fg(p.Muted).Background(bg), ui.ShortID(w.ChangeID)+"  "),
			ui.Description(p, w.Description, false),
		}
		segs[3].Style = segs[3].Style.Background(bg)
		lines = append(lines, ui.Paint(width, bg, segs, nil))
	}
	footer := strings.Join([]string{
		strings.Join(ui.Hint("", m.keys.scrollDown, m.keys.scrollUp).Keys, " ") + " move",
		m.keys.open.Help().Key + " switch",
		m.keys.closePicker.Help().Key + " close",
	}, " · ")
	lines = append(lines, ui.Blank(width, p.Card), ui.Paint(width, p.Card, []ui.Seg{ui.Span(ui.Fg(p.Muted), footer)}, nil))
	return ui.ModalBox(p, lines)
}

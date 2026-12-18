package review

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/madalinpopa/jjreview/internal/diff"
	"github.com/madalinpopa/jjreview/internal/jj"
	"github.com/madalinpopa/jjreview/internal/llm"
	"github.com/madalinpopa/jjreview/internal/theme"
	"github.com/madalinpopa/jjreview/internal/tui/tab"
	"github.com/madalinpopa/jjreview/internal/tui/ui"
)

type Source interface {
	FileContent(ctx context.Context, rev, path string) (string, error)
	Split(ctx context.Context, changeID, commitID, message string, files []jj.SplitFile) (selected, rest jj.Change, err error)
}

type Env struct {
	tab.Env
	Change    jj.Change
	Loaded    bool
	Err       error
	Reloading bool
	Outdated  bool
	Blocked   bool
}

type Effect struct {
	Status      string
	WorkingCopy bool
	Reload      bool
	Edit        bool
	Committed   *Committed
	Copied      *Copied
}

type Copied struct {
	Path  string
	Lines int
}

type Committed struct {
	Selected   jj.Change
	Rest       jj.Change
	Incomplete bool
}

type anchor struct {
	at  int
	row row
}

type reviewState struct {
	change    jj.Change
	files     []diff.File
	reviews   []fileReview
	path      string
	cursor    *anchor
	dir       string
	collapsed map[string]bool
}

type contentKey struct {
	rev  string
	path string
}

type contentMsg struct {
	key     contentKey
	content string
	err     error
}

type Model struct {
	ctx         context.Context
	src         Source
	gen         llm.Provider
	keys        keyMap
	files       []diff.File
	reviews     []fileReview
	contents    map[contentKey]string
	contentErrs map[contentKey]error
	highlights  map[highlightKey]fileHighlight
	fileIdx     int
	cursor      int
	keep        *anchor
	change      jj.Change
	remembered  map[string]reviewState
	ranging     bool
	copying     bool
	anchor      int
	diffTop     int
	diffLeft    int
	overflow    int
	listTop     int
	treeWidth   int
	collapsed   map[string]bool
	dir         string
	full        bool
	zoomed      bool
	filesFocus  bool
	modal       *commitModal
	genSeq      int
	queryKeys   queryKeyMap
	query       textinput.Model
	searching   bool
	needle      string
	hit         *hit
}

func New(ctx context.Context, src Source, gen llm.Provider) Model {
	m := Model{
		ctx:         ctx,
		src:         src,
		gen:         gen,
		keys:        newKeyMap(),
		queryKeys:   newQueryKeyMap(),
		query:       ui.NewSearchInput(),
		contents:    map[contentKey]string{},
		contentErrs: map[contentKey]error{},
		highlights:  map[highlightKey]fileHighlight{},
		collapsed:   map[string]bool{},
		remembered:  map[string]reviewState{},
	}
	m.treeWidth = m.measureTree(theme.Default())
	return m
}

func (m *Model) Load(files []diff.File, env Env) (tea.Cmd, string) {
	prev := m.leave(env)
	m.change = env.Change
	m.ranging = false
	m.diffLeft = 0
	m.hit = nil
	m.files = slices.Clone(files)
	slices.SortStableFunc(m.files, compareTree)
	m.reviews = make([]fileReview, len(m.files))
	for i, f := range m.files {
		m.reviews[i] = newReview(f)
	}
	lost := m.carry(prev)
	m.treeWidth = m.measureTree(env.Theme)
	m.fileIdx = m.fileNear(prev.path)
	m.dir, m.collapsed = prev.dir, prev.collapsed
	if !m.hasDir(m.dir) {
		m.dir = ""
		m.reveal()
	}
	clear(m.contents)
	clear(m.contentErrs)
	clear(m.highlights)
	m.keep = nil
	if file, ok := m.currentFile(); ok && file.Path() == prev.path {
		m.keep = prev.cursor
	}
	m.restoreCursor(env)
	return m.requestContent(env), lost.String()
}

func (m *Model) leave(env Env) reviewState {
	file, _ := m.currentFile()
	current := reviewState{
		change:    m.change,
		files:     m.files,
		reviews:   m.reviews,
		path:      file.Path(),
		cursor:    m.anchored(env),
		dir:       m.dir,
		collapsed: m.collapsed,
	}
	if env.Change.ChangeID == m.change.ChangeID {
		return current
	}
	if m.change.ChangeID != "" {
		m.remembered[m.change.ChangeID] = current
	}
	prev, ok := m.remembered[env.Change.ChangeID]
	if !ok {
		return reviewState{collapsed: map[string]bool{}}
	}
	delete(m.remembered, env.Change.ChangeID)
	return prev
}

func (m Model) fileNear(path string) int {
	if path == "" {
		return 0
	}
	i := slices.IndexFunc(m.files, func(f diff.File) bool { return treeKey(f.Path()) >= treeKey(path) })
	if i < 0 {
		return max(len(m.files)-1, 0)
	}
	return i
}

func (m *Model) carry(prev reviewState) lostPicks {
	sameParent := slices.Equal(m.change.Parents, prev.change.Parents)
	var lost lostPicks
	for j, p := range prev.files {
		i := slices.IndexFunc(m.files, func(f diff.File) bool { return f.Path() == p.Path() })
		if i < 0 {
			picked, _ := prev.reviews[j].pickedLines()
			lost.add(p, picked)
			continue
		}
		m.reviews[i].keepView(m.files[i], p, prev.reviews[j])
		lost.add(p, m.reviews[i].carryPicks(m.files[i], p, prev.reviews[j], sameParent))
	}
	return lost
}

func (m *Model) restoreCursor(env Env) {
	rows := m.rows(env)
	m.cursor = firstRow(rows)
	if _, pending := m.uncached(env); pending {
		return
	}
	if m.keep != nil {
		m.cursor = m.keep.find(rows)
	}
	m.keep = nil
}

func (m Model) anchored(env Env) *anchor {
	if m.keep != nil {
		return m.keep
	}
	env.Change = m.change
	rows := m.rows(env)
	if m.cursor < 0 || m.cursor >= len(rows) {
		return nil
	}
	return &anchor{at: m.cursor, row: rows[m.cursor]}
}

func (a anchor) find(rows []row) int {
	best, distance := -1, 0
	for i, r := range rows {
		if a.row.kind != rowLine || r.kind != rowLine || r.line.Text != a.row.line.Text {
			continue
		}
		if (r.line.Kind == diff.LineRemoved) != (a.row.line.Kind == diff.LineRemoved) {
			continue
		}
		if d := lineDistance(r.line, a.row.line); best < 0 || d < distance {
			best, distance = i, d
		}
	}
	switch {
	case best >= 0:
		return best
	case a.at < len(rows) && rows[a.at].kind != rowGap:
		return a.at
	}
	return firstRow(rows)
}

func lineDistance(a, b diff.Line) int {
	d := a.NewNo - b.NewNo
	if a.Kind == diff.LineRemoved {
		d = a.OldNo - b.OldNo
	}
	return max(d, -d)
}

func (m *Model) SetSource(src Source) {
	m.src = src
}

func (m *Model) ChangesOnly(env Env) {
	m.zoomed = false
	if !m.full {
		return
	}
	keep := m.anchored(env)
	m.full = false
	m.keep = nil
	if keep != nil {
		m.cursor = keep.find(m.rows(env))
	}
}

func (m *Model) Forget(changeID string, env Env) {
	delete(m.remembered, changeID)
	if changeID == m.change.ChangeID {
		m.unpick(env)
	}
}

func (m *Model) unpick(env Env) {
	before := m.rows(env)
	for _, r := range m.reviews {
		for k := range r.lines {
			r.setUnit(k, lineOpen)
		}
	}
	m.followRows(env, before)
}

func (m *Model) Repaint(old, pal theme.Theme) {
	if !sameColors(highlightColors(old), highlightColors(pal)) {
		clear(m.highlights)
	}
	if m.modal != nil {
		m.modal.input.SetStyles(inputStyles(pal))
	}
}

func (m *Model) Update(msg tea.Msg, env Env) (tea.Cmd, Effect, bool) {
	switch msg := msg.(type) {
	case contentMsg:
		m.applyContent(env, msg)
	case generatedMsg:
		m.applyGenerated(msg)
	case committedMsg:
		return nil, m.applyCommitted(env, msg), true
	default:
		return nil, Effect{}, false
	}
	return nil, Effect{}, true
}

func (m *Model) Sync(env Env) {
	m.resizeModal(env)
	m.resizeQuery(env)
	m.ensureHighlight(env)
}

func (m *Model) KeepVisible(env Env) {
	m.diffTop = ui.ScrollTop(m.diffTop, m.cursor, m.diffHeight(env), len(m.rows(env)))
	m.listTop = ui.ScrollTop(m.listTop, m.currentTreeRow(), env.ListHeight, len(m.treeRows()))
	m.overflow = m.maxLeft(env)
}

func (m Model) CurrentFile() (diff.File, bool) {
	return m.currentFile()
}

func (m Model) Cursor() int {
	return m.cursor
}

func (m Model) FilesFocused() bool {
	return m.filesFocus
}

func (m Model) FullFile() bool {
	return m.full
}

func (m Model) ModalOpen() bool {
	return m.modal != nil
}

func (m Model) Message() string {
	if m.modal == nil {
		return ""
	}
	return m.modal.input.Value()
}

func (m Model) Picked() int {
	return pickedUnits(m.picks())
}

func (m Model) PickedByChange() map[string]int {
	out := map[string]int{}
	for id, st := range m.remembered {
		if n := pickedUnits(picksOf(st.reviews)); n > 0 {
			out[id] = n
		}
	}
	if n := m.Picked(); n > 0 {
		out[m.change.ChangeID] = n
	}
	return out
}

func (m Model) LineNote() string {
	return m.lineNote()
}

func (m Model) Holding() bool {
	return m.ranging || m.searching || m.modal != nil
}

func (m *Model) CancelRange() {
	m.ranging = false
}

func (m *Model) applyContent(env Env, msg contentMsg) {
	if msg.err != nil {
		m.contentErrs[msg.key] = msg.err
		if file, ok := m.currentFile(); ok && contentKeyOf(env, file) == msg.key {
			m.cursor = 0
		}
		return
	}
	delete(m.contentErrs, msg.key)
	m.contents[msg.key] = msg.content
	maps.DeleteFunc(m.highlights, func(k highlightKey, _ fileHighlight) bool { return k.full })
	if file, ok := m.currentFile(); ok && m.full && contentKeyOf(env, file) == msg.key {
		m.restoreCursor(env)
	}
}

func (m Model) currentFile() (diff.File, bool) {
	if m.fileIdx < 0 || m.fileIdx >= len(m.files) {
		return diff.File{}, false
	}
	return m.files[m.fileIdx], true
}

func (m Model) currentReview() fileReview {
	return m.reviews[m.fileIdx]
}

func contentKeyOf(env Env, f diff.File) contentKey {
	return contentKey{rev: env.Change.CommitID, path: f.Path()}
}

func (m Model) requestContent(env Env) tea.Cmd {
	key, ok := m.uncached(env)
	if !ok {
		return nil
	}
	return loadContent(m.ctx, m.src, key)
}

func (m Model) uncached(env Env) (contentKey, bool) {
	file, ok := m.currentFile()
	if !m.full || !ok || file.Status == diff.StatusDeleted || wholeOnly(file) {
		return contentKey{}, false
	}
	key := contentKeyOf(env, file)
	_, cached := m.contents[key]
	return key, !cached
}

func loadContent(ctx context.Context, src Source, key contentKey) tea.Cmd {
	return func() tea.Msg {
		content, err := src.FileContent(ctx, key.rev, key.path)
		if err != nil {
			err = fmt.Errorf("read %s: %w", key.path, err)
		}
		return contentMsg{key: key, content: content, err: err}
	}
}

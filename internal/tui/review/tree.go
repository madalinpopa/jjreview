package review

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/madalinpopa/jjreview/internal/diff"
)

type treeRow struct {
	dir   bool
	depth int
	name  string
	path  string
	count int
	file  int
}

func treeKey(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		if i < len(parts)-1 {
			parts[i] = "0" + p
		} else {
			parts[i] = "1" + p
		}
	}
	return strings.Join(parts, "/")
}

func compareTree(a, b diff.File) int {
	return strings.Compare(treeKey(a.Path()), treeKey(b.Path()))
}

func (m Model) treeRows() []treeRow {
	var rows []treeRow
	hidden := ""
	for _, r := range m.allTreeRows() {
		path := r.path
		if !r.dir {
			path = m.files[r.file].Path()
		}
		if hidden != "" && strings.HasPrefix(path, hidden) {
			continue
		}
		hidden = ""
		if r.dir && m.collapsed[r.path] {
			hidden = r.path
		}
		rows = append(rows, r)
	}
	return rows
}

func (m Model) allTreeRows() []treeRow {
	var rows []treeRow
	var prev []string
	for i, f := range m.files {
		parts := strings.Split(f.Path(), "/")
		dirs := parts[:len(parts)-1]
		common := commonPrefix(prev, dirs)
		for d := common; d < len(dirs); d++ {
			prefix := strings.Join(dirs[:d+1], "/") + "/"
			rows = append(rows, treeRow{dir: true, depth: d, name: dirs[d] + "/", path: prefix, count: m.countUnder(prefix), file: -1})
		}
		rows = append(rows, treeRow{depth: len(dirs), name: parts[len(parts)-1], file: i})
		prev = dirs
	}
	return rows
}

func commonPrefix(a, b []string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

func (m Model) countUnder(prefix string) int {
	n := 0
	for _, f := range m.files {
		if strings.HasPrefix(f.Path(), prefix) {
			n++
		}
	}
	return n
}

func (m Model) currentTreeRow() int {
	for i, r := range m.treeRows() {
		if m.dir != "" && r.dir && r.path == m.dir || m.dir == "" && !r.dir && r.file == m.fileIdx {
			return i
		}
	}
	return 0
}

func (m *Model) moveTree(env Env, delta int) tea.Cmd {
	rows := m.treeRows()
	if len(rows) == 0 {
		return nil
	}
	r := rows[min(max(m.currentTreeRow()+delta, 0), len(rows)-1)]
	if r.dir {
		m.dir = r.path
		m.ranging = false
		return nil
	}
	m.dir = ""
	return m.moveFile(env, r.file-m.fileIdx)
}

func (m *Model) jumpFile(env Env, delta int) tea.Cmd {
	if m.dir == "" {
		return m.moveFile(env, delta)
	}
	rows := m.allTreeRows()
	for i := slices.IndexFunc(rows, func(r treeRow) bool { return r.dir && r.path == m.dir }); i >= 0 && i < len(rows); i += delta {
		if !rows[i].dir {
			m.dir = ""
			cmd := m.moveFile(env, rows[i].file-m.fileIdx)
			m.reveal()
			return cmd
		}
	}
	return nil
}

func (m *Model) toggleDir() {
	if m.collapsed[m.dir] {
		delete(m.collapsed, m.dir)
		return
	}
	m.collapsed[m.dir] = true
}

func (m *Model) reveal() {
	file, ok := m.currentFile()
	if !ok {
		return
	}
	parts := strings.Split(file.Path(), "/")
	for i := 1; i < len(parts); i++ {
		delete(m.collapsed, strings.Join(parts[:i], "/")+"/")
	}
}

func (m Model) hasDir(prefix string) bool {
	return prefix != "" && slices.ContainsFunc(m.files, func(f diff.File) bool { return strings.HasPrefix(f.Path(), prefix) })
}

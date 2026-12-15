package switcher

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"cmdtab/internal/windows"
)

// searchMemory remembers which window the user switched to after typing a
// query, so that the same query puts it first next time, as Contexts does.
// Windows are remembered by app and title, which outlive window IDs.
type searchMemory struct {
	mu     sync.Mutex
	saving sync.Mutex      // one save at a time, each of the latest state
	path   string          // where it is saved, "" for nowhere
	Picks  map[string]pick `json:"picks"`
	Order  []string        `json:"order"` // the queries, oldest first
}

// pick is a window remembered for a query.
type pick struct {
	App   string `json:"app"` // bundle ID, or name
	Title string `json:"title"`
}

// maxPicks is how many queries are remembered.
const maxPicks = 200

func pickOf(w windows.Window) pick {
	app := w.BundleID
	if app == "" {
		app = w.AppName
	}
	return pick{App: app, Title: w.Title}
}

func normQuery(q string) string { return strings.ToLower(strings.TrimSpace(q)) }

// loadSearchMemory reads the memory saved at path; a missing or broken
// file gives an empty one.
func loadSearchMemory(path string) *searchMemory {
	m := &searchMemory{path: path, Picks: map[string]pick{}}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, m)
		if m.Picks == nil {
			m.Picks = map[string]pick{}
		}
		m.path = path
	}
	return m
}

// remember notes that the user switched to w after typing q.
func (m *searchMemory) remember(q string, w windows.Window) {
	q = normQuery(q)
	if q == "" || w.Windowless && w.AppName == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Picks == nil {
		m.Picks = map[string]pick{}
	}
	for i, o := range m.Order {
		if o == q {
			m.Order = append(m.Order[:i], m.Order[i+1:]...)
			break
		}
	}
	m.Order = append(m.Order, q)
	m.Picks[q] = pickOf(w)
	for len(m.Order) > maxPicks {
		delete(m.Picks, m.Order[0])
		m.Order = m.Order[1:]
	}
	if m.path != "" {
		go m.save()
	}
}

// save writes the memory as it is now to its file.
func (m *searchMemory) save() {
	m.saving.Lock()
	defer m.saving.Unlock()
	m.mu.Lock()
	b, err := json.Marshal(m)
	m.mu.Unlock()
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(m.path), 0o755)
	tmp := m.path + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, m.path)
	}
}

// promote moves the window remembered for q to the front of ws, the same
// window if it is there, else another of the same app; ws stays as it is
// otherwise.
func (m *searchMemory) promote(q string, ws []windows.Window) []windows.Window {
	m.mu.Lock()
	p, ok := m.Picks[normQuery(q)]
	m.mu.Unlock()
	if !ok || len(ws) < 2 {
		return ws
	}
	best := -1
	for i, w := range ws {
		if pw := pickOf(w); pw.App == p.App {
			if pw.Title == p.Title {
				best = i
				break
			}
			if best < 0 {
				best = i
			}
		}
	}
	if best <= 0 {
		return ws
	}
	out := make([]windows.Window, 0, len(ws))
	out = append(out, ws[best])
	out = append(out, ws[:best]...)
	return append(out, ws[best+1:]...)
}

// minimizedLast moves the minimized windows and those of hidden apps after
// the others, keeping the order of each.
func minimizedLast(ws []windows.Window) []windows.Window {
	out := make([]windows.Window, 0, len(ws))
	for _, w := range ws {
		if !w.Minimized && !w.AppHidden {
			out = append(out, w)
		}
	}
	for _, w := range ws {
		if w.Minimized || w.AppHidden {
			out = append(out, w)
		}
	}
	return out
}

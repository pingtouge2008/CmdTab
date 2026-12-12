package windows

import "sync"

// MRU remembers the order in which windows were last focused.
type MRU struct {
	mu  sync.Mutex
	ids []uint32 // most recent first
}

const mruMax = 256

// Touch records that window id has just been focused.
func (m *MRU) Touch(id uint32) {
	if id == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.ids) > 0 && m.ids[0] == id {
		return
	}
	for i, v := range m.ids {
		if v == id {
			copy(m.ids[1:i+1], m.ids[:i])
			m.ids[0] = id
			return
		}
	}
	m.ids = append([]uint32{id}, m.ids...)
	if len(m.ids) > mruMax {
		m.ids = m.ids[:mruMax]
	}
}

// Ranker returns a snapshot rank function: 0 for the most recent window,
// -1 for windows never touched.
func (m *MRU) Ranker() func(id uint32) int {
	m.mu.Lock()
	idx := make(map[uint32]int, len(m.ids))
	for i, v := range m.ids {
		idx[v] = i
	}
	m.mu.Unlock()
	return func(id uint32) int {
		if i, ok := idx[id]; ok {
			return i
		}
		return -1
	}
}

// Retain forgets the windows not in alive.
func (m *MRU) Retain(alive map[uint32]bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := m.ids[:0]
	for _, v := range m.ids {
		if alive[v] {
			out = append(out, v)
		}
	}
	m.ids = out
}

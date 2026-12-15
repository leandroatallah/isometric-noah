package gameitems

import "sync"

// Materials counts the raw materials Noah harvested in the current phase.
// Resource items add to it when they are cleared; later stories read it for the
// Ark construction display. One counter is shared by every resource node of a
// scene, so the nodes stay independent of the HUD.
type Materials struct {
	mu    sync.Mutex
	wood  int
	stone int
}

// NewMaterials returns an empty materials counter.
func NewMaterials() *Materials {
	return &Materials{}
}

// AddWood adds n wood to the counter. Values that are not positive are ignored.
func (m *Materials) AddWood(n int) {
	if m == nil || n <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.wood += n
}

// Wood returns the wood collected so far.
func (m *Materials) Wood() int {
	if m == nil {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.wood
}

// AddStone adds n stone to the counter. Values that are not positive are ignored.
func (m *Materials) AddStone(n int) {
	if m == nil || n <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stone += n
}

// Stone returns the stone collected so far.
func (m *Materials) Stone() int {
	if m == nil {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stone
}

package gameitems

import "sync"

// Materials counts the raw materials Noah harvested in the current phase.
// Resource items add to it when they are cleared; the Ark deposits from it.
// One counter is shared by every resource node of a scene, so the nodes stay
// independent of the HUD.
//
// A Materials counter can also enforce a per-resource collection cap. The Ark
// sets the cap to the remaining requirement so resource nodes stop collecting
// once enough material is held for the Ark.
type Materials struct {
	mu    sync.Mutex
	wood  int
	stone int

	woodLimited  bool
	woodLimit    int
	stoneLimited bool
	stoneLimit   int
}

// NewMaterials returns an empty, uncapped materials counter.
func NewMaterials() *Materials {
	return &Materials{}
}

// Reset empties the counter and removes its caps.
func (m *Materials) Reset() {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.wood, m.stone = 0, 0
	m.woodLimited, m.woodLimit = false, 0
	m.stoneLimited, m.stoneLimit = false, 0
}

// SetLimits sets per-resource collection caps. A negative limit leaves that
// resource uncapped. Existing counts are never reduced by lowering a cap; the
// cap only blocks future additions.
func (m *Materials) SetLimits(wood, stone int) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if wood < 0 {
		m.woodLimited = false
		m.woodLimit = 0
	} else {
		m.woodLimited = true
		m.woodLimit = wood
	}
	if stone < 0 {
		m.stoneLimited = false
		m.stoneLimit = 0
	} else {
		m.stoneLimited = true
		m.stoneLimit = stone
	}
}

// AddWood adds up to n wood to the counter, respecting the wood cap. It
// returns how much was actually added. Values that are not positive are
// ignored.
func (m *Materials) AddWood(n int) int {
	if m == nil || n <= 0 {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.woodLimited {
		remaining := m.woodLimit - m.wood
		if remaining <= 0 {
			return 0
		}
		if n > remaining {
			n = remaining
		}
	}
	m.wood += n
	return n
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

// WoodLimit returns the collection cap and whether one is active.
func (m *Materials) WoodLimit() (int, bool) {
	if m == nil {
		return 0, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.woodLimit, m.woodLimited
}

// WoodFull reports whether the wood collection cap has been reached. It is
// false when wood is uncapped.
func (m *Materials) WoodFull() bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.woodLimited && m.wood >= m.woodLimit
}

// CanCollectWood reports whether more wood may be collected.
func (m *Materials) CanCollectWood() bool {
	return !m.WoodFull()
}

// AddStone adds up to n stone to the counter, respecting the stone cap. It
// returns how much was actually added. Values that are not positive are
// ignored.
func (m *Materials) AddStone(n int) int {
	if m == nil || n <= 0 {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stoneLimited {
		remaining := m.stoneLimit - m.stone
		if remaining <= 0 {
			return 0
		}
		if n > remaining {
			n = remaining
		}
	}
	m.stone += n
	return n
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

// StoneLimit returns the collection cap and whether one is active.
func (m *Materials) StoneLimit() (int, bool) {
	if m == nil {
		return 0, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stoneLimit, m.stoneLimited
}

// StoneFull reports whether the stone collection cap has been reached. It is
// false when stone is uncapped.
func (m *Materials) StoneFull() bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stoneLimited && m.stone >= m.stoneLimit
}

// CanCollectStone reports whether more stone may be collected.
func (m *Materials) CanCollectStone() bool {
	return !m.StoneFull()
}

// Spend atomically deducts wood and stone when both are available. Negative
// amounts or a nil receiver are rejected without mutation.
func (m *Materials) Spend(wood, stone int) bool {
	if m == nil || wood < 0 || stone < 0 {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if wood > m.wood || stone > m.stone {
		return false
	}
	m.wood -= wood
	m.stone -= stone
	return true
}

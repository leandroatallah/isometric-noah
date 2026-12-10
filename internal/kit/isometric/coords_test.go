package isometric_test

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func TestDefaultIsoConfig(t *testing.T) {
	cfg := isometric.DefaultIsoConfig()
	if cfg.TileW != 64 {
		t.Errorf("TileW: want 64, got %d", cfg.TileW)
	}
	if cfg.TileH != 32 {
		t.Errorf("TileH: want 32, got %d", cfg.TileH)
	}
	if cfg.OriginX != 0 {
		t.Errorf("OriginX: want 0, got %d", cfg.OriginX)
	}
	if cfg.OriginY != 0 {
		t.Errorf("OriginY: want 0, got %d", cfg.OriginY)
	}
}

func TestWorldToScreen(t *testing.T) {
	cfg := isometric.DefaultIsoConfig()

	tests := []struct {
		name             string
		wx, wy, altitude int
		wantSX, wantSY   int
	}{
		{
			name: "origin maps to screen origin",
			wx:   0, wy: 0, altitude: 0,
			wantSX: 0, wantSY: 0,
		},
		{
			name: "positive wx shifts right and down",
			wx:   2, wy: 0, altitude: 0,
			wantSX: 4, wantSY: 1, // (2-0)*2=4, (2+0)/2=1
		},
		{
			name: "positive wy shifts left and down",
			wx:   0, wy: 2, altitude: 0,
			wantSX: -4, wantSY: 1, // (0-2)*2=-4, (0+2)/2=1
		},
		{
			name: "diagonal wx==wy cancels sx",
			wx:   4, wy: 4, altitude: 0,
			wantSX: 0, wantSY: 4, // (4-4)*2=0, (4+4)/2=4
		},
		{
			name: "larger values",
			wx:   10, wy: 6, altitude: 0,
			wantSX: 8, wantSY: 8, // (10-6)*2=8, (10+6)/2=8
		},
		{
			name: "altitude shifts sy down (negative on screen)",
			wx:   4, wy: 4, altitude: 3,
			wantSX: 0, wantSY: 1, // sy = 4 - 3 = 1
		},
		{
			name: "altitude does not affect sx",
			wx:   2, wy: 0, altitude: 10,
			wantSX: 4, wantSY: -9, // sx=4 unchanged, sy=1-10=-9
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sx, sy := cfg.WorldToScreen(tc.wx, tc.wy, tc.altitude)
			if sx != tc.wantSX || sy != tc.wantSY {
				t.Errorf("WorldToScreen(%d,%d,alt=%d) = (%d,%d), want (%d,%d)",
					tc.wx, tc.wy, tc.altitude, sx, sy, tc.wantSX, tc.wantSY)
			}
		})
	}
}

func TestWorldToScreen_CustomOrigin(t *testing.T) {
	cfg := isometric.IsoConfig{TileW: 64, TileH: 32, OriginX: 100, OriginY: 50}
	sx, sy := cfg.WorldToScreen(0, 0, 0)
	if sx != 100 || sy != 50 {
		t.Errorf("custom origin: want (100,50), got (%d,%d)", sx, sy)
	}
}

func TestScreenToWorld_RoundTrip(t *testing.T) {
	cfg := isometric.DefaultIsoConfig()

	// Round-trip holds for even world coords (integer arithmetic constraint).
	// For 64×32 tiles: halfW/halfH = 2, so wx-wy must be even, and wx+wy must be even.
	// This holds when both wx and wy are even.
	tests := []struct{ wx, wy int }{
		{0, 0},
		{2, 0},
		{0, 2},
		{4, 2},
		{-2, 0},
		{0, -4},
		{10, 6},
		{-4, -4},
	}

	for _, tc := range tests {
		sx, sy := cfg.WorldToScreen(tc.wx, tc.wy, 0)
		rx, ry := cfg.ScreenToWorld(sx, sy)
		if rx != tc.wx || ry != tc.wy {
			t.Errorf("round-trip (%d,%d): WorldToScreen→(%d,%d)→ScreenToWorld→(%d,%d)",
				tc.wx, tc.wy, sx, sy, rx, ry)
		}
	}
}

func TestScreenToWorld_DirectValues(t *testing.T) {
	cfg := isometric.DefaultIsoConfig()

	tests := []struct {
		name   string
		sx, sy int
		wantWX int
		wantWY int
	}{
		{name: "screen origin → world origin", sx: 0, sy: 0, wantWX: 0, wantWY: 0},
		{name: "right on screen → positive wx", sx: 4, sy: 1, wantWX: 2, wantWY: 0},
		{name: "left on screen → positive wy", sx: -4, sy: 1, wantWX: 0, wantWY: 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			wx, wy := cfg.ScreenToWorld(tc.sx, tc.sy)
			if wx != tc.wantWX || wy != tc.wantWY {
				t.Errorf("ScreenToWorld(%d,%d) = (%d,%d), want (%d,%d)",
					tc.sx, tc.sy, wx, wy, tc.wantWX, tc.wantWY)
			}
		})
	}
}

func TestWorldToScreen_AltitudeOnlySY(t *testing.T) {
	cfg := isometric.DefaultIsoConfig()
	wx, wy := 6, 2

	sx0, sy0 := cfg.WorldToScreen(wx, wy, 0)
	sx5, sy5 := cfg.WorldToScreen(wx, wy, 5)

	if sx0 != sx5 {
		t.Errorf("altitude should not change sx: sx(alt=0)=%d, sx(alt=5)=%d", sx0, sx5)
	}
	if sy5 != sy0-5 {
		t.Errorf("altitude=5 should shift sy by -5: sy(alt=0)=%d, sy(alt=5)=%d", sy0, sy5)
	}
}

func TestIsoDepth(t *testing.T) {
	tests := []struct {
		name   string
		wx, wy int
		want   int
	}{
		{"origin", 0, 0, 0},
		{"positive wx", 3, 0, 3},
		{"positive wy", 0, 5, 5},
		{"both positive", 3, 5, 8},
		{"negative", -1, -2, -3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isometric.IsoDepth(tc.wx, tc.wy)
			if got != tc.want {
				t.Errorf("IsoDepth(%d,%d) = %d, want %d", tc.wx, tc.wy, got, tc.want)
			}
		})
	}
}

func TestIsoDepth_Ordering(t *testing.T) {
	// Entities further in the "south-east" (higher wx+wy) should sort after entities
	// in the "north-west" — painter's algorithm requires lower depth drawn first.
	a := isometric.IsoDepth(0, 0) // top of diamond
	b := isometric.IsoDepth(1, 0) // right
	c := isometric.IsoDepth(0, 1) // left
	d := isometric.IsoDepth(1, 1) // bottom

	if a >= b {
		t.Errorf("expected IsoDepth(0,0) < IsoDepth(1,0), got %d >= %d", a, b)
	}
	if a >= c {
		t.Errorf("expected IsoDepth(0,0) < IsoDepth(0,1), got %d >= %d", a, c)
	}
	if b != c {
		t.Errorf("expected IsoDepth(1,0) == IsoDepth(0,1) (same depth tier), got %d != %d", b, c)
	}
	if d <= b {
		t.Errorf("expected IsoDepth(1,1) > IsoDepth(1,0), got %d <= %d", d, b)
	}
}

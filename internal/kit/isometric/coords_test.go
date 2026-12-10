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
			wx:   64, wy: 0, altitude: 0,
			wantSX: 32, wantSY: 16,
		},
		{
			name: "positive wy shifts left and down",
			wx:   0, wy: 32, altitude: 0,
			wantSX: -32, wantSY: 16,
		},
		{
			name: "diagonal wx==wy cancels sx",
			wx:   64, wy: 32, altitude: 0,
			wantSX: 0, wantSY: 32,
		},
		{
			name: "larger values",
			wx:   640, wy: 192, altitude: 0,
			wantSX: 128, wantSY: 256,
		},
		{
			name: "small values round to nearest pixel",
			wx:   2, wy: 0, altitude: 0,
			wantSX: 1, wantSY: 1,
		},
		{
			name: "altitude shifts sy down (negative on screen)",
			wx:   64, wy: 0, altitude: 8,
			wantSX: 32, wantSY: 8, // sy = 16 - 8 = 8
		},
		{
			name: "altitude does not affect sx",
			wx:   64, wy: 0, altitude: 10,
			wantSX: 32, wantSY: 6,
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

	// Round-trip holds exactly at world coordinates that are multiples of the
	// tile size, where the projection lands on whole screen pixels.
	tests := []struct{ wx, wy int }{
		{0, 0},
		{64, 0},
		{0, 32},
		{128, 64},
		{-64, 0},
		{0, -64},
		{640, 192},
		{-128, -128},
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
		{name: "right on screen → positive wx", sx: 32, sy: 16, wantWX: 64, wantWY: 0},
		{name: "left on screen → positive wy", sx: -32, sy: 16, wantWX: 0, wantWY: 32},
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
	wx, wy := 64, 32

	sx0, sy0 := cfg.WorldToScreen(wx, wy, 0)
	sx5, sy5 := cfg.WorldToScreen(wx, wy, 5)

	if sx0 != sx5 {
		t.Errorf("altitude should not change sx: sx(alt=0)=%d, sx(alt=5)=%d", sx0, sx5)
	}
	if sy5 != sy0-5 {
		t.Errorf("altitude=5 should shift sy by -5: sy(alt=0)=%d, sy(alt=5)=%d", sy0, sy5)
	}
}

func TestWorldToScreen_Scale(t *testing.T) {
	cfg := isometric.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	sx, sy := cfg.WorldToScreen(256, 0, 0)
	if sx != 32 || sy != 16 {
		t.Fatalf("scaled WorldToScreen = (%d,%d); want (32,16)", sx, sy)
	}
	rx, ry := cfg.ScreenToWorld(sx, sy)
	if rx != 256 || ry != 0 {
		t.Fatalf("scaled round-trip = (%d,%d); want (256,0)", rx, ry)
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

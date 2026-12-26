package gameplayer

import (
	"testing"

	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func TestNoahPlayerMountKindsAndSpeeds(t *testing.T) {
	ctx := newNoahTestContext()
	p, err := NewNoahPlayer(ctx, isometrickit.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("NewNoahPlayer: %v", err)
	}
	if got := p.MountKind(); got != "" {
		t.Errorf("fresh MountKind = %q; want empty", got)
	}

	p.SetMountKind("horse", 2.0)
	if !p.Mounted() || p.MountKind() != "horse" {
		t.Fatalf("horse mount state = mounted:%v kind:%q; want true/horse", p.Mounted(), p.MountKind())
	}
	if got := p.ScreenSpeed(); got != 2.0 {
		t.Errorf("horse mount speed = %v; want 2.0", got)
	}
	if p.Image() == nil {
		t.Error("horse mounted Image() = nil")
	}

	p.SetMountKind("horse", 0)
	if got := p.ScreenSpeed(); got != HorseMountScreenSpeed {
		t.Errorf("horse default speed = %v; want %v", got, HorseMountScreenSpeed)
	}

	p.SetMountKind("cow", 0)
	if p.MountKind() != "cow" {
		t.Errorf("cow MountKind = %q; want cow", p.MountKind())
	}
	if got := p.ScreenSpeed(); got != MountScreenSpeed {
		t.Errorf("cow default speed = %v; want %v", got, MountScreenSpeed)
	}

	p.SetMountKind("dragon", 0)
	if p.MountKind() != "cow" {
		t.Errorf("unknown mount kind = %q; want cow fallback", p.MountKind())
	}

	p.SetMounted(false)
	if p.Mounted() || p.MountKind() != "" {
		t.Errorf("after unmount mounted=%v kind=%q; want false/empty", p.Mounted(), p.MountKind())
	}
	if got := p.ScreenSpeed(); got != NoahScreenSpeed {
		t.Errorf("unmounted speed = %v; want %v", got, NoahScreenSpeed)
	}

	var nilPlayer *NoahPlayer
	nilPlayer.SetMountKind("horse", 2.0)
	if nilPlayer.MountKind() != "" {
		t.Error("nil MountKind() != empty")
	}
}

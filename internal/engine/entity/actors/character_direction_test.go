package actors_test

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/sprites"
	"github.com/hajimehoshi/ebiten/v2"
)

// directionalActor is a character whose idle state has east and south sheets.
type directionalActor struct {
	character *actors.Character
	base      *sprites.Sprite
	east      *sprites.Sprite
	south     *sprites.Sprite
}

func newDirectionalActor() *directionalActor {
	base := &sprites.Sprite{Image: ebiten.NewImage(32, 32), Loop: true}
	east := &sprites.Sprite{Image: ebiten.NewImage(32, 32), Loop: true}
	south := &sprites.Sprite{Image: ebiten.NewImage(32, 32), Loop: true}
	base.Directions = map[animation.Direction8]*sprites.Sprite{
		animation.DirectionE: east,
		animation.DirectionS: south,
	}

	c := actors.NewCharacter(nil, sprites.SpriteMap{actors.Idle: base}, bodyphysics.NewRect(0, 0, 32, 32))
	c.SetMaxHealth(3)

	return &directionalActor{character: c, base: base, east: east, south: south}
}

// drawsFlipped reports whether m mirrors the X axis.
func drawsFlipped(m ebiten.GeoM) bool {
	x0, _ := m.Apply(0, 0)
	x1, _ := m.Apply(1, 0)
	return x1 < x0
}

func TestCharacter_SpriteForState_WithoutFacing(t *testing.T) {
	a := newDirectionalActor()

	sprite, mirrored, directional := a.character.SpriteForState(actors.Idle)
	if sprite != a.base || mirrored || directional {
		t.Errorf("SpriteForState(Idle) without facing = (%p, %v, %v); want base sheet, no flip",
			sprite, mirrored, directional)
	}
}

func TestCharacter_SpriteForState_ExactFacing(t *testing.T) {
	a := newDirectionalActor()
	a.character.SetDirection(animation.DirectionS)

	sprite, mirrored, directional := a.character.SpriteForState(actors.Idle)
	if sprite != a.south || mirrored || !directional {
		t.Errorf("SpriteForState(Idle) facing S = (%p, %v, %v); want south sheet, no flip",
			sprite, mirrored, directional)
	}
}

func TestCharacter_SpriteForState_BorrowsMirrorFacing(t *testing.T) {
	a := newDirectionalActor()
	a.character.SetDirection(animation.DirectionW)

	sprite, mirrored, directional := a.character.SpriteForState(actors.Idle)
	if sprite != a.east || !mirrored || !directional {
		t.Errorf("SpriteForState(Idle) facing W = (%p, %v, %v); want east sheet mirrored",
			sprite, mirrored, directional)
	}
}

func TestCharacter_SpriteForState_FallsBackToBaseSheet(t *testing.T) {
	a := newDirectionalActor()
	a.character.SetDirection(animation.DirectionNE)

	sprite, mirrored, directional := a.character.SpriteForState(actors.Idle)
	if sprite != a.base || mirrored || directional {
		t.Errorf("SpriteForState(Idle) facing NE = (%p, %v, %v); want base sheet, no flip",
			sprite, mirrored, directional)
	}
}

func TestCharacter_Image_UsesFacingSheet(t *testing.T) {
	a := newDirectionalActor()
	a.character.SetDirection(animation.DirectionS)

	if got := a.character.Image(); got != a.south.Image {
		t.Error("Image() did not use the south sheet")
	}
}

func TestCharacter_UpdateImageOptions_MirrorsBorrowedFacing(t *testing.T) {
	a := newDirectionalActor()
	a.character.SetDirection(animation.DirectionW)
	a.character.UpdateImageOptions()

	if !drawsFlipped(a.character.ImageOptions().GeoM) {
		t.Error("facing W must draw the borrowed east sheet flipped")
	}
}

func TestCharacter_UpdateImageOptions_MirrorsBaseSheetFallbackFacingWest(t *testing.T) {
	a := newDirectionalActor()
	// Drop the east sheet, like the cow and dog assets: the base art faces
	// east and has no authored "e" key, so west falls back to the base sheet.
	a.base.Directions = map[animation.Direction8]*sprites.Sprite{
		animation.DirectionS: a.south,
	}
	a.character.SetDirection(animation.DirectionW)
	a.character.SetAcceleration(0, 0)
	a.character.UpdateImageOptions()

	if !drawsFlipped(a.character.ImageOptions().GeoM) {
		t.Error("facing W must flip the base sheet used as the fallback")
	}
}

func TestCharacter_UpdateImageOptions_DirectionalSheetIgnoresAcceleration(t *testing.T) {
	a := newDirectionalActor()
	a.character.SetDirection(animation.DirectionS)
	// Negative acceleration would flip a single-sheet character.
	a.character.SetAcceleration(-5, 0)
	a.character.UpdateImageOptions()

	if drawsFlipped(a.character.ImageOptions().GeoM) {
		t.Error("an authored facing sheet must not be flipped by acceleration")
	}
}

func TestCharacter_Update_ResolvesFacingFromResolver(t *testing.T) {
	a := newDirectionalActor()
	a.character.SetDirectionResolver(func(*actors.Character) (animation.Direction8, bool) {
		return animation.DirectionNE, true
	})

	if err := a.character.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, ok := a.character.Direction()
	if !ok || got != animation.DirectionNE {
		t.Errorf("Direction() after Update = (%v, %v); want (NE, true)", got, ok)
	}
}

func TestCharacter_Update_KeepsFacingWhenResolverDeclines(t *testing.T) {
	a := newDirectionalActor()
	a.character.SetDirection(animation.DirectionE)
	a.character.SetDirectionResolver(func(*actors.Character) (animation.Direction8, bool) {
		return animation.DirectionNE, false
	})

	if err := a.character.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, ok := a.character.Direction()
	if !ok || got != animation.DirectionE {
		t.Errorf("Direction() after Update = (%v, %v); want (E, true)", got, ok)
	}
}

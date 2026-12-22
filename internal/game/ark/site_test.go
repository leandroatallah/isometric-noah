package ark

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

func siteCollidableAt(x, y, w, h int) *bodyphysics.CollidableBody {
	b := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, w, h))
	b.SetPosition(x, y)
	return b
}

func testSiteConfig() isometrickit.IsoConfig {
	return isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
}

func testSiteLandmark() tilemap.LandmarkPoint {
	return tilemap.LandmarkPoint{
		ID: "ark", Type: "ark",
		X: 1536, Y: 256, Width: 512, Height: 256,
	}
}

func testSiteAssets() fs.FS {
	return os.DirFS(filepath.Join("..", "..", ".."))
}

func TestNewSiteFootprintSpriteVisualAndFallbackID(t *testing.T) {
	site := NewSite(testSiteLandmark(), testSiteConfig(), nil, nil, testSiteAssets())
	if site.ID() != "ark" {
		t.Errorf("ID = %q; want ark", site.ID())
	}
	if site.IsObstructive() {
		t.Error("site must be non-obstructive")
	}
	pos := site.Position()
	if pos.Min.X != 1536 || pos.Min.Y != 256 || pos.Dx() != 512 || pos.Dy() != 256 {
		t.Errorf("footprint = %v; want (1536,256,512,256)", pos)
	}
	if got := site.InteractionPrompt(); got != "Deposit 6 wood, 3 stone remaining" {
		t.Errorf("initial prompt = %q; want Deposit 6 wood, 3 stone remaining", got)
	}
	if site.VisualStage() != 0 {
		t.Errorf("VisualStage = %d; want 0", site.VisualStage())
	}
	if !site.UsesSprite() {
		t.Fatal("UsesSprite = false; want Ark sprite loaded from assets")
	}
	if site.Image() == nil || site.ImageOptions() == nil {
		t.Fatal("site must expose image and draw options")
	}
	if got := site.Image().Bounds(); got.Dx() != 72 || got.Dy() != 56 {
		t.Errorf("incomplete sprite bounds = %v; want 72x56", got)
	}
	site.UpdateImageOptions()
	if tx, ty := site.ImageOptions().GeoM.Element(0, 2), site.ImageOptions().GeoM.Element(1, 2); tx == 0 && ty == 0 {
		t.Error("UpdateImageOptions left translation at zero; want bottom-center placement")
	}

	fallback := NewSite(tilemap.LandmarkPoint{
		X: 10, Y: 20, Width: 0, Height: -1,
	}, testSiteConfig(), nil, nil)
	if fallback.ID() != "ark" {
		t.Errorf("fallback ID = %q; want ark", fallback.ID())
	}
	if got := fallback.Position(); got.Min.X != 10 || got.Min.Y != 20 || got.Dx() != 1 || got.Dy() != 1 {
		t.Errorf("minimum footprint = %v; want 1x1 at (10,20)", got)
	}
	if fallback.Image() == nil {
		t.Error("fallback site must still be drawable")
	}
}

func TestSitePartialDepositThenCompleteTriggersCallbackWithoutInstantVisual(t *testing.T) {
	lm := testSiteLandmark()
	materials := gameitems.NewMaterials()
	materials.AddWood(2)
	materials.AddStone(1)
	progress := NewProgress(DefaultRequirement())
	site := NewSite(lm, testSiteConfig(), progress, materials, testSiteAssets())
	callbackCalls := 0
	site.SetOnComplete(func() { callbackCalls++ })
	player := siteCollidableAt(lm.X+lm.Width/2-64, lm.Y+lm.Height-32, 128, 64)
	initialImage := site.Image()

	if !site.CanInteract(player) {
		t.Fatal("CanInteract(player near) = false; want true")
	}
	site.Interact(player)
	if got := progress.Deposited(); got != (MaterialCost{Wood: 2, Stone: 1}) {
		t.Errorf("Deposited after partial = %+v; want 2 wood,1 stone", got)
	}
	if got := materials.Wood(); got != 0 {
		t.Errorf("Wood after partial = %d; want 0", got)
	}
	if got := materials.Stone(); got != 0 {
		t.Errorf("Stone after partial = %d; want 0", got)
	}
	if got := site.VisualStage(); got != 0 {
		t.Errorf("VisualStage after partial = %d; want 0", got)
	}
	if site.Image() != initialImage {
		t.Error("partial deposit rebuilt the Ark visual; want unchanged")
	}
	if callbackCalls != 0 {
		t.Errorf("callback calls after partial = %d; want 0", callbackCalls)
	}
	if got := site.InteractionPrompt(); got != "Deposit 4 wood, 2 stone remaining" {
		t.Errorf("prompt after partial = %q; want Deposit 4 wood, 2 stone remaining", got)
	}

	// Caps allow the remaining requirement only.
	if got := materials.AddWood(5); got != 4 {
		t.Errorf("AddWood under remaining cap = %d; want 4", got)
	}
	if got := materials.AddStone(5); got != 2 {
		t.Errorf("AddStone under remaining cap = %d; want 2", got)
	}
	if got := materials.AddWood(1); got != 0 {
		t.Errorf("AddWood past cap = %d; want 0", got)
	}

	site.Interact(player)
	if !progress.Complete() {
		t.Fatal("progress not complete after remainder deposit")
	}
	if callbackCalls != 1 {
		t.Fatalf("callback calls after complete = %d; want 1", callbackCalls)
	}
	if site.VisualStage() != 0 || site.Image() != initialImage {
		t.Error("completed deposit rebuilt the visual in place; want black-screen event first")
	}
	if site.CanInteract(player) {
		t.Error("CanInteract on complete site = true; want false")
	}
	if got := site.InteractionPrompt(); got != "" {
		t.Errorf("complete prompt = %q; want empty", got)
	}
	site.Interact(player)
	if callbackCalls != 1 {
		t.Errorf("callback calls after extra interact = %d; want 1", callbackCalls)
	}
}

func TestSiteFreshCompletedSceneUsesLargerCompleteSprite(t *testing.T) {
	lm := testSiteLandmark()
	progress := NewProgress(DefaultRequirement())
	materials := gameitems.NewMaterials()
	materials.AddWood(DefaultWoodRequired)
	materials.AddStone(DefaultStoneRequired)
	incomplete := NewSite(lm, testSiteConfig(), NewProgress(DefaultRequirement()), gameitems.NewMaterials(), testSiteAssets())
	if _, ok := progress.Deposit(materials); !ok || !progress.Complete() {
		t.Fatal("setup deposit did not complete Ark")
	}

	complete := NewSite(lm, testSiteConfig(), progress, materials, testSiteAssets())
	if got := complete.VisualStage(); got != 1 {
		t.Errorf("VisualStage = %d; want 1", got)
	}
	if got := complete.InteractionPrompt(); got != "" {
		t.Errorf("complete prompt = %q; want empty", got)
	}
	if !complete.UsesSprite() || !incomplete.UsesSprite() {
		t.Fatal("sprite assets not loaded")
	}
	completeBounds := complete.Image().Bounds()
	incompleteBounds := incomplete.Image().Bounds()
	if complete.Image() == incomplete.Image() {
		t.Error("complete site reused incomplete image; want larger/new Ark sprite")
	}
	if completeBounds.Dx() <= incompleteBounds.Dx() || completeBounds.Dy() <= incompleteBounds.Dy() {
		t.Errorf("complete sprite %dx%d not larger than incomplete %dx%d",
			completeBounds.Dx(), completeBounds.Dy(), incompleteBounds.Dx(), incompleteBounds.Dy())
	}
	if got := completeBounds; got.Dx() != 144 || got.Dy() != 120 {
		t.Errorf("complete sprite bounds = %v; want 144x120", got)
	}
}

func TestSiteRejectsOutOfRangeAndNilPlayer(t *testing.T) {
	lm := testSiteLandmark()
	materials := gameitems.NewMaterials()
	materials.AddWood(1)
	site := NewSite(lm, testSiteConfig(), NewProgress(DefaultRequirement()), materials, testSiteAssets())
	near := siteCollidableAt(lm.X+lm.Width/2-64, lm.Y+lm.Height-32, 128, 64)
	far := siteCollidableAt(lm.X+lm.Width+1000, lm.Y+lm.Height+1000, 128, 64)

	if site.CanInteract(nil) {
		t.Error("CanInteract(nil) = true; want false")
	}
	if site.CanInteract(far) {
		t.Error("CanInteract(far) = true; want false")
	}
	site.Interact(nil)
	site.Interact(far)
	if got := materials.Wood(); got != 1 {
		t.Errorf("Wood = %d after nil/out-of-range interact; want 1 (no mutation)", got)
	}
	if site.VisualStage() != 0 {
		t.Errorf("VisualStage = %d after no deposit; want 0", site.VisualStage())
	}

	// Near interaction accepts a partial deposit even with only 1 wood.
	site.Interact(near)
	if got := materials.Wood(); got != 0 {
		t.Errorf("Wood = %d after partial in-range deposit; want 0", got)
	}
}

func TestSiteDrawMethodsAreHeadlessSafe(t *testing.T) {
	site := NewSite(testSiteLandmark(), testSiteConfig(), NewProgress(DefaultRequirement()), nil, testSiteAssets())
	site.UpdateImageOptions()
	screen := ebiten.NewImage(32, 32)
	screen.DrawImage(site.Image(), site.ImageOptions())
}

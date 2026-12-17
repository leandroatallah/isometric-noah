package gameisometricphase

import (
	"math"
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/audio"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/event"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	phaseskit "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	hubTilemapPath    = "assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj"
	forestTilemapPath = "assets/tilemap/noah-forest/noah-forest.tmj"
	arkTilemapPath    = "assets/tilemap/noah-ark-site/noah-ark-site.tmj"
)

type sessionFakeNavigator struct {
	calls      int
	sceneType  navigation.SceneType
	fresh      bool
	transition navigation.Transition
}

func (n *sessionFakeNavigator) AudioManager() audio.Manager { return nil }
func (n *sessionFakeNavigator) Draw(_ *ebiten.Image)        {}
func (n *sessionFakeNavigator) DrawOver(_ *ebiten.Image)    {}
func (n *sessionFakeNavigator) NavigateTo(
	sceneType navigation.SceneType, sceneTransition navigation.Transition, freshInstance bool,
) {
	n.calls++
	n.sceneType = sceneType
	n.transition = sceneTransition
	n.fresh = freshInstance
}
func (n *sessionFakeNavigator) NavigateBack(navigation.Transition) {}
func (n *sessionFakeNavigator) SwitchTo(navigation.Scene)          {}
func (n *sessionFakeNavigator) Update() error                      { return nil }
func (n *sessionFakeNavigator) CurrentScene() navigation.Scene     { return nil }
func (n *sessionFakeNavigator) IsTransitioning() bool              { return false }
func (n *sessionFakeNavigator) ResetTilemapImage()                 {}

func sessionTestPhase(id int, name, mapPath string) phases.Phase {
	return phases.Phase{
		ID:          id,
		Name:        name,
		TilemapPath: mapPath,
		Genre:       phaseskit.GenreIsometric,
		SceneType:   scenestypes.SceneIsometricPhase,
		GoalType:    phases.NoGoalType,
	}
}

func newSessionTestContext(
	t *testing.T,
) (*app.AppContext, *sessionFakeNavigator, *phases.Manager) {
	t.Helper()
	pm := phases.NewManager()
	pm.AddPhase(sessionTestPhase(world.PhaseHub, "Hub", hubTilemapPath))
	pm.AddPhase(sessionTestPhase(world.PhaseForest, "Forest", forestTilemapPath))
	pm.AddPhase(sessionTestPhase(world.PhaseArkSite, "Ark Site", arkTilemapPath))
	if err := pm.SetCurrentPhase(world.PhaseHub); err != nil {
		t.Fatalf("SetCurrentPhase(%d): %v", world.PhaseHub, err)
	}
	navigator := &sessionFakeNavigator{}
	ctx := &app.AppContext{
		Assets:       os.DirFS(repoRoot()),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
		EventManager: event.NewManager(),
		PhaseManager: pm,
		SceneManager: navigator,
	}
	return ctx, navigator, pm
}

func bodiesOf[T any](ctx *app.AppContext) []T {
	var out []T
	for _, b := range ctx.Space.Bodies() {
		if v, ok := b.(T); ok {
			out = append(out, v)
		}
	}
	return out
}

func playerFootAnchor(p isometricphasescene.Player) (int, int) {
	x, y := p.GetPositionMin()
	shape := p.GetShape()
	return x + shape.Width()/2, y + shape.Height()
}

func dogFootAnchor(d *gamenpcs.DogCompanion) (int, int) {
	x, y := d.GetPositionMin()
	shape := d.GetShape()
	return x + shape.Width()/2, y + shape.Height()
}

func TestSessionHubSceneWiresCompanionExitsLandmarksAndMaterials(t *testing.T) {
	ctx, _, _ := newSessionTestContext(t)
	session := world.NewSession()
	session.Materials.AddWood(2)
	session.Materials.AddStone(1)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	if scene == nil {
		t.Fatal("NewIsometricPhaseSceneWithSession returned nil")
	}
	scene.OnStart()

	if got := session.CurrentLocation(); got != world.LocationHub {
		t.Errorf("session location = %q; want hub", got)
	}

	plants := bodiesOf[*gameitems.TreeItem](ctx)
	if len(plants) == 0 {
		t.Fatal("no tree items spawned in hub scene")
	}
	for _, tree := range plants {
		if tree.Materials() != session.Materials {
			t.Error("tree item does not share session Materials")
			break
		}
	}
	rocks := bodiesOf[*gameitems.RockItem](ctx)
	if len(rocks) == 0 {
		t.Fatal("no rock items spawned in hub scene")
	}
	for _, rock := range rocks {
		if rock.Materials() != session.Materials {
			t.Error("rock item does not share session Materials")
			break
		}
	}
	if got := session.Materials.Wood(); got != 2 {
		t.Errorf("session wood = %d; want 2", got)
	}
	if got := session.Materials.Stone(); got != 1 {
		t.Errorf("session stone = %d; want 1", got)
	}

	cows := bodiesOf[*gamenpcs.CowNPC](ctx)
	if len(cows) != 1 {
		t.Errorf("cows = %d; want 1", len(cows))
	}
	dogs := bodiesOf[*gamenpcs.DogCompanion](ctx)
	if len(dogs) != 1 {
		t.Fatalf("dogs in space = %d; want 1 session-spawned dog", len(dogs))
	}
	dog := dogs[0]
	if dog.ID() != world.DogCompanionID {
		t.Errorf("dog ID = %q; want %q", dog.ID(), world.DogCompanionID)
	}
	if _, found := ctx.ActorManager.Find(world.DogCompanionID); !found {
		t.Errorf("dog %q not registered in ActorManager", world.DogCompanionID)
	}
	player := scene.Player()
	if player == nil {
		t.Fatal("scene player is nil")
	}
	px, py := playerFootAnchor(player)
	dx, dy := dogFootAnchor(dog)
	if math.Hypot(float64(px-dx), float64(py-dy)) > gamenpcs.DogFollowStartRange {
		t.Errorf("dog spawn distance = %d; want near player <= %d",
			int(math.Hypot(float64(px-dx), float64(py-dy))), gamenpcs.DogFollowStartRange)
	}

	exits := bodiesOf[*world.Exit](ctx)
	if len(exits) != 2 {
		t.Fatalf("hub exits = %d; want 2", len(exits))
	}
	targets := map[world.Location]bool{}
	for _, exit := range exits {
		targets[exit.TargetLocation()] = true
		if exit.InteractionPrompt() == "" {
			t.Errorf("exit %q has empty prompt", exit.ID())
		}
	}
	if !targets[world.LocationForest] || !targets[world.LocationArkSite] {
		t.Errorf("hub exit targets = %v; want forest and ark_site", targets)
	}

	var houseFound bool
	for _, b := range ctx.Space.Bodies() {
		if b.ID() != "house" {
			continue
		}
		houseFound = true
		if b.IsObstructive() {
			t.Error("house landmark must be non-obstructive")
		}
		if _, ok := b.(interface {
			Image() *ebiten.Image
			ImageOptions() *ebiten.DrawImageOptions
			UpdateImageOptions()
		}); !ok {
			t.Error("house landmark must be drawable")
		}
		if _, ok := b.(isometricphasescene.Interactable); ok {
			t.Error("house landmark must not be interactable")
		}
	}
	if !houseFound {
		t.Error("house landmark body not spawned")
	}

	// Overlay draws from the session-shared HUD without panicking.
	scene.DrawOver(ebiten.NewImage(320, 224))
}

func TestSessionCompanionSlotReplacementDoesNotSpawnDog(t *testing.T) {
	ctx, _, _ := newSessionTestContext(t)
	session := world.NewSession()
	session.SetCompanion(world.CompanionSlot{
		Kind:     world.CompanionAnimal,
		AnimalID: "deer_1",
	})

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()

	if dogs := bodiesOf[*gamenpcs.DogCompanion](ctx); len(dogs) != 0 {
		t.Errorf("dogs = %d with non-dog companion slot; want 0", len(dogs))
	}
}

func TestSessionSceneExitPressRoutesFreshAndMaterialsPersist(t *testing.T) {
	ctx, navigator, pm := newSessionTestContext(t)
	session := world.NewSession()
	session.Materials.AddWood(3)
	session.Materials.AddStone(2)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	cmds := input.PlayerCommands{}
	oldReader := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = oldReader })
	input.CommandsReader = func() input.PlayerCommands { return cmds }

	scene.OnStart()

	var forestExit *world.Exit
	for _, exit := range bodiesOf[*world.Exit](ctx) {
		if exit.TargetLocation() == world.LocationForest {
			forestExit = exit
			break
		}
	}
	if forestExit == nil {
		t.Fatal("no hub exit to forest")
	}
	// Put the player's foot anchor on the exit marker.
	ex := forestExit.Position()
	cx := ex.Min.X + ex.Dx()/2
	cy := ex.Min.Y + ex.Dy()/2
	player := scene.Player()
	shape := player.GetShape()
	player.SetPosition(cx-shape.Width()/2, cy-shape.Height())

	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if navigator.calls != 1 {
		t.Fatalf("NavigateTo calls = %d; want 1", navigator.calls)
	}
	if navigator.sceneType != scenestypes.SceneIsometricPhase {
		t.Errorf("navigated scene type = %v; want isometric phase", navigator.sceneType)
	}
	if !navigator.fresh {
		t.Error("freshInstance = false; want true")
	}
	if navigator.transition == nil {
		t.Error("transition = nil; want fader")
	}
	if pm.CurrentPhase != world.PhaseForest {
		t.Errorf("phase = %d; want forest (%d)", pm.CurrentPhase, world.PhaseForest)
	}
	if got := session.CurrentLocation(); got != world.LocationForest {
		t.Errorf("session location = %q; want forest", got)
	}
	if got := session.PendingSpawn(); got != "from_hub" {
		t.Errorf("pending spawn = %q; want from_hub", got)
	}
	if session.Materials.Wood() != 3 || session.Materials.Stone() != 2 {
		t.Errorf("materials after route = wood %d stone %d; want 3/2",
			session.Materials.Wood(), session.Materials.Stone())
	}
}

func TestSessionSceneArrivalUsesPendingSpawnAndClearsOldBodies(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	session := world.NewSession()
	session.Materials.AddWood(4)
	session.Materials.AddStone(1)

	hubScene := NewIsometricPhaseSceneWithSession(ctx, session)
	hubScene.OnStart()
	hubPlayer := hubScene.Player()
	if hubPlayer == nil {
		t.Fatal("hub player is nil")
	}

	session.SetPendingSpawn("from_hub")
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase: %v", err)
	}
	forestScene := NewIsometricPhaseSceneWithSession(ctx, session)
	forestScene.OnStart()

	if got := session.PendingSpawn(); got != "" {
		t.Errorf("pending spawn after arrival = %q; want empty", got)
	}
	if got := session.CurrentLocation(); got != world.LocationForest {
		t.Errorf("session location = %q; want forest", got)
	}
	if got := session.Materials.Wood(); got != 4 {
		t.Errorf("session wood = %d; want 4", got)
	}
	if got := session.Materials.Stone(); got != 1 {
		t.Errorf("session stone = %d; want 1", got)
	}

	for _, b := range ctx.Space.Bodies() {
		if b == hubPlayer {
			t.Error("old hub player still in physics space after arrival")
		}
	}
	forestPlayer := forestScene.Player()
	if forestPlayer == nil {
		t.Fatal("forest player is nil")
	}
	source, err := tilemap.LoadTilemap(ctx.Assets, forestTilemapPath)
	if err != nil {
		t.Fatalf("LoadTilemap forest: %v", err)
	}
	sx, sy, ok := source.GetSpawnPointPosition("from_hub")
	if !ok {
		t.Fatal("forest map has no from_hub spawn")
	}
	minX, minY := forestPlayer.GetPositionMin()
	shape := forestPlayer.GetShape()
	if minX != sx || minY != sy-shape.Height() {
		t.Errorf("forest player position = (%d,%d); want (%d,%d)",
			minX, minY, sx, sy-shape.Height())
	}

	if cows := bodiesOf[*gamenpcs.CowNPC](ctx); len(cows) != 0 {
		t.Errorf("forest cows = %d; want 0 (hub actors cleared)", len(cows))
	}
	dogs := bodiesOf[*gamenpcs.DogCompanion](ctx)
	if len(dogs) != 1 {
		t.Fatalf("forest dogs = %d; want 1", len(dogs))
	}
	if dogs[0].ID() != world.DogCompanionID {
		t.Errorf("forest dog ID = %q; want %q", dogs[0].ID(), world.DogCompanionID)
	}
	px, py := playerFootAnchor(forestPlayer)
	dx, dy := dogFootAnchor(dogs[0])
	if math.Hypot(float64(px-dx), float64(py-dy)) > gamenpcs.DogFollowStartRange {
		t.Errorf("forest dog spawn distance = %d; want near player <= %d",
			int(math.Hypot(float64(px-dx), float64(py-dy))), gamenpcs.DogFollowStartRange)
	}
	var hubExitFound bool
	for _, exit := range bodiesOf[*world.Exit](ctx) {
		if exit.TargetLocation() == world.LocationHub {
			hubExitFound = true
		}
	}
	if !hubExitFound {
		t.Error("forest scene has no return exit to hub")
	}
}

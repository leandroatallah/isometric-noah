package gameisometricphase

import (
	"os"
	"testing"
	"time"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/boilerplate/ebiten-template/internal/engine/audio"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/event"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	"github.com/hajimehoshi/ebiten/v2"
)

type routeCall struct {
	sceneType navigation.SceneType
	tr        navigation.Transition
	fresh     bool
}

type recordingSceneManager struct {
	calls         []routeCall
	transitioning bool
	current       navigation.Scene
}

func (m *recordingSceneManager) AudioManager() audio.Manager { return nil }
func (m *recordingSceneManager) Draw(*ebiten.Image)          {}
func (m *recordingSceneManager) DrawOver(*ebiten.Image)      {}
func (m *recordingSceneManager) NavigateTo(sceneType navigation.SceneType, tr navigation.Transition, fresh bool) {
	m.calls = append(m.calls, routeCall{sceneType: sceneType, tr: tr, fresh: fresh})
}
func (m *recordingSceneManager) NavigateBack(navigation.Transition) {}
func (m *recordingSceneManager) SwitchTo(s navigation.Scene)        { m.current = s }
func (m *recordingSceneManager) Update() error                      { return nil }
func (m *recordingSceneManager) CurrentScene() navigation.Scene     { return m.current }
func (m *recordingSceneManager) IsTransitioning() bool              { return m.transitioning }
func (m *recordingSceneManager) ResetTilemapImage()                 {}

func newRoutingTestContext(t *testing.T) (*app.AppContext, *world.Session, *recordingSceneManager) {
	t.Helper()
	prev := *config.Get()
	t.Cleanup(func() { config.Set(&prev) })
	config.Set(&config.AppConfig{
		ScreenWidth:         480,
		ScreenHeight:        270,
		FadeVisibleDuration: time.Millisecond,
	})

	root := repoRoot()
	fontText, err := font.NewFontText(os.DirFS(root), "assets/fonts/tiny5.ttf")
	if err != nil {
		t.Fatalf("NewFontText: %v", err)
	}
	pm := phases.NewManager()
	pm.AddPhase(phases.Phase{ID: world.PhaseIDHub, TilemapPath: world.HubMapPath, SceneType: scenestypes.SceneIsometricPhase})
	pm.AddPhase(phases.Phase{ID: world.PhaseIDForest, TilemapPath: world.ForestMapPath, SceneType: scenestypes.SceneIsometricPhase})
	pm.AddPhase(phases.Phase{ID: world.PhaseIDArkSite, TilemapPath: world.ArkSiteMapPath, SceneType: scenestypes.SceneIsometricPhase})
	if err := pm.SetCurrentPhase(world.PhaseIDHub); err != nil {
		t.Fatalf("SetCurrentPhase(hub): %v", err)
	}

	sm := &recordingSceneManager{}
	ctx := &app.AppContext{
		Assets:       os.DirFS(root),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
		EventManager: event.NewManager(),
		PhaseManager: pm,
		SceneManager: sm,
		Font:         fontText,
	}
	session := world.NewSession()
	world.AttachSession(ctx, session)
	return ctx, session, sm
}

func loadMap(t *testing.T, path string) *tilemap.Tilemap {
	t.Helper()
	tm, err := tilemap.LoadTilemap(os.DirFS(repoRoot()), path)
	if err != nil {
		t.Fatalf("LoadTilemap(%s): %v", path, err)
	}
	return tm
}

func hasBody(bodies []body.Collidable, target body.Collidable) bool {
	for _, b := range bodies {
		if b == target {
			return true
		}
	}
	return false
}

func findExit(t *testing.T, bodies []body.Collidable, target string) *world.ExitInteractable {
	t.Helper()
	for _, b := range bodies {
		ex, ok := b.(*world.ExitInteractable)
		if ok && ex.TargetLocation() == target {
			return ex
		}
	}
	t.Fatalf("no exit interactable targeting %q in %d bodies", target, len(bodies))
	return nil
}

func countExits(bodies []body.Collidable) int {
	n := 0
	for _, b := range bodies {
		if _, ok := b.(*world.ExitInteractable); ok {
			n++
		}
	}
	return n
}

func findTree(bodies []body.Collidable) *gameitems.TreeItem {
	for _, b := range bodies {
		if tree, ok := b.(*gameitems.TreeItem); ok {
			return tree
		}
	}
	return nil
}

func findRock(bodies []body.Collidable) *gameitems.RockItem {
	for _, b := range bodies {
		if rock, ok := b.(*gameitems.RockItem); ok {
			return rock
		}
	}
	return nil
}

func playerFoot(player actors.ActorEntity) (x, footY int) {
	px, py := player.GetPositionMin()
	return px, py + player.GetShape().Height()
}

func TestHubSceneWiresSessionExitsCompanionAndMaterials(t *testing.T) {
	ctx, session, _ := newRoutingTestContext(t)
	hubScene := NewIsometricPhaseScene(ctx)
	hubScene.OnStart()

	player, ok := ctx.ActorManager.GetPlayer()
	if !ok || player == nil {
		t.Fatal("hub scene did not register the primary player")
	}
	hubMap := loadMap(t, world.HubMapPath)
	startX, startY, ok := hubMap.GetPlayerStartPosition()
	if !ok {
		t.Fatal("hub map has no PlayerStart")
	}
	if px, footY := playerFoot(player); px != startX || footY != startY {
		t.Errorf("hub player foot = (%d,%d); want PlayerStart (%d,%d)", px, footY, startX, startY)
	}

	if _, ok := ctx.ActorManager.Find("cow_0"); !ok {
		t.Error("hub cow_0 missing")
	}
	dogActor, ok := ctx.ActorManager.Find(world.DefaultCompanionID)
	if !ok {
		t.Fatal("session companion dog_0 missing from hub")
	}
	dog, ok := dogActor.(*gamenpcs.DogCompanion)
	if !ok {
		t.Fatalf("companion = %T; want *gamenpcs.DogCompanion", dogActor)
	}
	if target, ok := dog.Target(); !ok || target != player {
		t.Errorf("dog target = %v,%v; want primary player", target, ok)
	}
	dogX, dogFootY := playerFoot(dogActor)
	playerX, playerFootY := playerFoot(player)
	gap := IsoConfig.TileW / 8
	if gap < 8 {
		gap = 8
	}
	if dogFootY != playerFootY {
		t.Errorf("dog foot Y = %d; want player foot Y %d", dogFootY, playerFootY)
	}
	if want := playerX + player.GetShape().Width() + gap; dogX != want {
		t.Errorf("dog X = %d; want %d (right of player by body width + tile gap)", dogX, want)
	}

	var forestExit, arkExit *world.ExitInteractable
	if got := countExits(ctx.Space.Bodies()); got != 2 {
		t.Fatalf("hub exit bodies = %d; want 2", got)
	}
	forestExit = findExit(t, ctx.Space.Bodies(), string(world.LocationForest))
	arkExit = findExit(t, ctx.Space.Bodies(), string(world.LocationArkSite))
	if forestExit.PromptLabel() == "" || forestExit.PromptLabel() != forestExit.InteractionPrompt() {
		t.Errorf("forest exit prompt = %q/%q", forestExit.PromptLabel(), forestExit.InteractionPrompt())
	}
	if arkExit.TargetSpawn() != "from_hub" {
		t.Errorf("ark exit target spawn = %q; want from_hub", arkExit.TargetSpawn())
	}

	bodies := ctx.Space.Bodies()
	tree := findTree(bodies)
	rock := findRock(bodies)
	if tree == nil || rock == nil {
		t.Fatalf("hub resource nodes missing: tree=%v rock=%v", tree != nil, rock != nil)
	}
	if tree.Materials() != session.Materials() || rock.Materials() != session.Materials() {
		t.Error("hub resource items must share the session Materials pointer")
	}
	// Simulate harvesting through the item-owned counter; the session sees it.
	tree.Materials().AddWood(5)
	rock.Materials().AddStone(2)
	if session.Materials().Wood() != 5 || session.Materials().Stone() != 2 {
		t.Errorf("session materials = %d/%d; want 5/2", session.Materials().Wood(), session.Materials().Stone())
	}
	hubScene.DrawOver(ebiten.NewImage(320, 224))
}

func TestRoutingSwapsFreshSceneKeepsSessionAndRespawnsAtSpawn(t *testing.T) {
	ctx, session, sm := newRoutingTestContext(t)
	hubScene := NewIsometricPhaseScene(ctx)
	hubScene.OnStart()

	oldPlayer, _ := ctx.ActorManager.GetPlayer()
	oldDog, _ := ctx.ActorManager.Find(world.DefaultCompanionID)
	oldBodies := append([]body.Collidable(nil), ctx.Space.Bodies()...)
	oldExit := findExit(t, oldBodies, string(world.LocationForest))
	oldTree := findTree(oldBodies)
	if oldTree == nil {
		t.Fatal("hub has no tree before route")
	}
	oldTree.Materials().AddWood(5)
	oldTree.Materials().AddStone(2)

	oldExit.Interact(nil)
	if len(sm.calls) != 1 {
		t.Fatalf("navigate calls after hub exit = %d; want 1", len(sm.calls))
	}
	call := sm.calls[0]
	if call.sceneType != scenestypes.SceneIsometricPhase || !call.fresh || call.tr == nil {
		t.Errorf("hub exit navigate call = %+v; want fresh isometric with fade", call)
	}
	if ctx.PhaseManager.CurrentPhase != world.PhaseIDForest {
		t.Errorf("phase after hub exit = %d; want forest %d", ctx.PhaseManager.CurrentPhase, world.PhaseIDForest)
	}
	if session.CurrentLocation() != world.LocationForest {
		t.Errorf("session location = %q; want forest", session.CurrentLocation())
	}
	if session.PendingSpawn() != "from_hub" {
		t.Errorf("pending spawn = %q; want from_hub", session.PendingSpawn())
	}

	forestScene := NewIsometricPhaseScene(ctx)
	forestScene.OnStart()
	if session.PendingSpawn() != "" {
		t.Errorf("pending spawn after forest start = %q; want consumed", session.PendingSpawn())
	}
	if session.CurrentLocation() != world.LocationForest {
		t.Errorf("session location after forest start = %q; want forest", session.CurrentLocation())
	}
	forestPlayer, ok := ctx.ActorManager.GetPlayer()
	if !ok || forestPlayer == nil {
		t.Fatal("forest scene did not register primary player")
	}
	if forestPlayer == oldPlayer {
		t.Error("forest scene reused old player instance; want fresh actor")
	}
	forestMap := loadMap(t, world.ForestMapPath)
	spawnX, spawnY, ok := forestMap.GetSpawnPoint("from_hub")
	if !ok {
		t.Fatal("forest map missing from_hub spawn")
	}
	if px, footY := playerFoot(forestPlayer); px != spawnX || footY != spawnY {
		t.Errorf("forest player foot = (%d,%d); want from_hub (%d,%d)", px, footY, spawnX, spawnY)
	}

	bodies := ctx.Space.Bodies()
	for _, old := range oldBodies {
		if hasBody(bodies, old) {
			t.Errorf("old hub body %q survived scene swap", old.ID())
		}
	}
	if _, ok := ctx.ActorManager.Find("cow_0"); ok {
		t.Error("hub cow survived into forest scene")
	}
	if got := countExits(bodies); got != 1 {
		t.Errorf("forest exit bodies = %d; want 1", got)
	}
	backExit := findExit(t, bodies, string(world.LocationHub))
	if backExit.TargetSpawn() != "from_forest" {
		t.Errorf("return exit spawn = %q; want from_forest", backExit.TargetSpawn())
	}

	forestDog, ok := ctx.ActorManager.Find(world.DefaultCompanionID)
	if !ok || forestDog == nil {
		t.Fatal("forest scene did not spawn session companion")
	}
	if forestDog == oldDog {
		t.Error("forest scene reused old dog instance; want fresh actor")
	}
	if _, ok := forestDog.(*gamenpcs.DogCompanion); !ok {
		t.Errorf("forest companion = %T; want dog", forestDog)
	}
	dogX, dogFootY := playerFoot(forestDog)
	playerX, playerFootY := playerFoot(forestPlayer)
	if dogFootY != playerFootY || dogX <= playerX {
		t.Errorf("forest dog at (%d,%d) not beside player (%d,%d)", dogX, dogFootY, playerX, playerFootY)
	}
	if session.Materials().Wood() != 5 || session.Materials().Stone() != 2 {
		t.Errorf("materials after swap = %d/%d; want 5/2", session.Materials().Wood(), session.Materials().Stone())
	}
	forestScene.DrawOver(ebiten.NewImage(320, 224))

	// Re-enter the hub through the forest return exit; Noah must spawn at the
	// requested hub marker (not PlayerStart) and materials must persist.
	backExit.Interact(nil)
	if len(sm.calls) != 2 {
		t.Fatalf("navigate calls after return exit = %d; want 2", len(sm.calls))
	}
	if !sm.calls[1].fresh || sm.calls[1].tr == nil {
		t.Errorf("return navigate call = %+v; want fresh with fade", sm.calls[1])
	}
	if ctx.PhaseManager.CurrentPhase != world.PhaseIDHub {
		t.Errorf("phase after return = %d; want hub", ctx.PhaseManager.CurrentPhase)
	}
	if session.PendingSpawn() != "from_forest" {
		t.Errorf("pending spawn after return = %q; want from_forest", session.PendingSpawn())
	}

	forestBodies := append([]body.Collidable(nil), bodies...)
	reentryScene := NewIsometricPhaseScene(ctx)
	reentryScene.OnStart()
	reentryPlayer, _ := ctx.ActorManager.GetPlayer()
	if reentryPlayer == forestPlayer {
		t.Error("re-entry reused forest player; want fresh actor")
	}
	hubMap := loadMap(t, world.HubMapPath)
	reentryX, reentryY, ok := hubMap.GetSpawnPoint("from_forest")
	if !ok {
		t.Fatal("hub map missing from_forest spawn")
	}
	if px, footY := playerFoot(reentryPlayer); px != reentryX || footY != reentryY {
		t.Errorf("re-entry player foot = (%d,%d); want from_forest (%d,%d)", px, footY, reentryX, reentryY)
	}
	reentryBodies := ctx.Space.Bodies()
	for _, old := range forestBodies {
		if old == backExit {
			continue
		}
		if hasBody(reentryBodies, old) {
			t.Errorf("old forest body %q survived return swap", old.ID())
		}
	}
	if hasBody(reentryBodies, backExit) {
		t.Error("forest return exit body survived return swap")
	}
	if got := countExits(reentryBodies); got != 2 {
		t.Errorf("re-entry hub exits = %d; want 2", got)
	}
	reentryDog, ok := ctx.ActorManager.Find(world.DefaultCompanionID)
	if !ok || reentryDog == forestDog {
		t.Error("re-entry must spawn a fresh dog companion")
	}
	if _, ok := ctx.ActorManager.Find("cow_0"); !ok {
		t.Error("cow must respawn in the fresh hub scene")
	}
	reentryTree := findTree(reentryBodies)
	if reentryTree == nil {
		t.Fatal("hub re-entry missing tree resources")
	}
	if reentryTree.Materials() != session.Materials() {
		t.Error("re-entry tree does not share session materials")
	}
	if session.Materials().Wood() != 5 || session.Materials().Stone() != 2 {
		t.Errorf("materials after re-entry = %d/%d; want 5/2", session.Materials().Wood(), session.Materials().Stone())
	}
	reentryScene.DrawOver(ebiten.NewImage(320, 224))
}

func TestSessionOverridesPendingSpawnOnNewSceneStart(t *testing.T) {
	ctx, session, _ := newRoutingTestContext(t)
	session.SetPendingSpawn("from_ark")
	scene := NewIsometricPhaseScene(ctx)
	scene.OnStart()
	player, ok := ctx.ActorManager.GetPlayer()
	if !ok || player == nil {
		t.Fatal("missing primary player")
	}
	hubMap := loadMap(t, world.HubMapPath)
	x, y, ok := hubMap.GetSpawnPoint("from_ark")
	if !ok {
		t.Fatal("hub map missing from_ark spawn")
	}
	if px, footY := playerFoot(player); px != x || footY != y {
		t.Errorf("player foot = (%d,%d); want from_ark (%d,%d)", px, footY, x, y)
	}
	if session.PendingSpawn() != "" {
		t.Errorf("pending spawn not consumed: %q", session.PendingSpawn())
	}
}

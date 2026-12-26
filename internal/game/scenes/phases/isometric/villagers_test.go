package gameisometricphase

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

func addVillagerForTest(
	t *testing.T,
	ctx *app.AppContext,
	id string,
	x, y int,
	lines []string,
) *gamenpcs.VillagerNPC {
	t.Helper()
	v, err := gamenpcs.NewVillagerNPC(ctx, IsoConfig, gamenpcs.VillagerConfig{
		ID:    id,
		X:     x,
		Y:     y,
		Lines: lines,
	})
	if err != nil {
		t.Fatalf("NewVillagerNPC(%s): %v", id, err)
	}
	ctx.Space.AddBody(v)
	if ctx.ActorManager != nil {
		ctx.ActorManager.Register(v)
	}
	return v
}

func TestSceneSpawnsRandomVillagersFromData(t *testing.T) {
	data, err := gamenpcs.LoadVillagerData(os.DirFS(repoRoot()), gamenpcs.VillagerDataPath)
	if err != nil {
		t.Fatalf("LoadVillagerData: %v", err)
	}
	tests := []struct {
		name     string
		phaseID  int
		location world.Location
		wantNone bool
	}{
		{"hub", world.PhaseHub, world.LocationHub, false},
		{"ark site", world.PhaseArkSite, world.LocationArkSite, false},
		{"deep forest", world.PhaseDeepForest, world.LocationDeepForest, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _, pm := newSessionTestContext(t)
			if err := pm.SetCurrentPhase(tt.phaseID); err != nil {
				t.Fatalf("SetCurrentPhase(%d): %v", tt.phaseID, err)
			}
			session := world.NewSession()
			cmds := input.PlayerCommands{}
			installCommands(t, &cmds)

			scene := NewIsometricPhaseSceneWithSession(ctx, session)
			scene.OnStart()

			got := bodiesOf[*gamenpcs.VillagerNPC](ctx)
			markerPoints := scene.TilemapScene().Tilemap().GetNpcSpawnPoints()
			markers := make([]gamenpcs.VillagerSpawnPoint, 0, len(markerPoints))
			for _, m := range markerPoints {
				markers = append(markers, gamenpcs.VillagerSpawnPoint{X: m.X, Y: m.Y})
			}
			if tt.wantNone {
				if len(markers) != 0 || len(got) != 0 {
					t.Fatalf("forest markers = %d, villagers = %d; want 0 and 0", len(markers), len(got))
				}
				return
			}
			if len(markers) < 2 {
				t.Fatalf("%s NpcSpawns markers = %d; want at least 2", tt.name, len(markers))
			}
			wantSpawns := gamenpcs.PickVillagerSpawns(data, string(tt.location), markers, gamenpcs.VillagerSeed(string(tt.location)))
			if len(got) != len(wantSpawns) {
				t.Fatalf("villagers = %d; want %d", len(got), len(wantSpawns))
			}
			cfg, _ := data.LocationConfig(string(tt.location))
			if len(got) < cfg.Min || len(got) > cfg.Max {
				t.Fatalf("villagers = %d; want %d..%d", len(got), cfg.Min, cfg.Max)
			}
			seenIDs := map[string]bool{}
			for i, v := range got {
				if seenIDs[v.ID()] {
					t.Errorf("duplicate villager ID %q", v.ID())
				}
				seenIDs[v.ID()] = true
				x, y := v.GetPositionMin()
				if x != wantSpawns[i].X || y != wantSpawns[i].Y {
					t.Errorf("villager %d position = (%d,%d); want map marker (%d,%d)",
						i, x, y, wantSpawns[i].X, wantSpawns[i].Y)
				}
				found := false
				for _, m := range markers {
					if m.X == x && m.Y == y {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("villager %d at (%d,%d) is not on an NpcSpawns marker", i, x, y)
				}
			}

			// A second start on the same session must not duplicate villagers.
			scene2 := NewIsometricPhaseSceneWithSession(ctx, session)
			scene2.OnStart()
			again := bodiesOf[*gamenpcs.VillagerNPC](ctx)
			if len(again) != len(wantSpawns) {
				t.Errorf("villagers after reload = %d; want %d", len(again), len(wantSpawns))
			}
		})
	}
}

func TestSceneSkipsMalformedVillagerData(t *testing.T) {
	ctx, _, _ := newSessionTestContext(t)
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)
	session := world.NewSession()
	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	before := len(bodiesOf[*gamenpcs.VillagerNPC](ctx))

	badCtx := &app.AppContext{
		Assets: fstest.MapFS{},
		Space:  ctx.Space,
	}
	spawnVillagers(badCtx, scene.TilemapScene(), session)
	if after := len(bodiesOf[*gamenpcs.VillagerNPC](ctx)); after != before {
		t.Errorf("villagers after malformed data = %d; want unchanged %d", after, before)
	}
}

func TestVillagerTalkUsesDialogueAndFreezesOnlyPlayerAndNPC(t *testing.T) {
	ctx, _, _ := newSessionTestContext(t)
	speaking := false
	dm := &mocks.MockDialogueManager{
		IsSpeakingFunc: func() bool { return speaking },
	}
	dm.ShowMessagesFunc = func(lines []string, position string, speed int) {
		dm.LastLines = append([]string{}, lines...)
		dm.LastPosition = position
		dm.LastSpeed = speed
		speaking = true
	}
	ctx.DialogueManager = dm
	session := world.NewSession()
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	player := scene.Player()
	if player == nil {
		t.Fatal("scene player is nil")
	}
	px, py := player.GetPositionMin()

	speaker := addVillagerForTest(t, ctx, "villager_talk", px, py, []string{"Hi."})
	speaker.SetOnTalk(func(id string) { session.MarkNPCTalked(id) })
	other := addVillagerForTest(t, ctx, "villager_other", px+600, py, []string{"Bye."})
	other.SetRandomSeed(1)

	// Refresh the interact target without pressing the key.
	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if target := scene.InteractTarget(); target != speaker {
		t.Fatalf("InteractTarget() = %T; want the touching villager", target)
	}
	if got := speaker.InteractionPrompt(); got != "Talk" {
		t.Errorf("prompt = %q; want Talk", got)
	}

	// One E press opens dialogue and records the talk.
	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update press: %v", err)
	}
	if dm.ShowMessagesCalls != 1 {
		t.Fatalf("ShowMessagesCalls = %d; want 1", dm.ShowMessagesCalls)
	}
	if dm.LastPosition != "bottom" {
		t.Errorf("dialogue position = %q; want bottom", dm.LastPosition)
	}
	if len(dm.LastLines) != 1 || dm.LastLines[0] != "Hi." {
		t.Errorf("dialogue lines = %+v; want Hi.", dm.LastLines)
	}
	if !session.NPCTalked("villager_talk") {
		t.Error("session did not record the talk")
	}
	if session.Materials.Wood() != 0 || session.Materials.Stone() != 0 ||
		len(session.CapturedAnimals()) != 0 || session.Companion().Kind != world.CompanionNone {
		t.Error("talking to a villager changed gameplay state")
	}

	// Next frame: dialogue active. Only Noah and the speaker freeze.
	cmds = input.PlayerCommands{Left: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update frozen: %v", err)
	}
	if scene.InteractTarget() != nil {
		t.Errorf("InteractTarget() = %T during dialogue; want nil", scene.InteractTarget())
	}
	if !speaker.Immobile() {
		t.Error("speaker Immobile() = false during dialogue; want true")
	}
	if !player.GetCharacter().Immobile() {
		t.Error("player Immobile() = false during dialogue; want true")
	}
	if other.Immobile() {
		t.Error("other villager Immobile() = true; world around must keep moving")
	}
	playerX, playerY := player.GetPositionMin()
	speakerX, speakerY := speaker.GetPositionMin()
	otherX, otherY := other.GetPositionMin()

	var otherMoved bool
	for range 400 {
		if err := scene.Update(); err != nil {
			t.Fatalf("Update loop: %v", err)
		}
		if x, y := other.GetPositionMin(); x != otherX || y != otherY {
			otherMoved = true
		}
	}
	if x, y := player.GetPositionMin(); x != playerX || y != playerY {
		t.Errorf("player moved during dialogue (%d,%d) -> (%d,%d)", playerX, playerY, x, y)
	}
	if x, y := speaker.GetPositionMin(); x != speakerX || y != speakerY {
		t.Errorf("speaker moved during dialogue (%d,%d) -> (%d,%d)", speakerX, speakerY, x, y)
	}
	if !otherMoved {
		t.Error("other villager never moved while dialogue was open")
	}

	// Close dialogue: bodies unfreeze and movement resumes.
	speaking = false
	cmds = input.PlayerCommands{}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update close: %v", err)
	}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update close 2: %v", err)
	}
	if speaker.Immobile() {
		t.Error("speaker still immobile after dialogue closed")
	}
	if player.GetCharacter().Immobile() {
		t.Error("player still immobile after dialogue closed")
	}
	player.SetPosition(px, py)
	speaker.SetPosition(px, py)
	speaker.RefreshCollisions()

	// Repeat talk gives the same line again.
	if err := scene.Update(); err != nil {
		t.Fatalf("Update relook: %v", err)
	}
	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update repeat press: %v", err)
	}
	if dm.ShowMessagesCalls != 2 {
		t.Errorf("repeat ShowMessagesCalls = %d; want 2", dm.ShowMessagesCalls)
	}
	if len(dm.LastLines) != 1 || dm.LastLines[0] != "Hi." {
		t.Errorf("repeat lines = %+v; want Hi.", dm.LastLines)
	}

	// Talked state persists across scene swaps in the same session.
	speaking = false
	cmds = input.PlayerCommands{}
	next := NewIsometricPhaseSceneWithSession(ctx, session)
	next.OnStart()
	if !session.NPCTalked("villager_talk") {
		t.Error("talked state lost after scene swap; want persisted in session")
	}
	if world.NewSession().NPCTalked("villager_talk") {
		t.Error("new session remembers old talk; want reset")
	}
}

func TestVillagerLosesToExitInRange(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseDeepForest); err != nil {
		t.Fatalf("SetCurrentPhase(%d): %v", world.PhaseDeepForest, err)
	}
	dm := &mocks.MockDialogueManager{}
	ctx.DialogueManager = dm
	session := world.NewSession()
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	player := scene.Player()
	if player == nil {
		t.Fatal("scene player is nil")
	}
	exits := bodiesOf[*world.Exit](ctx)
	if len(exits) == 0 {
		t.Fatal("forest scene has no exits")
	}
	exit := exits[0]
	exPos := exit.Position()

	// Put Noah in exit range but away from the exit center, then put a
	// villager exactly on Noah so it is closer than the exit.
	placed := false
	for dx := 0; dx <= 48; dx += 4 {
		player.SetPosition(exPos.Min.X+dx, exPos.Min.Y)
		if exit.CanInteract(player) {
			placed = true
			break
		}
	}
	if !placed {
		t.Fatal("could not place player in exit interact range")
	}
	px, py := player.GetPositionMin()
	v := addVillagerForTest(t, ctx, "villager_exit", px, py, []string{"Hi."})
	if !v.CanInteract(player) {
		t.Fatal("touching villager CanInteract = false; want true")
	}

	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	target := scene.InteractTarget()
	if target == nil {
		t.Fatal("InteractTarget() = nil; want the exit")
	}
	if target == v {
		t.Error("InteractTarget() = villager; want exit to win in range")
	}
	if target != exit {
		t.Errorf("InteractTarget() = %T; want *world.Exit", target)
	}
	if dm.ShowMessagesCalls != 0 {
		t.Errorf("dialogue calls without pressing E = %d; want 0", dm.ShowMessagesCalls)
	}
}

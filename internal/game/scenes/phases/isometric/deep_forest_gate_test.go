package gameisometricphase

import (
	"image"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

const (
	bramblesID = "barrier_deep_forest"
	// walkGridStep is much smaller than Noah's body and every obstacle, so the
	// walk search cannot jump over a wall.
	walkGridStep = 8
)

// walkGrid marks every spot Noah's body can reach from its start position. It
// is limited by the map edges and not by Floor tiles, like his real movement.
type walkGrid struct {
	reached    []bool
	cols, rows int
	hitbox     image.Rectangle // Noah's collision rect at grid cell (0,0)
}

// newWalkGrid searches from the player's current position. With throughNodes,
// trees and rocks do not block, as if Noah had cut them all.
func newWalkGrid(t *testing.T, ctx *app.AppContext, scene *Scene, throughNodes bool) *walkGrid {
	t.Helper()
	player := scene.Player()
	rects := player.CollisionPosition()
	if len(rects) != 1 {
		t.Fatalf("player collision rects = %d; want 1", len(rects))
	}
	provider := ctx.Space.GetTilemapDimensionsProvider()
	if provider == nil {
		t.Fatal("space has no tilemap dimensions")
	}
	// Align the grid with the start so that the start is one of its cells.
	start := image.Pt(rects[0].Min.X/walkGridStep, rects[0].Min.Y/walkGridStep)
	g := &walkGrid{hitbox: rects[0].Sub(start.Mul(walkGridStep))}
	g.cols = (provider.GetTilemapWidth()-g.hitbox.Max.X)/walkGridStep + 1
	g.rows = (provider.GetTilemapHeight()-g.hitbox.Max.Y)/walkGridStep + 1

	blocked := make([]bool, g.cols*g.rows)
	for _, b := range ctx.Space.Bodies() {
		if !b.IsObstructive() || b.ID() == player.ID() {
			continue
		}
		if _, isActor := ctx.ActorManager.Find(b.ID()); isActor {
			continue
		}
		switch b.(type) {
		case *gameitems.TreeItem, *gameitems.RockItem:
			if throughNodes {
				continue
			}
		}
		for _, r := range b.CollisionPosition() {
			if r.Empty() {
				continue
			}
			g.eachCellTouching(r, func(i int) { blocked[i] = true })
		}
	}

	g.reached = make([]bool, len(blocked))
	first := start.Y*g.cols + start.X
	if blocked[first] {
		t.Fatalf("player starts inside an obstacle at %v", rects[0])
	}
	g.reached[first] = true
	queue := []int{first}
	for len(queue) > 0 {
		i := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		x, y := i%g.cols, i/g.cols
		for _, n := range []image.Point{{X: x - 1, Y: y}, {X: x + 1, Y: y}, {X: x, Y: y - 1}, {X: x, Y: y + 1}} {
			if n.X < 0 || n.Y < 0 || n.X >= g.cols || n.Y >= g.rows {
				continue
			}
			if j := n.Y*g.cols + n.X; !blocked[j] && !g.reached[j] {
				g.reached[j] = true
				queue = append(queue, j)
			}
		}
	}
	return g
}

// eachCellTouching visits the cells where Noah's hitbox overlaps r.
func (g *walkGrid) eachCellTouching(r image.Rectangle, visit func(i int)) {
	x0 := max(0, (r.Min.X-g.hitbox.Max.X)/walkGridStep)
	y0 := max(0, (r.Min.Y-g.hitbox.Max.Y)/walkGridStep)
	for y := y0; y < g.rows && g.hitbox.Min.Y+y*walkGridStep < r.Max.Y; y++ {
		for x := x0; x < g.cols && g.hitbox.Min.X+x*walkGridStep < r.Max.X; x++ {
			if g.hitbox.Add(image.Pt(x, y).Mul(walkGridStep)).Overlaps(r) {
				visit(y*g.cols + x)
			}
		}
	}
}

// reaches reports whether Noah can walk to a spot where his hitbox overlaps r.
func (g *walkGrid) reaches(r image.Rectangle) bool {
	found := false
	g.eachCellTouching(r, func(i int) { found = found || g.reached[i] })
	return found
}

// reachesExit reports whether Noah can walk to a spot where E works on exit.
func (g *walkGrid) reachesExit(scene *Scene, exit *world.Exit) bool {
	player := scene.Player()
	px, py := player.GetPositionMin()
	defer func() {
		player.SetPosition(px, py)
	}()
	offset := image.Pt(px, py).Sub(player.CollisionPosition()[0].Min)
	found := false
	g.eachCellTouching(exit.Position().Inset(-256), func(i int) {
		if found || !g.reached[i] {
			return
		}
		at := g.hitbox.Min.Add(image.Pt(i%g.cols, i/g.cols).Mul(walkGridStep)).Add(offset)
		player.SetPosition(at.X, at.Y)
		found = exit.CanInteract(player)
	})
	return found
}

func startFarmScene(t *testing.T, session *world.Session) (*app.AppContext, *Scene) {
	t.Helper()
	ctx, _, _ := newSessionTestContext(t)
	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	return ctx, scene
}

func TestBramblesGateTheDeepForestExit(t *testing.T) {
	tests := []struct {
		name         string
		cleared      bool
		throughNodes bool
		want         bool
	}{
		{name: "standing"},
		{name: "standing with every tree and rock gone", throughNodes: true},
		{name: "cleared", cleared: true, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := world.NewSession()
			if tt.cleared {
				session.MarkBarrierBroken(bramblesID)
			}
			ctx, scene := startFarmScene(t, session)
			exits := bodiesOf[*world.Exit](ctx)
			if len(exits) != 1 || exits[0].TargetLocation() != world.LocationDeepForest {
				t.Fatalf("exits = %v; want only the deep forest", exits)
			}
			if got := newWalkGrid(t, ctx, scene, tt.throughNodes).reachesExit(scene, exits[0]); got != tt.want {
				t.Errorf("exit reachable from the farm = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestFirstForestIsReachableWithBramblesStanding(t *testing.T) {
	ctx, scene := startFarmScene(t, world.NewSession())
	if got := len(barrierBodies(ctx)); got != 1 {
		t.Fatalf("barriers = %d; want 1 standing", got)
	}
	grid := newWalkGrid(t, ctx, scene, false)
	want := map[string]bool{"dog_0": false, "cow_0": false, "goat_0": false, "horse_0": false}
	for _, m := range scene.TilemapScene().Tilemap().GetAnimals() {
		if _, ok := want[m.ID]; ok {
			want[m.ID] = grid.reaches(image.Rect(m.X, m.Y, m.X+1, m.Y+1).Inset(-16))
		}
	}
	for id, ok := range want {
		if !ok {
			t.Errorf("%s is not reachable from the farm", id)
		}
	}

	if !grid.reaches(barrierBodies(ctx)[0].Position().Inset(-gameitems.ResourceInteractRange)) {
		t.Error("brambles are not reachable from the farm")
	}
	// The return spot is on the farm side, so Noah is never closed in.
	x, y, ok := scene.TilemapScene().Tilemap().GetSpawnPointPosition("forest_from_deep_forest")
	if !ok || !grid.reaches(image.Rect(x, y, x+1, y+1)) {
		t.Errorf("return spot (%d,%d) is not reachable from the farm", x, y)
	}
}

// TestReturnFromDeepForestWithBramblesStanding covers F2 and checkpoint jumps
// that skip the brambles: the way back must not end behind them.
func TestReturnFromDeepForestWithBramblesStanding(t *testing.T) {
	ctx, _, _ := newSessionTestContext(t)
	session := world.NewSession()
	session.SetCurrentLocation(world.LocationForest)
	session.SetPendingSpawn("forest_from_deep_forest")
	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()

	player := scene.Player()
	x, y, _ := scene.TilemapScene().Tilemap().GetSpawnPointPosition("forest_from_deep_forest")
	if px, py := player.GetPositionMin(); math.Hypot(float64(px-x), float64(py-y)) > 128 {
		t.Fatalf("player at (%d,%d); want the return spot (%d,%d)", px, py, x, y)
	}
	hitbox := player.CollisionPosition()[0]
	if brambles := barrierBodies(ctx)[0].Position(); hitbox.Overlaps(brambles) {
		t.Errorf("Noah %v returns inside the brambles %v", hitbox, brambles)
	}
	sx, sy, _ := scene.TilemapScene().Tilemap().GetPlayerStartPosition()
	if !newWalkGrid(t, ctx, scene, false).reaches(image.Rect(sx, sy, sx+1, sy+1)) {
		t.Error("Noah cannot walk home from the return spot")
	}
}

// TestBarriersAndFoodSitOnFreeFloor checks the footprint of every barrier and
// food pickup on every map.
func TestBarriersAndFoodSitOnFreeFloor(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(repoRoot(), "assets/tilemap/*/*.tmj"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("glob maps: %v %v", paths, err)
	}
	count := map[string]int{}
	for _, path := range paths {
		rel, err := filepath.Rel(repoRoot(), path)
		if err != nil {
			t.Fatal(err)
		}
		tm, err := tilemap.LoadTilemap(os.DirFS(repoRoot()), filepath.ToSlash(rel))
		if err != nil {
			t.Fatalf("load %s: %v", rel, err)
		}
		floor, ok := tm.FindLayerByName("Floor")
		if !ok {
			t.Fatalf("%s has no Floor layer", rel)
		}

		blocked := map[string][]image.Rectangle{}
		for _, layer := range tm.Layers {
			if layer.Name != "Obstacles" {
				continue
			}
			for _, obj := range layer.Objects {
				blocked["obstacle"] = append(blocked["obstacle"], tm.NewObstacleRect(obj, "OBSTACLE", true).CollisionPosition()...)
			}
		}
		for _, e := range tm.GetExits() {
			w, h := max(e.Width, 1), max(e.Height, 1)
			blocked["exit"] = append(blocked["exit"], image.Rect(e.X-w/2, e.Y-h/2, e.X-w/2+w, e.Y-h/2+h))
		}
		positions := tm.GetItemsPositionID()
		for _, p := range positions {
			if p.ItemType == string(gameitems.TreeAreaType) {
				blocked["tree area"] = append(blocked["tree area"], image.Rect(p.X, p.Y, p.X+p.Width, p.Y+p.Height))
			}
		}

		for _, p := range positions {
			size := image.Pt(32, 32) // food body
			switch p.ItemType {
			case string(gameitems.BarrierType):
				size = image.Pt(tm.Tilewidth, tm.Tileheight)
			case string(gameitems.FoodType):
			default:
				continue
			}
			count[p.ItemType+" "+filepath.Base(rel)]++
			r := image.Rectangle{Min: image.Pt(p.X, p.Y), Max: image.Pt(p.X, p.Y).Add(size)}
			for _, c := range []image.Point{r.Min, {X: r.Max.X - 1, Y: r.Min.Y}, {X: r.Min.X, Y: r.Max.Y - 1}, r.Max.Sub(image.Pt(1, 1))} {
				col, row := c.X/tm.Tilewidth, c.Y/tm.Tileheight
				if c.X < 0 || c.Y < 0 || col >= floor.Width || row >= floor.Height || floor.Data[row*floor.Width+col] == 0 {
					t.Errorf("%s: %s corner %v is not on a Floor tile", rel, p.ItemType, c)
				}
			}
			for kind, rects := range blocked {
				for _, b := range rects {
					if r.Overlaps(b) {
						t.Errorf("%s: %s %v overlaps the %s %v", rel, p.ItemType, r, kind, b)
					}
				}
			}
		}
	}
	want := map[string]int{"barrier kenney-isometric-farm.tmj": 1, "food noah-forest.tmj": 1}
	if len(count) != len(want) {
		t.Errorf("barriers and food = %v; want %v", count, want)
	}
	for key, n := range want {
		if count[key] != n {
			t.Errorf("%s = %d; want %d", key, count[key], n)
		}
	}
}

func TestDeepForestFoodIsNearTheWolfAndCanBeTaken(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseDeepForest); err != nil {
		t.Fatal(err)
	}
	session := world.NewSession()
	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	pickups := bodiesOf[*gameitems.FoodPickupItem](ctx)
	if len(pickups) != 1 {
		t.Fatalf("food pickups = %d; want 1", len(pickups))
	}
	food := pickups[0]
	for _, m := range scene.TilemapScene().Tilemap().GetAnimals() {
		vision, err := strconv.Atoi(m.Properties["vision_radius"])
		if err != nil {
			t.Fatalf("%s vision_radius: %v", m.ID, err)
		}
		fx, fy := food.GetPositionMin()
		// Noah takes the food from beside it, so leave room for his body too.
		if gap := math.Hypot(float64(m.X-fx), float64(m.Y-fy)); gap <= float64(vision+128) || gap > 640 {
			t.Errorf("food is %.0f px from %s; want near it but outside its vision (%d)", gap, m.ID, vision)
		}
	}
	if !newWalkGrid(t, ctx, scene, false).reaches(food.Position()) {
		t.Error("food is not reachable from the arrival spot")
	}

	before := session.Food()
	x, y := food.GetPositionMin()
	placePlayerFoot(scene.Player(), x, y+32)
	food.Interact(scene.Player())
	if got := session.Food(); got != before+gameitems.FoodPickupGain || !food.IsRemoved() {
		t.Errorf("food after pickup = %d, removed %v; want %d, true", got, food.IsRemoved(), before+gameitems.FoodPickupGain)
	}
}

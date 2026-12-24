package scene

import (
	"fmt"
	"image"
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/audio"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/enemies"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	"github.com/boilerplate/ebiten-template/internal/engine/render/camera"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
)

type TilemapScene struct {
	BaseScene
	tilemap      *tilemap.Tilemap
	cam          *camera.Controller
	cameraConfig CameraConfig
}

func NewTilemapScene(ctx *app.AppContext) *TilemapScene {
	scene := TilemapScene{
		cam: camera.NewController(0, 0),
	}
	scene.SetAppContext(ctx)
	return &scene
}

func (s *TilemapScene) SetCameraConfig(config CameraConfig) {
	s.cameraConfig = config
	s.cam.SetFollowing(config.Mode == CameraModeFollow)
}

func (s *TilemapScene) Update() error {
	s.cam.Update()
	return s.BaseScene.Update()
}

func (s *TilemapScene) Camera() *camera.Controller {
	return s.cam
}

func (s *TilemapScene) OnStart() {
	s.BaseScene.OnStart()

	// Load phases from context
	phase, err := s.TypedAppContext().PhaseManager.GetCurrentPhase()
	if err != nil {
		log.Fatalf("failed to get current phase: %v", err)
	}

	// Init tilemap
	tm, err := tilemap.LoadTilemap(s.TypedAppContext().Assets, phase.TilemapPath)
	if err != nil {
		log.Fatal(err)
	}
	s.tilemap = tm

	// Init space
	s.PhysicsSpace().SetTilemapDimensionsProvider(s)
}

func (s *TilemapScene) GetTilemapWidth() int {
	if s.tilemap != nil && len(s.tilemap.Layers) > 0 {
		return s.tilemap.Layers[0].Width * s.tilemap.Tilewidth
	}
	return config.Get().ScreenWidth
}

func (s *TilemapScene) GetTilemapHeight() int {
	if s.tilemap != nil && len(s.tilemap.Layers) > 0 {
		return s.tilemap.Layers[0].Height * s.tilemap.Tileheight
	}
	return config.Get().ScreenHeight
}

func (s *TilemapScene) GetCameraBounds() (image.Rectangle, bool) {
	if s.cam == nil || s.cam.Bounds() == nil {
		return image.Rectangle{}, false
	}
	return *s.cam.Bounds(), true
}

func (s *TilemapScene) Tilemap() *tilemap.Tilemap {
	return s.tilemap
}

func (s *TilemapScene) Audiomanager() audio.Manager {
	return s.TypedAppContext().AudioManager
}

// SpawnPosition resolves a named spawn marker, falling back to PlayerStart.
func (s *TilemapScene) SpawnPosition(name string) (x, y int, ok bool) {
	if s == nil || s.tilemap == nil {
		return 0, 0, false
	}
	return s.tilemap.ResolveSpawnPosition(name)
}

// SetPlayerStartPositionAt positions an actor at the resolved spawn marker
// (or PlayerStart fallback), aligning the actor's bottom with the map y.
func (s *TilemapScene) SetPlayerStartPositionAt(p actors.ActorEntity, name string) bool {
	if p == nil {
		return false
	}
	x, y, found := s.SpawnPosition(name)
	if !found {
		return false
	}
	actorHeight := p.Position().Dy()
	p.SetPosition(x, y-actorHeight)
	return true
}

func (s *TilemapScene) SetPlayerStartPosition(p actors.ActorEntity) {
	s.SetPlayerStartPositionAt(p, "")
}

func (s *TilemapScene) ResetTilemapImage() {
	s.Tilemap().ResetImage()
}

func InitEnemies[T actors.ActorEntity](s *TilemapScene, factory *enemies.EnemyFactory[T]) error {
	enemiesPos := s.Tilemap().GetEnemiesPositionID()

	for _, e := range enemiesPos {
		enemy, err := factory.Create(enemies.EnemyType(e.EnemyType), e.X, e.Y, e.ID)
		pos := enemy.Position()
		// Adjust Y so enemy's base aligns with obstacle top
		enemy.SetPosition(pos.Min.X, pos.Min.Y-(pos.Dy()-s.tilemap.Tileheight))
		if err != nil {
			return err
		}

		s.PhysicsSpace().AddBody(enemy)
		if s.TypedAppContext().ActorManager != nil {
			s.TypedAppContext().ActorManager.Register(enemy)
		}
	}

	return nil
}

func InitNPCs[T actors.ActorEntity](s *TilemapScene, factory *npcs.NpcFactory[T]) error {
	npcsPos := s.Tilemap().GetNpcsPositionID()

	for _, n := range npcsPos {
		npc, err := factory.Create(npcs.NpcType(n.NpcType), n.X, n.Y, n.ID)
		if err != nil {
			return err
		}
		if any(npc) == nil {
			continue
		}
		pos := npc.Position()
		// Adjust Y so npc's base aligns with obstacle top
		npc.SetPosition(pos.Min.X, pos.Min.Y-(pos.Dy()-s.tilemap.Tileheight))

		s.PhysicsSpace().AddBody(npc)
		if s.TypedAppContext().ActorManager != nil {
			s.TypedAppContext().ActorManager.Register(npc)
		}
	}

	return nil
}

func InitItems[T items.Item](s *TilemapScene, factory *items.ItemFactory[T]) error {
	itemsPos := s.Tilemap().GetItemsPositionID()

	for _, i := range itemsPos {
		created, err := factory.CreateArea(items.ItemType(i.ItemType), i.X, i.Y, i.Width, i.Height, i.ID)
		if err != nil {
			return err
		}

		for _, item := range created {
			item.SetID(fmt.Sprintf("ITEM_%v", item.ID()))
			s.PhysicsSpace().AddBody(item)
		}
	}

	return nil
}

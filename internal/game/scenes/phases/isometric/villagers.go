package gameisometricphase

import (
	"fmt"
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	enginescene "github.com/boilerplate/ebiten-template/internal/engine/scene"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

// spawnVillagers spawns 0..max random generic human NPCs from the villager
// data file for the current session location. Forest has no data entry, so it
// spawns none. Bad data or a failed NPC is logged and skipped.
func spawnVillagers(ctx *app.AppContext, ts *enginescene.TilemapScene, session *world.Session) {
	if ctx == nil || ts == nil || ts.PhysicsSpace() == nil || session == nil {
		return
	}
	location := string(session.CurrentLocation())
	data, err := gamenpcs.LoadVillagerData(ctx.Assets, gamenpcs.VillagerDataPath)
	if err != nil {
		log.Printf("skip villagers: %v", err)
		return
	}
	tm := ts.Tilemap()
	if tm == nil {
		return
	}
	markers := make([]gamenpcs.VillagerSpawnPoint, 0)
	for _, m := range tm.GetNpcSpawnPoints() {
		markers = append(markers, gamenpcs.VillagerSpawnPoint{X: m.X, Y: m.Y})
	}
	spawns := gamenpcs.PickVillagerSpawns(data, location, markers, gamenpcs.VillagerSeed(location))
	for i, sp := range spawns {
		id := fmt.Sprintf("villager_%s_%d", location, i)
		if ctx.ActorManager != nil {
			if _, exists := ctx.ActorManager.Find(id); exists {
				continue
			}
		}
		villager, err := gamenpcs.NewVillagerNPC(ctx, IsoConfig, gamenpcs.VillagerConfig{
			ID:    id,
			X:     sp.X,
			Y:     sp.Y,
			Lines: data.Lines,
			OnTalk: func(id string) {
				session.MarkNPCTalked(id)
			},
		})
		if err != nil {
			log.Printf("skip villager %q: %v", id, err)
			continue
		}
		ts.PhysicsSpace().AddBody(villager)
		if ctx.ActorManager != nil {
			ctx.ActorManager.Register(villager)
		}
	}
}

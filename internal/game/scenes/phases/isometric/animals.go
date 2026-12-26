package gameisometricphase

import (
	"image"
	"log"
	"math"
	"strings"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	gamehud "github.com/boilerplate/ebiten-template/internal/game/ui/hud"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
)

// Scene embeds the kit isometric phase scene and owns the game-layer animal
// runtime, so map animals can drive status labels and prompts without adding
// gameplay contracts to the kit.
type Scene struct {
	*isometricphasescene.IsoPhaseScene
	runtime        *animalRuntime
	throwCycleHeld bool
}

// animalNPC is the shared runtime view of a map-spawned animal actor.
type animalNPC interface {
	actors.ActorEntity
	body.Collidable
	Animal() *animals.Animal
	Interaction() *animals.Interaction
	CallPrompt(player body.Collidable) string
	Hint(player body.Collidable) string
	SetOnApproach(fn func())
	SetOnCapture(fn func())
	SetOnActivated(fn func())
	SetOnFrame(fn func(body.Collidable))
}

type mapAnimalEntry struct {
	id     string
	kind   string
	npc    animalNPC
	cow    bool
	farm   bool
	cancel func()
}

type pendingFoodLanding struct {
	x, y   int
	frames int
}

const (
	// foodLandingFrames matches the thrown food projectile flight lifetime.
	foodLandingFrames        = 36
	farmFallbackHorseOffsetX = -144
	farmFallbackGoatOffsetX  = 144
	farmFallbackWolfOffsetX  = -216
	farmMarkerWolfOffsetX    = -144

	tutorialCaptureFeedback  = "Great job! Dog captured!"
	tutorialActivateFeedback = "Tutorial complete! Your dog is your companion."
	tutorialFeedbackFrames   = 180
	animalLabelScreenMargin  = 32.0
	tutorialDogApproachDone  = "Approach the dog"
	tutorialDogCaptureLabel  = "Capture the dog [E]"
	tutorialDogActivateLabel = "Use it as companion [C]"
	tutorialDogReturnLabel   = "Return home to the farm"

	cowCaptureFeedback     = "Great job! Cow captured!"
	cowTutorialMoodTask    = "Watch the cow's mood"
	cowTutorialCaptureTask = "Capture the cow [E]"
	cowTutorialCallTask    = "Call the cow [F]"

	farmDogID  = world.DogCompanionID
	farmCowID  = world.CowMountID
	farmDogKey = "farm_dog"
	farmCowKey = "farm_cow"

	farmFallbackDogOffsetX = -72
	farmFallbackCowOffsetX = 72

	// F (call) and G (shout) play a short voice bleep on each fresh press.
	callSound  = "assets/audio/bleeps/bleep006.ogg"
	shoutSound = "assets/audio/bleeps/bleep019.ogg"
)

type animalRuntime struct {
	ctx                  *app.AppContext
	session              *world.Session
	cfg                  isometrickit.IsoConfig
	iso                  *isometricphasescene.IsoPhaseScene
	overlay              *animals.StatusOverlay
	entries              []*mapAnimalEntry
	dogTutorial          bool
	tutorialApproachDone bool
	cowTutorial          bool
	cowApproachDone      bool
	feedbackText         string
	feedbackFrames       int
	foodLandings         []pendingFoodLanding
	species              animals.SpeciesData
	areaLocation         world.Location
	callHeld             bool
	shoutHeld            bool
	activationTarget     *mapAnimalEntry
}

func newAnimalRuntime(
	ctx *app.AppContext,
	session *world.Session,
	cfg isometrickit.IsoConfig,
) *animalRuntime {
	overlay := animals.NewStatusOverlay(cfg, 0)
	overlay.SetAlwaysVisible(true)
	runtime := &animalRuntime{
		ctx:     ctx,
		session: session,
		cfg:     cfg,
		overlay: overlay,
	}
	if ctx != nil && ctx.Assets != nil {
		if data, err := animals.LoadSpeciesData(ctx.Assets, animals.SpeciesDataPath); err == nil {
			runtime.species = data
		} else {
			log.Printf("load species data: %v", err)
		}
	}
	if input.CommandsReader != nil {
		cmds := input.CommandsReader()
		runtime.callHeld = cmds.Call
		runtime.shoutHeld = cmds.Shout
	}
	return runtime
}

// initAnimals parses the map's Animals layer and creates one actor per valid
// marker. Malformed markers are logged and skipped. Active animals and the
// activated tutorial dog are suppressed so a single companion dog is
// session-spawned instead.
func (r *animalRuntime) initAnimals(ts *scene.TilemapScene, iso *isometricphasescene.IsoPhaseScene) {
	if r == nil {
		return
	}
	r.iso = iso
	if ts == nil || ts.Tilemap() == nil {
		return
	}
	var location world.Location
	if r.session != nil {
		location = r.session.CurrentLocation()
	}
	for _, marker := range ts.Tilemap().GetAnimals() {
		markerLocation := string(world.LocationAt(ts.Tilemap(), marker.X, marker.Y, location))
		spec, ok := gamenpcs.ParseMapAnimalMarker(marker, markerLocation)
		if !ok {
			log.Printf("skip malformed animal marker %q", marker.ID)
			continue
		}
		if r.hasEntry(spec.ID) {
			continue
		}
		if !r.session.WildAnimalUnlocked(animals.SpeciesID(spec.Kind), world.Location(spec.Location)) {
			continue
		}
		if r.session != nil {
			if r.session.AnimalHomed(spec.ID) || r.session.AnimalActive(spec.ID) {
				continue
			}
			if spec.ID == world.DogCompanionID &&
				r.session.Companion().Kind == world.CompanionDog {
				continue
			}
		}
		var npc animalNPC
		switch spec.Kind {
		case "cow", "horse", "goat":
			callCfg := gamenpcs.WildCowConfig{
				ID:              spec.ID,
				Location:        spec.Location,
				Name:            spec.Name,
				Kind:            spec.Kind,
				Behaviour:       spec.Behaviour,
				Use:             spec.Use,
				Rule:            spec.Rule,
				InteractRadius:  spec.InteractRadius,
				AwarenessRadius: spec.AwarenessRadius,
				SpookRadius:     spec.SpookRadius,
				ResetX:          spec.ResetX,
				ResetY:          spec.ResetY,
				X:               spec.X,
				Y:               spec.Y,
				Roam:            roamArea(ts.Tilemap(), spec.X, spec.Y),
			}
			if species, found := r.species.ByID(animals.SpeciesID(spec.Kind)); found {
				callCfg.RetreatDistance = species.Rule.CallRetreatDistance
			}
			switch spec.Kind {
			case "horse":
				horse, err := gamenpcs.NewWildHorseNPC(r.ctx, r.cfg, callCfg, r.session)
				if err != nil {
					log.Printf("create map animal %q: %v", spec.ID, err)
					continue
				}
				npc = horse
			case "goat":
				callCfg.FailureReaction = animals.FailureChargeKnockback
				goat, err := gamenpcs.NewWildGoatNPC(r.ctx, r.cfg, callCfg, r.session)
				if err != nil {
					log.Printf("create map animal %q: %v", spec.ID, err)
					continue
				}
				npc = goat
			default:
				callNPC, err := gamenpcs.NewWildCowNPC(r.ctx, r.cfg, callCfg, r.session)
				if err != nil {
					log.Printf("create map animal %q: %v", spec.ID, err)
					continue
				}
				npc = callNPC
			}
		case "wolf":
			wolf, err := gamenpcs.NewWildWolfNPC(r.ctx, r.cfg, gamenpcs.WildCowConfig{
				ID:             spec.ID,
				Location:       spec.Location,
				Name:           spec.Name,
				Behaviour:      spec.Behaviour,
				Use:            spec.Use,
				Rule:           spec.Rule,
				InteractRadius: spec.InteractRadius,
				VisionRadius:   spec.VisionRadius,
				CalmHoldFrames: spec.CalmHoldFrames,
				FoodSteps:      spec.FoodSteps,
				X:              spec.X,
				Y:              spec.Y,
			}, r.session)
			if err != nil {
				log.Printf("create map animal %q: %v", spec.ID, err)
				continue
			}
			npc = wolf
		default:
			dog, err := gamenpcs.NewWildDogNPC(r.ctx, r.cfg, gamenpcs.WildDogConfig{
				ID:           spec.ID,
				Location:     spec.Location,
				Behaviour:    spec.Behaviour,
				Use:          spec.Use,
				Rule:         spec.Rule,
				WanderRadius: spec.WanderRadius,
				X:            spec.X,
				Y:            spec.Y,
			}, r.session)
			if err != nil {
				log.Printf("create map animal %q: %v", spec.ID, err)
				continue
			}
			npc = dog
		}
		entry := &mapAnimalEntry{id: spec.ID, kind: spec.Kind, npc: npc, cow: spec.Kind == "cow"}
		entry.cancel = r.overlay.Track(npc.Animal(), npc)
		r.gateActivation(entry)
		r.entries = append(r.entries, entry)
		if spec.ID == world.DogCompanionID {
			r.dogTutorial = true
		}
		npc.SetOnFrame(func(player body.Collidable) {
			r.overlay.Update(player)
		})
		switch {
		case entry.cow:
			npc.SetOnApproach(func() {
				r.onCowApproach()
			})
			npc.SetOnCapture(func() {
				r.onCowCapture()
			})
		case spec.Kind == "dog":
			npc.SetOnApproach(func() {
				r.onDogApproach(entry)
			})
			npc.SetOnCapture(func() {
				r.onDogCapture()
			})
		case spec.Kind == "horse" || spec.Kind == "goat":
			npc.SetOnCapture(func() {
				r.onSpeciesCapture(spec.Kind)
			})
		}
		npc.SetOnActivated(func() {
			r.activate(entry, ts, iso)
		})
		ts.PhysicsSpace().AddBody(npc)
		if r.ctx != nil && r.ctx.ActorManager != nil {
			r.ctx.ActorManager.Register(npc)
		}
	}
}

// spawnFarmRoster creates one wandering owned animal per homed session record
// on the hub farm. It runs only in the hub; duplicate IDs already registered
// by the scene are skipped, and missing spawn markers use deterministic
// offsets near the player start.
func (r *animalRuntime) spawnFarmRoster(
	ts *scene.TilemapScene,
	iso *isometricphasescene.IsoPhaseScene,
	newlyHomed []world.AnimalRecord,
) {
	if r == nil || r.session == nil || r.session.CurrentLocation() != world.LocationHub {
		return
	}
	if r.ctx == nil || ts == nil || ts.Tilemap() == nil {
		return
	}
	tm := ts.Tilemap()
	for _, record := range r.session.HomedAnimals() {
		kind, ok := farmKindForRecord(record)
		if !ok {
			log.Printf("skip unknown farm animal %q", record.ID)
			continue
		}
		if r.session.AnimalActive(record.ID) {
			continue
		}
		if r.ctx.ActorManager != nil {
			if _, exists := r.ctx.ActorManager.Find(record.ID); exists {
				continue
			}
		}
		if r.hasEntry(record.ID) {
			continue
		}

		marker := farmDogKey
		offsetX := farmFallbackDogOffsetX
		// Horse, goat, and wolf share the cow and dog markers, so they spawn beside
		// the marker instead of on top of its owner.
		markerOffsetX := 0
		switch kind {
		case "cow":
			marker = farmCowKey
			offsetX = farmFallbackCowOffsetX
		case "horse":
			marker = farmCowKey
			offsetX = farmFallbackHorseOffsetX
			markerOffsetX = farmFallbackHorseOffsetX
		case "goat":
			marker = farmDogKey
			offsetX = farmFallbackGoatOffsetX
			markerOffsetX = farmFallbackGoatOffsetX
		case "wolf":
			marker = farmDogKey
			offsetX = farmFallbackWolfOffsetX
			markerOffsetX = farmMarkerWolfOffsetX
		}
		sx, sy, found := tm.GetSpawnPointPosition(marker)
		if found {
			sx += markerOffsetX
		} else {
			baseX, baseY := farmFallbackAnchor(tm, iso)
			sx, sy = baseX+offsetX, baseY
		}

		npc, err := gamenpcs.NewFarmAnimalNPC(r.ctx, r.cfg, gamenpcs.FarmAnimalConfig{
			ID:       record.ID,
			Name:     kind,
			Kind:     kind,
			Use:      record.Use,
			Location: string(record.Location),
			X:        sx,
			Y:        sy,
		}, r.session)
		if err != nil {
			log.Printf("create farm animal %q: %v", record.ID, err)
			continue
		}
		entry := &mapAnimalEntry{id: record.ID, kind: kind, npc: npc, farm: true}
		entry.cancel = r.overlay.Track(npc.Animal(), npc)
		r.gateActivation(entry)
		r.entries = append(r.entries, entry)
		npc.SetOnFrame(func(player body.Collidable) {
			r.overlay.Update(player)
		})
		npc.SetOnActivated(func() {
			r.activate(entry, ts, iso)
		})
		ts.PhysicsSpace().AddBody(npc)
		if r.ctx.ActorManager != nil {
			r.ctx.ActorManager.Register(npc)
		}
	}
	r.onFarmHomecoming(newlyHomed)
}

// enterFarm applies hub arrival in the combined walkable map without swapping
// scenes: stale wild actors are removed, the owned roster spawns, newly
// unlocked forest animals appear, and villagers join when the scene started in
// the forest.
func (r *animalRuntime) enterFarm(
	ts *scene.TilemapScene,
	iso *isometricphasescene.IsoPhaseScene,
	newlyHomed []world.AnimalRecord,
) {
	if r == nil || r.session == nil {
		return
	}
	r.removeCompanion(ts)
	syncMountedPlayer(r.session, iso, r)
	r.pruneDepartedWildEntries(ts)
	r.spawnFarmRoster(ts, iso, newlyHomed)
	r.initAnimals(ts, iso)
	spawnVillagers(r.ctx, ts, r.session)
}

// pruneDepartedWildEntries drops wild map actors that are now homed or whose
// un-homed capture was reset on farm arrival, freeing their IDs for the farm
// roster or a fresh wild respawn.
func (r *animalRuntime) pruneDepartedWildEntries(ts *scene.TilemapScene) {
	if r == nil || r.session == nil {
		return
	}
	var space body.BodiesSpace
	if ts != nil {
		space = ts.PhysicsSpace()
	}
	if space == nil && r.ctx != nil {
		space = r.ctx.Space
	}
	kept := make([]*mapAnimalEntry, 0, len(r.entries))
	for _, entry := range r.entries {
		if entry == nil {
			continue
		}
		if entry.farm {
			kept = append(kept, entry)
			continue
		}
		remove := r.session.AnimalHomed(entry.id)
		if !remove && entry.npc != nil && entry.npc.Animal() != nil {
			_, recorded := r.session.AnimalRecord(entry.id)
			remove = !recorded && entry.npc.Animal().Lifecycle() == animals.LifecycleCaptured
		}
		if !remove {
			kept = append(kept, entry)
			continue
		}
		if entry.cancel != nil {
			entry.cancel()
			entry.cancel = nil
		}
		if entry.npc != nil {
			if space != nil {
				space.RemoveBody(entry.npc)
			}
			if r.ctx != nil && r.ctx.ActorManager != nil {
				r.ctx.ActorManager.Unregister(entry.npc)
			}
		}
	}
	r.entries = kept
}

func farmKindForRecord(record world.AnimalRecord) (string, bool) {
	species, ok := animals.SpeciesForAnimalID(record.ID)
	if !ok {
		return "", false
	}
	switch species {
	case animals.SpeciesDog, animals.SpeciesCow, animals.SpeciesHorse, animals.SpeciesGoat,
		animals.SpeciesWolf:
		return string(species), true
	default:
		return "", false
	}
}

// onSpeciesCapture shows the feedback banner for a captured horse or goat.
func (r *animalRuntime) onSpeciesCapture(kind string) {
	if r == nil {
		return
	}
	r.feedbackText = "Great job! " + capitalize(kind) + " captured!"
	r.feedbackFrames = tutorialFeedbackFrames
}

func farmFallbackAnchor(tm interface{ GetPlayerStartPosition() (int, int, bool) }, iso *isometricphasescene.IsoPhaseScene) (int, int) {
	if iso != nil && iso.Player() != nil {
		return iso.Player().GetPositionMin()
	}
	if tm != nil {
		if x, y, ok := tm.GetPlayerStartPosition(); ok {
			return x, y
		}
	}
	return 0, 0
}

func (r *animalRuntime) hasEntry(id string) bool {
	for _, entry := range r.entries {
		if entry != nil && entry.id == id {
			return true
		}
	}
	return false
}

// onFarmHomecoming shows a one-shot dialogue and banner naming the animals that
// just came home. The dog is left out: it has its own tutorial feedback.
func (r *animalRuntime) onFarmHomecoming(newlyHomed []world.AnimalRecord) {
	var kinds []string
	for _, record := range newlyHomed {
		if kind, ok := farmKindForRecord(record); ok && kind != "dog" {
			kinds = append(kinds, kind)
		}
	}
	if len(kinds) == 0 {
		return
	}
	names := joinNames(kinds)
	title, body := "The "+names+" is home!", "It will stay on the farm now."
	if len(kinds) > 1 {
		title, body = "The "+names+" are home!", "They will stay on the farm now."
	}
	if r.ctx != nil && r.ctx.DialogueManager != nil {
		r.ctx.DialogueManager.ShowMessages([]string{title, body}, "bottom", 0)
	}
	r.feedbackText = capitalize(names) + " joined the farm!"
	r.feedbackFrames = tutorialFeedbackFrames
}

// joinNames lists names as "a", "a and b", or "a, b and c".
func joinNames(names []string) string {
	last := len(names) - 1
	if last <= 0 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

func capitalize(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// companionHasRole reports whether the session's active companion belongs to a
// species with the requested utility role.
func (r *animalRuntime) companionHasRole(role animals.Role) bool {
	if r == nil || r.session == nil {
		return false
	}
	slot := r.session.Companion()
	if slot.Kind != world.CompanionAnimal || !r.session.AnimalActive(slot.AnimalID) {
		return false
	}
	id, ok := animals.SpeciesForAnimalID(slot.AnimalID)
	if !ok {
		return false
	}
	species, found := r.species.ByID(id)
	return found && species.HasRole(role)
}

// removeCompanion clears the active companion follower (dog or goat) when
// another animal takes the single active slot. Farm animals and wild map animals are
// different actor types, so they are never touched.
func (r *animalRuntime) removeCompanion(ts *scene.TilemapScene) {
	if r == nil {
		return
	}
	var space body.BodiesSpace
	if ts != nil {
		space = ts.PhysicsSpace()
	}
	if space == nil && r.ctx != nil {
		space = r.ctx.Space
	}
	if space != nil {
		var dogs []*gamenpcs.DogCompanion
		for _, b := range space.Bodies() {
			dog, ok := b.(*gamenpcs.DogCompanion)
			if ok && dog.ID() != "" {
				dogs = append(dogs, dog)
			}
		}
		for _, dog := range dogs {
			space.RemoveBody(dog)
			if r.ctx != nil && r.ctx.ActorManager != nil {
				r.ctx.ActorManager.Unregister(dog)
			}
		}
	}
	if space == nil && r.ctx != nil && r.ctx.ActorManager != nil {
		if actor, found := r.ctx.ActorManager.Find(world.DogCompanionID); found {
			if _, isCompanion := actor.(*gamenpcs.DogCompanion); isCompanion {
				r.ctx.ActorManager.Unregister(actor)
			}
		}
	}
}

// onCowApproach shows the cow tutorial dialogue the first time Noah enters the
// cow's awareness radius.
func (r *animalRuntime) onCowApproach() {
	if r == nil {
		return
	}
	r.cowTutorial = true
	r.cowApproachDone = true
	if r.ctx == nil || r.ctx.DialogueManager == nil {
		return
	}
	r.ctx.DialogueManager.ShowMessages([]string{
		"A skittish cow. It stays calm while you are far.",
		"Walk in slowly and press F to call it calm.",
		"Press G to shout. Fast moves or getting too close scare it.",
		"When it is tame, walk up and press E to capture it.",
	}, "bottom", 0)
}

// onCowCapture shows the capture reward banner and hides cow tutorial rows.
func (r *animalRuntime) onCowCapture() {
	if r == nil {
		return
	}
	r.cowTutorial = false
	r.feedbackText = cowCaptureFeedback
	r.feedbackFrames = tutorialFeedbackFrames
}

// onDogApproach shows the tutorial speech when Noah first gets close to the
// dog. A wild dog teaches capture; a captured dog teaches activation.
func (r *animalRuntime) onDogApproach(entry *mapAnimalEntry) {
	if r == nil || entry == nil || entry.npc == nil {
		return
	}
	r.tutorialApproachDone = true
	if r.ctx == nil || r.ctx.DialogueManager == nil {
		return
	}
	if entry.npc.Animal().Lifecycle() == animals.LifecycleWild {
		r.ctx.DialogueManager.ShowMessages([]string{
			"A docile dog! It looks friendly.",
			"Press E to capture it.",
		}, "bottom", 0)
		return
	}
	if r.session == nil || r.session.AnimalActive(world.DogCompanionID) {
		return
	}
	r.ctx.DialogueManager.ShowMessages([]string{
		"Your dog is captured.",
		"Press C to activate it as your companion.",
	}, "bottom", 0)
}

// onDogCapture shows capture feedback, the follow-up companion tutorial, and a
// positive reward banner.
func (r *animalRuntime) onDogCapture() {
	if r == nil {
		return
	}
	r.feedbackText = tutorialCaptureFeedback
	r.feedbackFrames = tutorialFeedbackFrames
	if r.ctx != nil && r.ctx.DialogueManager != nil {
		r.ctx.DialogueManager.ShowMessages([]string{
			"You captured the dog!",
			"Get close and press C to use it as your companion.",
		}, "bottom", 0)
	}
}

// roamArea returns the camera area around a map point, or an empty rectangle
// when there is none. A wild animal stays in it, so a forest animal that walks
// away cannot end up on the farm.
func roamArea(tm *tilemap.Tilemap, x, y int) image.Rectangle {
	if tm == nil {
		return image.Rectangle{}
	}
	for _, area := range tm.GetCameraAreas() {
		r := image.Rect(area.X, area.Y, area.X+area.Width, area.Y+area.Height)
		if image.Pt(x, y).In(r) {
			return r
		}
	}
	return image.Rectangle{}
}

// scheduleFoodLanding queues a food-landed event for the projectile landing
// frame. The runtime ticks it with frame counters, not wall clock.
func (r *animalRuntime) scheduleFoodLanding(x, y int) {
	if r == nil {
		return
	}
	r.foodLandings = append(r.foodLandings, pendingFoodLanding{x: x, y: y, frames: foodLandingFrames})
}

// update plays the call/shout voice sounds on fresh presses, then advances
// timed tutorial feedback and pending food landings. Scenes call it once per
// frame. Food landings hold while gameplay is halted, because the thrown food
// projectile holds too.
func (r *animalRuntime) update(halted bool) {
	if r == nil {
		return
	}
	r.updateVocalSounds()
	if r.feedbackFrames > 0 {
		r.feedbackFrames--
		if r.feedbackFrames == 0 {
			r.feedbackText = ""
		}
	}
	if halted {
		return
	}
	for i := 0; i < len(r.foodLandings); {
		landing := &r.foodLandings[i]
		landing.frames--
		if landing.frames > 0 {
			i++
			continue
		}
		x, y := landing.x, landing.y
		if r.ctx != nil && r.ctx.EventManager != nil {
			r.ctx.EventManager.Publish(animals.FoodLandedEvent{X: x, Y: y})
		}
		for _, entry := range r.entries {
			if listener, ok := entry.npc.(interface{ OnFoodLanded(x, y int) }); ok {
				listener.OnFoodLanded(x, y)
			}
		}
		r.foodLandings = append(r.foodLandings[:i], r.foodLandings[i+1:]...)
	}
}

// updateVocalSounds plays the call sound on a fresh F press and the shout sound
// on a fresh G press, so holding a key does not repeat the sound.
func (r *animalRuntime) updateVocalSounds() {
	if input.CommandsReader == nil {
		return
	}
	cmds := input.CommandsReader()
	callEdge := cmds.Call && !r.callHeld
	shoutEdge := cmds.Shout && !r.shoutHeld
	r.callHeld = cmds.Call
	r.shoutHeld = cmds.Shout
	if callEdge {
		r.playSound(callSound)
	}
	if shoutEdge {
		r.playSound(shoutSound)
	}
}

func (r *animalRuntime) playSound(path string) {
	if r == nil || r.ctx == nil || r.ctx.AudioManager == nil {
		return
	}
	r.ctx.AudioManager.PlaySound(path)
}

// tutorialTasks returns the current tutorial mission rows. Once all missions
// complete, the list disappears. Activation is tracked separately from the
// current active slot so homing the dog and clearing active at the farm does
// not reopen a completed mission.
func (r *animalRuntime) tutorialTasks() []gamehud.TutorialTask {
	if r == nil || r.session == nil {
		return nil
	}
	var tasks []gamehud.TutorialTask
	captured := r.session.AnimalCaptured(world.DogCompanionID)
	activated := r.session.AnimalActivated(world.DogCompanionID)
	homed := r.session.AnimalHomed(world.DogCompanionID)
	if r.dogTutorial || captured || activated || homed {
		record, _ := r.session.AnimalRecord(world.DogCompanionID)
		returned := homed && record.Location == world.LocationHub
		approach := r.tutorialApproachDone || captured || activated || homed
		if !approach || !captured || !activated || !returned {
			tasks = []gamehud.TutorialTask{
				{Label: tutorialDogApproachDone, Done: approach},
				{Label: tutorialDogCaptureLabel, Done: captured},
				{Label: tutorialDogActivateLabel, Done: activated},
				{Label: tutorialDogReturnLabel, Done: returned},
			}
		}
	}
	tasks = append(tasks, r.cowTutorialTasks()...)
	return tasks
}

// cowTutorialTasks returns the cow tutorial rows while the cow tutorial is
// active and the cow is still wild.
func (r *animalRuntime) cowTutorialTasks() []gamehud.TutorialTask {
	if r == nil || !r.cowTutorial {
		return nil
	}
	for _, entry := range r.entries {
		if entry == nil || !entry.cow || entry.npc == nil {
			continue
		}
		animal := entry.npc.Animal()
		if animal == nil || animal.Lifecycle() == animals.LifecycleCaptured {
			return nil
		}
		report := animal.Progress()
		return []gamehud.TutorialTask{
			{Label: cowTutorialMoodTask, Done: r.cowApproachDone},
			{Label: cowTutorialCallTask, Done: report.Complete},
			{Label: cowTutorialCaptureTask, Done: false},
		}
	}
	return nil
}

// tutorialBanner returns the active reward banner text.
func (r *animalRuntime) tutorialBanner() (string, bool) {
	if r == nil || r.feedbackFrames <= 0 || r.feedbackText == "" {
		return "", false
	}
	return r.feedbackText, true
}

// activate swaps the wild map dog for the session companion.
func (r *animalRuntime) activate(
	entry *mapAnimalEntry,
	ts *scene.TilemapScene,
	iso *isometricphasescene.IsoPhaseScene,
) {
	if r == nil || entry == nil {
		return
	}
	if entry.id == world.DogCompanionID {
		r.feedbackText = tutorialActivateFeedback
		r.feedbackFrames = tutorialFeedbackFrames
	}
	if entry.cancel != nil {
		entry.cancel()
		entry.cancel = nil
	}
	for idx, existing := range r.entries {
		if existing == entry {
			r.entries = append(r.entries[:idx], r.entries[idx+1:]...)
			break
		}
	}
	npc := entry.npc
	var space body.BodiesSpace
	if ts != nil {
		space = ts.PhysicsSpace()
	}
	if space == nil && r.ctx != nil {
		space = r.ctx.Space
	}
	if npc != nil {
		if space != nil {
			space.RemoveBody(npc)
		}
		if r.ctx != nil && r.ctx.ActorManager != nil {
			r.ctx.ActorManager.Unregister(npc)
		}
	}

	use := animals.UseNone
	if r.session != nil {
		if record, ok := r.session.AnimalRecord(entry.id); ok {
			use = record.Use
		}
	}
	if use == animals.UseMount {
		r.removeCompanion(ts)
		syncMountedPlayer(r.session, iso, r)
		if r.session != nil && r.session.CurrentLocation() == world.LocationHub {
			// The farm roster keeps every inactive owned animal visible:
			// replacing a companion dog with the mount (or another active
			// choice) restores the now-inactive animal to the farm.
			r.spawnFarmRoster(ts, iso, nil)
		}
		return
	}
	if use == animals.UseCompanion && (entry.id == world.DogCompanionID || entry.kind == "goat") {
		r.removeCompanion(ts)
		if ts != nil && iso != nil {
			spawnCompanion(r.ctx, ts, r.session, iso)
		}
		syncMountedPlayer(r.session, iso, r)
		if r.session != nil && r.session.CurrentLocation() == world.LocationHub {
			r.spawnFarmRoster(ts, iso, nil)
		}
	}
}

func (r *animalRuntime) playerCollidable() body.Collidable {
	if r == nil || r.iso == nil {
		return nil
	}
	player := r.iso.Player()
	if player == nil {
		return nil
	}
	return player
}

func (r *animalRuntime) capturePrompt() (string, bool) {
	if r == nil {
		return "", false
	}
	player := r.playerCollidable()
	for _, entry := range r.entries {
		if entry == nil || entry.npc == nil {
			continue
		}
		if prompt := entry.npc.Interaction().CapturePrompt(player); prompt != "" {
			return prompt, true
		}
	}
	return "", false
}

func (r *animalRuntime) callPrompt() (string, bool) {
	if r == nil {
		return "", false
	}
	player := r.playerCollidable()
	for _, entry := range r.entries {
		if entry == nil || entry.npc == nil {
			continue
		}
		if prompt := entry.npc.CallPrompt(player); prompt != "" {
			return prompt, true
		}
	}
	return "", false
}

func (r *animalRuntime) hint() (string, bool) {
	if r == nil {
		return "", false
	}
	player := r.playerCollidable()
	for _, entry := range r.entries {
		if entry == nil || entry.npc == nil {
			continue
		}
		if hint := entry.npc.Hint(player); hint != "" {
			return hint, true
		}
	}
	return "", false
}

// companionPrompt returns the prompt of the animal that the companion key would
// activate, so the prompt always matches the result of the press.
func (r *animalRuntime) companionPrompt() (string, bool) {
	entry := r.nearestActivatable()
	if entry == nil {
		return "", false
	}
	return entry.npc.Interaction().CompanionPrompt(r.playerCollidable()), true
}

// nearestActivatable returns the closest animal in range that the companion key
// can activate, or nil.
func (r *animalRuntime) nearestActivatable() *mapAnimalEntry {
	if r == nil {
		return nil
	}
	player := r.playerCollidable()
	var nearest *mapAnimalEntry
	best := math.Inf(1)
	for _, entry := range r.entries {
		if entry == nil || entry.npc == nil {
			continue
		}
		interaction := entry.npc.Interaction()
		if interaction.CompanionPrompt(player) == "" {
			continue
		}
		if dist := interaction.DistanceTo(player); dist < best {
			nearest, best = entry, dist
		}
	}
	return nearest
}

// selectActivationTarget picks the one animal that may answer the companion key
// this frame. It runs before the actors update, so activating the target cannot
// promote the next animal within the same press.
func (r *animalRuntime) selectActivationTarget() {
	if r == nil {
		return
	}
	r.activationTarget = r.nearestActivatable()
}

func (r *animalRuntime) gateActivation(entry *mapAnimalEntry) {
	entry.npc.Interaction().SetActivationGate(func() bool {
		return r.activationTarget == entry
	})
}

func (r *animalRuntime) statusLabels() []gamehud.AnimalStatusLabel {
	if r == nil || r.overlay == nil {
		return nil
	}
	statuses := r.overlay.Labels()
	if len(statuses) == 0 {
		return nil
	}
	width, height := r.screenSize()
	labels := make([]gamehud.AnimalStatusLabel, 0, len(statuses))
	for _, st := range statuses {
		sx, sy := r.cfg.WorldToScreenF(float64(st.WorldX), float64(st.WorldY), 0)
		if r.iso != nil {
			if cam := r.iso.Camera(); cam != nil {
				sx, sy = cam.Kamera().ApplyCameraTransformToPoint(sx, sy)
			}
		}
		if !screenPointVisible(sx, sy, width, height) {
			continue
		}
		labels = append(labels, gamehud.AnimalStatusLabel{
			X:    float32(sx),
			Y:    float32(sy),
			Text: st.Text,
		})
	}
	return labels
}

func (r *animalRuntime) screenSize() (width, height float64) {
	if r != nil && r.iso != nil {
		if cam := r.iso.Camera(); cam != nil {
			width, height = cam.Width(), cam.Height()
		}
	}
	if width <= 0 || height <= 0 {
		cfg := config.Get()
		width, height = float64(cfg.ScreenWidth), float64(cfg.ScreenHeight)
	}
	return width, height
}

func screenPointVisible(sx, sy, width, height float64) bool {
	if width <= 0 || height <= 0 {
		return true
	}
	return sx >= -animalLabelScreenMargin && sx <= width+animalLabelScreenMargin &&
		sy >= -animalLabelScreenMargin && sy <= height+animalLabelScreenMargin
}

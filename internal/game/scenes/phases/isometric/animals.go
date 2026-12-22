package gameisometricphase

import (
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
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
	runtime *animalRuntime
}

type mapAnimalEntry struct {
	id     string
	npc    *gamenpcs.WildDogNPC
	cancel func()
}

const (
	tutorialCaptureFeedback  = "Great job! Dog captured!"
	tutorialActivateFeedback = "Tutorial complete! Your dog is your companion."
	tutorialFeedbackFrames   = 180
	animalLabelScreenMargin  = 32.0
	tutorialDogApproachDone  = "Approach the dog"
	tutorialDogCaptureLabel  = "Capture the dog [E]"
	tutorialDogActivateLabel = "Use it as companion [C]"
	tutorialDogReturnLabel   = "Return home to the farm"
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
	feedbackText         string
	feedbackFrames       int
}

func newAnimalRuntime(
	ctx *app.AppContext,
	session *world.Session,
	cfg isometrickit.IsoConfig,
) *animalRuntime {
	overlay := animals.NewStatusOverlay(cfg, 0)
	overlay.SetAlwaysVisible(true)
	return &animalRuntime{
		ctx:     ctx,
		session: session,
		cfg:     cfg,
		overlay: overlay,
	}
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
	location := ""
	if r.session != nil {
		location = string(r.session.CurrentLocation())
	}
	for _, marker := range ts.Tilemap().GetAnimals() {
		spec, ok := gamenpcs.ParseMapAnimalMarker(marker, location)
		if !ok {
			log.Printf("skip malformed animal marker %q", marker.ID)
			continue
		}
		if r.session != nil {
			if r.session.AnimalActive(spec.ID) {
				continue
			}
			if spec.ID == world.DogCompanionID &&
				r.session.Companion().Kind == world.CompanionDog {
				continue
			}
		}
		npc, err := gamenpcs.NewWildDogNPC(r.ctx, r.cfg, gamenpcs.WildDogConfig{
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
		entry := &mapAnimalEntry{id: spec.ID, npc: npc}
		entry.cancel = r.overlay.Track(npc.Animal(), npc)
		r.entries = append(r.entries, entry)
		if spec.ID == world.DogCompanionID {
			r.dogTutorial = true
		}
		npc.SetOnFrame(func(player body.Collidable) {
			r.overlay.Update(player)
		})
		npc.SetOnApproach(func() {
			r.onDogApproach(entry)
		})
		npc.SetOnCapture(func() {
			r.onDogCapture()
		})
		npc.SetOnActivated(func() {
			r.activate(entry, ts, iso)
		})
		ts.PhysicsSpace().AddBody(npc)
		if r.ctx != nil && r.ctx.ActorManager != nil {
			r.ctx.ActorManager.Register(npc)
		}
	}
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

// update advances timed tutorial feedback. Scenes call it once per frame.
func (r *animalRuntime) update() {
	if r == nil || r.feedbackFrames <= 0 {
		return
	}
	r.feedbackFrames--
	if r.feedbackFrames == 0 {
		r.feedbackText = ""
	}
}

// tutorialTasks returns the current tutorial mission rows. Once all missions
// complete, the list disappears.
func (r *animalRuntime) tutorialTasks() []gamehud.TutorialTask {
	if r == nil || r.session == nil {
		return nil
	}
	captured := r.session.AnimalCaptured(world.DogCompanionID)
	active := r.session.AnimalActive(world.DogCompanionID)
	if !r.dogTutorial && !captured && !active {
		return nil
	}
	record, _ := r.session.AnimalRecord(world.DogCompanionID)
	returned := active && record.Location == world.LocationHub
	approach := r.tutorialApproachDone || captured || active
	if approach && captured && active && returned {
		return nil
	}
	return []gamehud.TutorialTask{
		{Label: tutorialDogApproachDone, Done: approach},
		{Label: tutorialDogCaptureLabel, Done: captured},
		{Label: tutorialDogActivateLabel, Done: active},
		{Label: tutorialDogReturnLabel, Done: returned},
	}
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
	if ts != nil && iso != nil {
		spawnCompanion(r.ctx, ts, r.session, iso)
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

func (r *animalRuntime) companionPrompt() (string, bool) {
	if r == nil {
		return "", false
	}
	player := r.playerCollidable()
	for _, entry := range r.entries {
		if entry == nil || entry.npc == nil {
			continue
		}
		if prompt := entry.npc.Interaction().CompanionPrompt(player); prompt != "" {
			return prompt, true
		}
	}
	return "", false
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

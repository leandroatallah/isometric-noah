package animals

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
)

// SpeciesDataPath is the file that defines the animal roster.
const SpeciesDataPath = "assets/entities/animals/species.json"

// SpeciesID is the stable key for one animal species.
type SpeciesID string

const (
	// SpeciesDog is Noah's automatic-rule companion species.
	SpeciesDog SpeciesID = "dog"
	// SpeciesCow is the slow mount species with the call/shout mood rule.
	SpeciesCow SpeciesID = "cow"
	// SpeciesHorse is the fast mount species with the call/shout mood rule.
	SpeciesHorse SpeciesID = "horse"
	// SpeciesGoat is the companion species with the barrier_breaker role.
	SpeciesGoat SpeciesID = "goat"
	// SpeciesWolf is the capture-only offer-food species.
	SpeciesWolf SpeciesID = "wolf"
)

// SpeciesForAnimalID returns the species prefix of a stable animal ID such as
// "horse_0". It reports false when the prefix is not a known species.
func SpeciesForAnimalID(id string) (SpeciesID, bool) {
	prefix := id
	for i := 0; i < len(id); i++ {
		if id[i] == '_' {
			prefix = id[:i]
			break
		}
	}
	species := SpeciesID(prefix)
	if !species.Valid() {
		return "", false
	}
	return species, true
}

// Valid reports whether the ID is one of the known species.
func (id SpeciesID) Valid() bool {
	switch id {
	case SpeciesDog, SpeciesCow, SpeciesHorse, SpeciesGoat, SpeciesWolf:
		return true
	default:
		return false
	}
}

// Role is a shared utility role that an animal species can grant.
type Role string

const (
	// RoleNone means the species has no shared utility role.
	RoleNone Role = "none"
	// RoleBarrierBreaker lets an active companion break barrier objects.
	RoleBarrierBreaker Role = "barrier_breaker"
)

// Valid reports whether the role is known.
func (r Role) Valid() bool {
	switch r {
	case RoleNone, RoleBarrierBreaker:
		return true
	default:
		return false
	}
}

// TamingRuleKind is the taming rule family a species uses.
type TamingRuleKind string

const (
	// TamingRuleAutomatic completes with no puzzle steps.
	TamingRuleAutomatic TamingRuleKind = "automatic"
	// TamingRuleCallShoutMood uses call/shout mood calming.
	TamingRuleCallShoutMood TamingRuleKind = "call_shout_mood"
	// TamingRuleOfferFood uses repeated food offers.
	TamingRuleOfferFood TamingRuleKind = "offer_food"
)

// Valid reports whether the taming rule kind is known.
func (k TamingRuleKind) Valid() bool {
	switch k {
	case TamingRuleAutomatic, TamingRuleCallShoutMood, TamingRuleOfferFood:
		return true
	default:
		return false
	}
}

// FailureReaction is what a species does when a taming attempt fails.
type FailureReaction string

const (
	// FailureKnockback pushes Noah back and resets the attempt.
	FailureKnockback FailureReaction = "knockback"
	// FailureChargeKnockback charges Noah, pushes him back, and resets.
	FailureChargeKnockback FailureReaction = "charge_knockback"
)

// Valid reports whether the failure reaction is known.
func (f FailureReaction) Valid() bool {
	switch f {
	case FailureKnockback, FailureChargeKnockback:
		return true
	default:
		return false
	}
}

// CallMove is how a species moves after a calm call.
type CallMove string

const (
	// CallMoveRetreatReturn walks away and returns to the reset point.
	CallMoveRetreatReturn CallMove = "retreat_return"
	// CallMoveAvoid moves away from Noah in the avoid state.
	CallMoveAvoid CallMove = "avoid"
	// CallMoveNone means the species has no call-move behaviour.
	CallMoveNone CallMove = "none"
)

// Valid reports whether the call-move style is known.
func (m CallMove) Valid() bool {
	switch m {
	case CallMoveRetreatReturn, CallMoveAvoid, CallMoveNone:
		return true
	default:
		return false
	}
}

// SpeciesRule holds the per-species taming rule values.
type SpeciesRule struct {
	InteractRadius  int             `json:"interact_radius"`
	AwarenessRadius int             `json:"awareness_radius"`
	SpookRadius     int             `json:"spook_radius"`
	CallSteps       int             `json:"call_steps"`
	FailureReaction FailureReaction `json:"failure_reaction"`
	CallMove        CallMove        `json:"call_move"`
}

// Species is one animal roster entry from species.json.
type Species struct {
	ID             SpeciesID      `json:"id"`
	Name           string         `json:"name"`
	Entity         string         `json:"entity"`
	Use            UseKind        `json:"use"`
	Role           Role           `json:"role"`
	TamingRule     TamingRuleKind `json:"taming_rule"`
	Variant        string         `json:"variant"`
	Behaviour      Behaviour      `json:"behaviour"`
	MountSpeed     float64        `json:"mount_speed"`
	FoodSteps      int            `json:"food_steps"`
	VisionRadius   int            `json:"vision_radius"`
	CalmHoldFrames int            `json:"calm_hold_frames"`
	Rule           SpeciesRule    `json:"rule"`
}

// SpeciesData is the parsed species.json content.
type SpeciesData struct {
	Species []Species `json:"species"`
}

// LoadSpeciesData reads, parses, and validates the species roster file.
// Every error names the offending species when the ID is known.
func LoadSpeciesData(fsys fs.FS, path string) (SpeciesData, error) {
	raw, err := fs.ReadFile(fsys, path)
	if err != nil {
		return SpeciesData{}, err
	}
	var data SpeciesData
	if err := json.Unmarshal(raw, &data); err != nil {
		return SpeciesData{}, fmt.Errorf("species data: %w", err)
	}
	if len(data.Species) == 0 {
		return SpeciesData{}, fmt.Errorf("species data: species must not be empty")
	}
	seen := make(map[SpeciesID]bool, len(data.Species))
	for i := range data.Species {
		entry := &data.Species[i]
		if err := validateSpecies(entry, i); err != nil {
			return SpeciesData{}, err
		}
		if seen[entry.ID] {
			return SpeciesData{}, fmt.Errorf("species data %q: duplicate id", entry.ID)
		}
		seen[entry.ID] = true
	}
	return data, nil
}

func validateSpecies(s *Species, index int) error {
	if strings.TrimSpace(string(s.ID)) == "" {
		return fmt.Errorf("species data entry %d: missing id", index)
	}
	fail := func(format string, args ...any) error {
		return fmt.Errorf("species data %q: %s", s.ID, fmt.Sprintf(format, args...))
	}
	if !s.ID.Valid() {
		return fail("unknown id")
	}
	if strings.TrimSpace(s.Name) == "" {
		return fail("missing name")
	}
	if strings.TrimSpace(s.Entity) == "" {
		return fail("missing entity")
	}
	if s.Use == "" {
		return fail("missing use")
	}
	if !s.Use.Valid() {
		return fail("invalid use %q", s.Use)
	}
	if strings.TrimSpace(string(s.Role)) == "" {
		s.Role = RoleNone
	}
	if !s.Role.Valid() {
		return fail("invalid role %q", s.Role)
	}
	if s.TamingRule == "" {
		return fail("missing taming_rule")
	}
	if !s.TamingRule.Valid() {
		return fail("invalid taming_rule %q", s.TamingRule)
	}
	if s.Behaviour == "" {
		return fail("missing behaviour")
	}
	if !s.Behaviour.Valid() {
		return fail("invalid behaviour %q", s.Behaviour)
	}
	if s.MountSpeed < 0 {
		return fail("invalid mount_speed %v", s.MountSpeed)
	}
	if s.Use == UseMount && s.MountSpeed <= 0 {
		return fail("mount_speed must be positive for mount use")
	}
	if s.Use != UseMount && s.MountSpeed != 0 {
		return fail("mount_speed must be 0 for non-mount use")
	}
	if s.Role == RoleBarrierBreaker && s.Use != UseCompanion {
		return fail("role %q requires companion use", s.Role)
	}
	if s.FoodSteps < 0 || s.VisionRadius < 0 || s.CalmHoldFrames < 0 {
		return fail("wolf values must not be negative")
	}
	if s.Rule.InteractRadius < 0 || s.Rule.AwarenessRadius < 0 || s.Rule.SpookRadius < 0 || s.Rule.CallSteps < 0 {
		return fail("rule values must not be negative")
	}
	if s.Rule.FailureReaction != "" && !s.Rule.FailureReaction.Valid() {
		return fail("invalid failure_reaction %q", s.Rule.FailureReaction)
	}
	if s.Rule.CallMove != "" && !s.Rule.CallMove.Valid() {
		return fail("invalid call_move %q", s.Rule.CallMove)
	}
	switch s.TamingRule {
	case TamingRuleCallShoutMood:
		if strings.TrimSpace(s.Variant) == "" {
			return fail("missing variant for call_shout_mood")
		}
		if s.Rule.CallSteps <= 0 {
			return fail("call_steps must be positive")
		}
		if s.Rule.InteractRadius <= 0 || s.Rule.AwarenessRadius <= 0 || s.Rule.SpookRadius <= 0 {
			return fail("rule radii must be positive")
		}
		if s.Rule.SpookRadius >= s.Rule.InteractRadius || s.Rule.InteractRadius > s.Rule.AwarenessRadius {
			return fail("rule radii must satisfy spook_radius < interact_radius <= awareness_radius")
		}
		if !s.Rule.FailureReaction.Valid() {
			return fail("invalid failure_reaction %q", s.Rule.FailureReaction)
		}
		if !s.Rule.CallMove.Valid() {
			return fail("invalid call_move %q", s.Rule.CallMove)
		}
	case TamingRuleOfferFood:
		if s.Use != UseNone {
			return fail("offer_food requires none use")
		}
		if s.FoodSteps <= 0 {
			return fail("food_steps must be positive")
		}
		if s.VisionRadius <= 0 {
			return fail("vision_radius must be positive")
		}
		if s.CalmHoldFrames <= 0 {
			return fail("calm_hold_frames must be positive")
		}
		if s.Rule.InteractRadius <= 0 {
			return fail("interact_radius must be positive")
		}
		if !s.Rule.FailureReaction.Valid() {
			return fail("invalid failure_reaction %q", s.Rule.FailureReaction)
		}
	}
	return nil
}

// ByID returns the species entry for id, or false when it is not in the roster.
func (d SpeciesData) ByID(id SpeciesID) (Species, bool) {
	for _, s := range d.Species {
		if s.ID == id {
			return s, true
		}
	}
	return Species{}, false
}

// HasRole reports whether the species has the requested utility role. An empty
// role counts as RoleNone.
func (s Species) HasRole(role Role) bool {
	current := s.Role
	if current == "" {
		current = RoleNone
	}
	return current == role
}

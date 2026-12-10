// Package phaseskit defines generic genre constants for phase scenes.
// The engine declares the dumb Genre int type; this package names the values.
//
// Only generic, widely-reusable genres belong here. Game-specific genres live
// in the game layer (internal/game/scenes/phases) and must use values >=100 so
// they never collide with this kit set, which stays <100.
package phaseskit

import "github.com/boilerplate/ebiten-template/internal/engine/scene/phases"

const (
	// GenrePlatformer identifies a side-scrolling platformer phase.
	GenrePlatformer phases.Genre = iota + 1
	// GenreBeatemup identifies a beat-em-up phase with altitude-aware draw order.
	GenreBeatemup
	// GenreIsometric identifies a classic diamond-grid isometric phase.
	GenreIsometric
)

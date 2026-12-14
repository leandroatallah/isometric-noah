package animation

import (
	"math"
	"strings"
)

// Direction8 is one of the eight facings a sprite can show. Values follow the
// screen compass clockwise, starting at east (right). Screen Y grows downward,
// so DirectionS points to the bottom of the screen.
type Direction8 int

const (
	// DirectionE points to the right of the screen.
	DirectionE Direction8 = iota
	// DirectionSE points to the bottom right of the screen.
	DirectionSE
	// DirectionS points to the bottom of the screen.
	DirectionS
	// DirectionSW points to the bottom left of the screen.
	DirectionSW
	// DirectionW points to the left of the screen.
	DirectionW
	// DirectionNW points to the top left of the screen.
	DirectionNW
	// DirectionN points to the top of the screen.
	DirectionN
	// DirectionNE points to the top right of the screen.
	DirectionNE
)

// direction8Names are the asset keys of each facing, in Direction8 order.
// They are the JSON keys under "directions".
var direction8Names = [8]string{"e", "se", "s", "sw", "w", "nw", "n", "ne"}

// String returns the asset key of the facing: "e", "se", "s", "sw", "w",
// "nw", "n" or "ne".
func (d Direction8) String() string {
	if int(d) < 0 || int(d) >= len(direction8Names) {
		return direction8Names[DirectionE]
	}
	return direction8Names[d]
}

// Mirror returns the facing across the vertical screen axis: E↔W, SE↔SW,
// NE↔NW. N and S map to themselves. A mirrored facing can reuse the art of
// its pair drawn flipped horizontally.
func (d Direction8) Mirror() Direction8 {
	return Direction8((int(DirectionW) - int(d) + 8) % 8)
}

// FacesWest reports whether the facing points to the left of the screen.
func (d Direction8) FacesWest() bool {
	return d == DirectionW || d == DirectionNW || d == DirectionSW
}

// Direction8FromName parses an asset key ("e", "se", "s", "sw", "w", "nw",
// "n", "ne"). The match ignores case.
func Direction8FromName(name string) (Direction8, bool) {
	for i, n := range direction8Names {
		if strings.EqualFold(name, n) {
			return Direction8(i), true
		}
	}
	return DirectionE, false
}

// Direction8FromScreenVector returns the facing closest to a screen-space
// vector (x to the right, y downward). It reports false for a zero vector, so
// a caller can keep the previous facing while the actor stands still.
func Direction8FromScreenVector(dx, dy float64) (Direction8, bool) {
	if dx == 0 && dy == 0 {
		return DirectionE, false
	}

	// angle counts counter-clockwise from east on a y-up axis.
	angle := math.Atan2(-dy, dx)
	sector := int(math.Round(angle / (math.Pi / 4)))
	sector = ((sector % 8) + 8) % 8

	// sector 0 = E and grows counter-clockwise; Direction8 grows clockwise.
	return Direction8((8 - sector) % 8), true
}

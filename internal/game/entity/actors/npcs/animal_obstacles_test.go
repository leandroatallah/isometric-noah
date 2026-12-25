package gamenpcs

import (
	"image"
	"testing"

	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
)

type testObstacleBody struct {
	*bodyphysics.CollidableBody
	keepOut image.Rectangle
	removed bool
}

func (b *testObstacleBody) AnimalKeepOutRect() (image.Rectangle, bool) {
	if b.removed || b.keepOut.Empty() {
		return image.Rectangle{}, false
	}
	return b.keepOut, true
}

func (b *testObstacleBody) IsRemoved() bool { return b.removed }

func newTestObstacleBody(id string, x, y, w, h int, obstructive bool) *testObstacleBody {
	b := &testObstacleBody{
		CollidableBody: bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, w, h)),
	}
	b.SetID(id)
	b.SetPosition(x, y)
	b.SetIsObstructive(obstructive)
	return b
}

type testAnimal struct {
	*bodyphysics.CollidableBody
}

func newTestAnimal() *testAnimal {
	b := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 16, 16))
	b.SetID("animal")
	b.SetPosition(100, 100)
	return &testAnimal{CollidableBody: b}
}

func TestMoveAnimalPositionAvoidsObstaclesAndKeepOutZones(t *testing.T) {
	tests := []struct {
		name  string
		build func() (*spaceBodies, *testAnimal)
		stepX int
		stepY int
		wantX int
		wantY int
	}{
		{
			name: "free move",
			build: func() (*spaceBodies, *testAnimal) {
				return newSpaceBodies(), newTestAnimal()
			},
			stepX: 104, stepY: 100,
			wantX: 104, wantY: 100,
		},
		{
			name: "obstructive body blocks",
			build: func() (*spaceBodies, *testAnimal) {
				w := newSpaceBodies()
				w.space.AddBody(newTestObstacleBody("wall", 110, 90, 40, 40, true))
				return w, newTestAnimal()
			},
			stepX: 104, stepY: 100,
			wantX: 100, wantY: 100,
		},
		{
			name: "tree keep-out blocks entering",
			build: func() (*spaceBodies, *testAnimal) {
				w := newSpaceBodies()
				zone := newTestObstacleBody("tree_area", 120, 80, 200, 200, false)
				zone.keepOut = image.Rect(120, 80, 320, 280)
				w.space.AddBody(zone)
				return w, newTestAnimal()
			},
			stepX: 104, stepY: 100,
			wantX: 104, wantY: 100,
		},
		{
			name: "tree keep-out blocks diagonal and slides on free axis",
			build: func() (*spaceBodies, *testAnimal) {
				w := newSpaceBodies()
				zone := newTestObstacleBody("tree_area", 117, 118, 200, 200, false)
				zone.keepOut = image.Rect(117, 118, 317, 318)
				w.space.AddBody(zone)
				return w, newTestAnimal()
			},
			stepX: 104, stepY: 110,
			wantX: 104, wantY: 100,
		},
		{
			name: "removed tree zone is ignored",
			build: func() (*spaceBodies, *testAnimal) {
				w := newSpaceBodies()
				zone := newTestObstacleBody("tree_area", 120, 80, 200, 200, false)
				zone.keepOut = image.Rect(120, 80, 320, 280)
				zone.removed = true
				w.space.AddBody(zone)
				return w, newTestAnimal()
			},
			stepX: 104, stepY: 100,
			wantX: 104, wantY: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, animal := tt.build()
			gotX, gotY := moveAnimalPosition(w.space, animal, tt.stepX, tt.stepY)
			if gotX != tt.wantX || gotY != tt.wantY {
				t.Errorf("moveAnimalPosition = (%d,%d); want (%d,%d)", gotX, gotY, tt.wantX, tt.wantY)
			}
		})
	}
}

type spaceBodies struct {
	space *space.Space
}

func newSpaceBodies() *spaceBodies {
	s := space.NewSpace()
	return &spaceBodies{space: s.(*space.Space)}
}

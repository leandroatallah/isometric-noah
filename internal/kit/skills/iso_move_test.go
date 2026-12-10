package kitskills

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	"github.com/boilerplate/ebiten-template/internal/engine/skill"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
)

// mockIsoDirBody embeds mockEightDirBody to record OnMove* calls for all axes.
// We reuse the same mock since IsoMovementSkill calls the same body methods.
type mockIsoDirBody struct {
	*mockEightDirBody
}

// IsoMovementSkill must satisfy skill.ActiveSkill so Character.Update dispatches
// HandleInput every frame. Without ActivationKey the skill silently receives no
// input and the actor never moves.
var _ skill.ActiveSkill = (*IsoMovementSkill)(nil)

func newMockIsoDirBody() *mockIsoDirBody {
	return &mockIsoDirBody{mockEightDirBody: newMockEightDirBody()}
}

func TestIsoMovementSkill_New(t *testing.T) {
	s := NewIsoMovementSkill()
	if s == nil {
		t.Fatal("NewIsoMovementSkill returned nil")
	}
	if s.State() != skill.StateReady {
		t.Errorf("expected StateReady; got %s", s.State())
	}
}

// TestIsoMovementSkill_HandleInput verifies WASD → iso world axis mapping.
//
// Isometric WASD mapping:
//
//	W → NE on screen → wx--, wy--  → OnMoveLeft  + OnMoveUp
//	S → SW on screen → wx++, wy++ → OnMoveRight + OnMoveDown
//	A → NW on screen → wx--, wy++ → OnMoveLeft  + OnMoveDown
//	D → SE on screen → wx++, wy-- → OnMoveRight + OnMoveUp
func TestIsoMovementSkill_HandleInput(t *testing.T) {
	const speed = 200

	tests := []struct {
		name     string
		cmds     input.PlayerCommands
		immobile bool
		blocked  bool

		wantLeft  int
		wantRight int
		wantUp    int
		wantDown  int

		preVX, preVY int

		checkZeroedVelAcc  bool
		checkUnchangedVel  bool
		expectVX, expectVY int
	}{
		{
			name:     "W → OnMoveLeft + OnMoveUp (NE)",
			cmds:     input.PlayerCommands{Up: true},
			wantLeft: 1,
			wantUp:   1,
		},
		{
			name:      "S → OnMoveRight + OnMoveDown (SW)",
			cmds:      input.PlayerCommands{Down: true},
			wantRight: 1,
			wantDown:  1,
		},
		{
			name:     "A → OnMoveLeft + OnMoveDown (NW)",
			cmds:     input.PlayerCommands{Left: true},
			wantLeft: 1,
			wantDown: 1,
		},
		{
			name:      "D → OnMoveRight + OnMoveUp (SE)",
			cmds:      input.PlayerCommands{Right: true},
			wantRight: 1,
			wantUp:    1,
		},
		{
			// W+D: Left+Right cancel on X axis; both OnMoveUp remain → pure Up
			name:      "W+D → both Up (NE+SE cancel wx, wy remains up)",
			cmds:      input.PlayerCommands{Up: true, Right: true},
			wantLeft:  1,
			wantRight: 1,
			wantUp:    2, // W contributes OnMoveUp, D contributes OnMoveUp
		},
		{
			// A+S: NW+SW → OnMoveLeft+OnMoveDown from A, OnMoveRight+OnMoveDown from S
			name:      "A+S → both Down (NW+SW cancel wx, wy remains down)",
			cmds:      input.PlayerCommands{Left: true, Down: true},
			wantLeft:  1,
			wantRight: 1,
			wantDown:  2,
		},
		{
			name:              "immobile → zero velocity and acceleration",
			cmds:              input.PlayerCommands{Up: true},
			immobile:          true,
			preVX:             fp16.To16(5),
			preVY:             fp16.To16(3),
			checkZeroedVelAcc: true,
		},
		{
			name:              "movement blocked → no acceleration",
			cmds:              input.PlayerCommands{Up: true},
			blocked:           true,
			preVX:             fp16.To16(7),
			preVY:             fp16.To16(4),
			checkUnchangedVel: true,
			expectVX:          fp16.To16(7),
			expectVY:          fp16.To16(4),
		},
		{
			name: "no input → no OnMove calls",
			cmds: input.PlayerCommands{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actor := newMockIsoDirBody()
			actor.SetSpeed(speed)
			if tc.immobile {
				actor.SetImmobile(true)
			}
			if tc.preVX != 0 || tc.preVY != 0 {
				actor.SetVelocity(tc.preVX, tc.preVY)
			}

			model := movement.NewBeatEmUpMovementModel(&mockPlayerMovementBlocker{blocked: tc.blocked})

			orig := input.CommandsReader
			defer func() { input.CommandsReader = orig }()
			input.CommandsReader = func() input.PlayerCommands { return tc.cmds }

			s := NewIsoMovementSkill()
			s.HandleInput(actor, model, nil)

			if actor.onMoveLeftCalls != tc.wantLeft {
				t.Errorf("OnMoveLeft: got %d, want %d", actor.onMoveLeftCalls, tc.wantLeft)
			}
			if actor.onMoveRightCalls != tc.wantRight {
				t.Errorf("OnMoveRight: got %d, want %d", actor.onMoveRightCalls, tc.wantRight)
			}
			if actor.onMoveUpCalls != tc.wantUp {
				t.Errorf("OnMoveUp: got %d, want %d", actor.onMoveUpCalls, tc.wantUp)
			}
			if actor.onMoveDownCalls != tc.wantDown {
				t.Errorf("OnMoveDown: got %d, want %d", actor.onMoveDownCalls, tc.wantDown)
			}

			if tc.checkZeroedVelAcc {
				vx, vy := actor.Velocity()
				if vx != 0 || vy != 0 {
					t.Errorf("expected zeroed velocity; got (%d,%d)", vx, vy)
				}
				ax, ay := actor.Acceleration()
				if ax != 0 || ay != 0 {
					t.Errorf("expected zeroed acceleration; got (%d,%d)", ax, ay)
				}
			}

			if tc.checkUnchangedVel {
				vx, vy := actor.Velocity()
				if vx != tc.expectVX || vy != tc.expectVY {
					t.Errorf("expected velocity (%d,%d); got (%d,%d)", tc.expectVX, tc.expectVY, vx, vy)
				}
			}
		})
	}
}

func TestIsoMovementSkill_Update_NoOp(t *testing.T) {
	actor := newMockIsoDirBody()
	model := movement.NewBeatEmUpMovementModel(nil)
	s := NewIsoMovementSkill()
	preState := s.State()

	s.Update(actor, model)

	if s.State() != preState {
		t.Errorf("state changed during Update: %s → %s", preState, s.State())
	}
	if actor.onMoveLeftCalls+actor.onMoveRightCalls+actor.onMoveUpCalls+actor.onMoveDownCalls != 0 {
		t.Errorf("unexpected OnMove* calls during Update")
	}
}

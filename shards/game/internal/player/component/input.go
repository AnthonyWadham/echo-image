package component

import (
	"echo_image/pkg/input"
	"echo_image/shards/game/internal/player/motion"
)

// InputFrame is one tick of a client's input, with its sequence number. Move and Aim are directions
// of any length; read them through Move() and Aim(). Buttons has bit N set while the button for kit
// slot N is held (bit 0 is primary fire), so a new ability never changes this type. ViewTick is the
// render tick on the client's screen when it made the frame: the client's shots meet Bodies and Echoes
// where it drew them then.
type InputFrame struct {
	Seq          uint32
	MoveX, MoveY float64
	AimX, AimY   float64
	Buttons      uint32
	ViewTick     float64
}

// ButtonCount is how many buttons, and so kit slots, an InputFrame carries.
const ButtonCount = 32

// Move returns the movement direction as a unit vector, or (0, 0) for none or a bad value.
func (f InputFrame) Move() (x, y float64) { return motion.Unit(f.MoveX, f.MoveY) }

// Aim returns the aim direction as a unit vector, or (0, 0) for none or a bad value.
func (f InputFrame) Aim() (x, y float64) { return motion.Unit(f.AimX, f.AimY) }

// Sequence is f's Seq, for the input plugin.
func (f InputFrame) Sequence() uint32 { return f.Seq }

// RenderTick is f's ViewTick, for the input plugin.
func (f InputFrame) RenderTick() float64 { return f.ViewTick }

// InputQueue is a Body's input stream: the input plugin's queue of Echo's frames. It is a type of its
// own, since World takes no generic type in a component; Queue converts it to call the plugin.
type InputQueue input.Queue[InputFrame]

// Queue is q as the input plugin's queue.
func (q InputQueue) Queue() input.Queue[InputFrame] { return input.Queue[InputFrame](q) }

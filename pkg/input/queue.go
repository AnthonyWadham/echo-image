package input

import (
	"cmp"
	"fmt"
	"iter"
	"slices"

	"github.com/argus-labs/world-engine/pkg/cardinal"
)

// Frame is one tick of a client's input, of the game's own type. Name names its stream, so each frame
// type's Queue is its own component. Sequence numbers a session's frames from 1. RenderTick is the
// render tick on the client's screen when it made the frame, which lag compensation judges its actions
// at: 0 in a game without it.
type Frame interface {
	Name() string
	Sequence() uint32
	RenderTick() float64
}

// Queue is an entity's input stream. Frames wait in Pending, in Sequence order, and Advance applies one
// per tick: Last is the frame applied most recently and LastTick the tick it was applied. Session tells
// a restarted client (Sequence back at 1) from a stale frame. ViewFloor is the largest view applied,
// from 0, kept across sessions: a frame's view below it, or not a number, is taken at it, so a client
// can lag but never pick an older moment for each action. Target is how many frames its client should
// keep queued as of Coasted, the last tick the queue ran dry (TargetAt). Health counts what went wrong.
type Queue[F Frame] struct {
	Session   uint32
	Pending   cardinal.Slice[F]
	Last      F
	LastTick  uint64
	ViewFloor float64
	Target    uint32
	Coasted   uint64
	Health    Health
}

// Health counts what went wrong with an entity's input stream, for its client's HUD and for ops.
type Health struct {
	Coasts          uint32 // times its queue ran dry while its client played: each a correction
	DroppedFrames   uint32 // frames dropped past the queue's limit
	OversizedInputs uint32 // inputs the game dropped whole, for more frames than the queue holds
	FlooredViews    uint32 // frames whose view went back, taken at the newest so far
}

// Pacing is how a queue paces its client. It holds Limit frames at most, older ones dropping. Its
// target rises Step frames each time it runs dry, and falls Step for each Calm ticks it doesn't, from 1
// up to Limit. A game checks its Pacing with Validate when it loads it.
type Pacing struct {
	Limit int
	Step  int
	Calm  uint64
}

// Advanced is what one Advance did. The queue is unchanged when it is the zero Advanced.
type Advanced struct {
	Applied bool // a frame was applied
	Floored bool // its view went back, so it was taken at the floor
	Coasted bool // the queue ran dry while its client played
}

// Validate reports a Pacing a queue can't run with: Limit, Step and Calm must each be at least 1.
func (p Pacing) Validate() error {
	if p.Limit < 1 || p.Step < 1 || p.Calm < 1 {
		return fmt.Errorf("input: Limit, Step and Calm must each be >= 1, got %+v", p)
	}

	return nil
}

// Name is the component name: F's Name, then _queue.
func (Queue[F]) Name() string {
	var f F
	return f.Name() + "_queue"
}

// Ack is the Sequence of the last applied frame.
func (q Queue[F]) Ack() uint32 { return q.Last.Sequence() }

// Applied returns the frame applied at tick, if there was one. Systems act on input through it, so
// each frame acts once. Its view is read through View, which holds it at the floor.
func (q Queue[F]) Applied(tick uint64) (F, bool) {
	return q.Last, q.Last.Sequence() != 0 && q.LastTick == tick
}

// View is the render tick on the client's screen at tick: the last frame's view as applied
// (ViewFloor), moved on by the ticks since. False before any frame of its session.
func (q Queue[F]) View(tick uint64) (float64, bool) {
	return q.ViewFloor + float64(tick-q.LastTick), q.Last.Sequence() != 0
}

// TargetAt is how many frames q's client should keep queued at tick: Target, less p.Step for each
// p.Calm ticks since the queue last ran dry, from 1 up to p.Limit.
func (q Queue[F]) TargetAt(tick uint64, p Pacing) int {
	//nolint:gosec // G115: calm spans since the last coast, far below 2^63 at any tick rate.
	return min(max(int(q.Target)-p.Step*int((tick-q.Coasted)/p.Calm), 1), p.Limit)
}

// Enqueue merges frames into Pending in Sequence order, skipping applied and duplicate frames, and
// keeps only the newest p.Limit. A new session starts the stream over. O(Limit²) for at most Limit
// frames: the game drops a bigger input whole, and counts it in Health.OversizedInputs.
func (q Queue[F]) Enqueue(session uint32, frames iter.Seq[F], p Pacing) Queue[F] {
	if session != q.Session {
		var none F

		q.Session, q.Pending, q.Last = session, cardinal.Slice[F]{}, none
	}

	pending := slices.Collect(q.Pending.Values())
	for f := range frames {
		if f.Sequence() <= q.Ack() {
			continue
		}

		i, found := slices.BinarySearchFunc(pending, f.Sequence(), func(p F, seq uint32) int {
			return cmp.Compare(p.Sequence(), seq)
		})
		if !found {
			pending = slices.Insert(pending, i, f)
		}
	}

	if len(pending) > p.Limit {
		//nolint:gosec // G115: Pending's frames and one input's, which the game caps at p.Limit.
		q.Health.DroppedFrames += uint32(len(pending) - p.Limit)
		pending = pending[len(pending)-p.Limit:]
	}

	q.Pending = cardinal.SliceOf(pending...)

	return q
}

// Advance applies q's next frame at tick, its view no lower than the floor. A queue that runs dry
// while its client plays coasts: its target rises a step, since a coast is a correction.
func (q Queue[F]) Advance(tick uint64, p Pacing) (Queue[F], Advanced) {
	if q.Pending.Len() == 0 {
		if q.Last.Sequence() != 0 && q.LastTick == tick-1 { // it just ran dry
			//nolint:gosec // G115: 1 to p.Limit, a count of frames that Validate holds >= 1.
			q.Target, q.Coasted = uint32(min(q.TargetAt(tick, p)+p.Step, p.Limit)), tick
			q.Health.Coasts++

			return q, Advanced{Coasted: true}
		}

		return q, Advanced{}
	}

	did := Advanced{Applied: true}
	q.Last, q.LastTick = q.Pending.At(0), tick

	view := q.Last.RenderTick()
	if !(view >= q.ViewFloor) { // NaN too
		view = q.ViewFloor
		q.Health.FlooredViews++
		did.Floored = true
	}

	q.ViewFloor = view
	q.Pending = q.Pending.Sub(1, q.Pending.Len())

	return q, did
}

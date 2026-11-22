package input_test

import (
	"math"
	"slices"
	"testing"

	"echo_image/pkg/input"
)

type frame struct {
	seq  uint32
	view float64
}

func (frame) Name() string          { return "test" }
func (f frame) Sequence() uint32    { return f.seq }
func (f frame) RenderTick() float64 { return f.view }

var pacing = input.Pacing{Limit: 4, Step: 2, Calm: 10}

func seqs(q input.Queue[frame]) []uint32 {
	var out []uint32
	for f := range q.Pending.Values() {
		out = append(out, f.seq)
	}

	return out
}

func frames(seqs ...uint32) func(func(frame) bool) {
	return func(yield func(frame) bool) {
		for _, s := range seqs {
			if !yield(frame{seq: s, view: float64(s)}) {
				return
			}
		}
	}
}

// Frames queue in sequence order, once each, and never one already applied; the newest Limit stay.
func TestEnqueueMergesInOrderAndKeepsTheNewest(t *testing.T) {
	var q input.Queue[frame]

	q = q.Enqueue(1, frames(3, 1, 2, 2), pacing)
	if got := seqs(q); !slices.Equal(got, []uint32{1, 2, 3}) {
		t.Fatalf("pending %v, want [1 2 3]", got)
	}

	q, _ = q.Advance(1, pacing)
	q = q.Enqueue(1, frames(1, 4, 5, 6, 7), pacing)

	if got := seqs(q); !slices.Equal(got, []uint32{4, 5, 6, 7}) {
		t.Fatalf("pending %v, want [4 5 6 7]: 1 applied, then the newest 4 kept", got)
	}

	if q.Health.DroppedFrames != 2 {
		t.Fatalf("dropped %d frames, want 2", q.Health.DroppedFrames)
	}
}

// A new session starts the stream over but keeps the view floor.
func TestANewSessionStartsOverButKeepsTheFloor(t *testing.T) {
	var q input.Queue[frame]

	q = q.Enqueue(1, frames(1, 2), pacing)
	q, _ = q.Advance(1, pacing)
	q = q.Enqueue(2, frames(1), pacing)

	if q.Ack() != 0 || !slices.Equal(seqs(q), []uint32{1}) {
		t.Fatalf("ack %d, pending %v; want 0 and [1]", q.Ack(), seqs(q))
	}

	if q.ViewFloor != 1 {
		t.Fatalf("floor %v, want 1", q.ViewFloor)
	}
}

// One frame applies a tick, in order, and acts only on its tick.
func TestAdvanceAppliesOneFrameATick(t *testing.T) {
	var q input.Queue[frame]

	q = q.Enqueue(1, frames(1, 2), pacing)

	q, did := q.Advance(5, pacing)
	if did != (input.Advanced{Applied: true}) || q.Ack() != 1 {
		t.Fatalf("advanced %+v to ack %d, want applied and 1", did, q.Ack())
	}

	if _, ok := q.Applied(5); !ok {
		t.Fatal("frame 1 isn't applied at its tick")
	}

	if _, ok := q.Applied(6); ok {
		t.Fatal("frame 1 is applied again a tick later")
	}

	q, _ = q.Advance(6, pacing)
	if q.Ack() != 2 || q.Pending.Len() != 0 {
		t.Fatalf("ack %d with %d pending, want 2 and 0", q.Ack(), q.Pending.Len())
	}
}

// A view below the floor, or not a number, is taken at the floor, and View moves it on with the ticks.
func TestAViewNeverGoesBack(t *testing.T) {
	var q input.Queue[frame]

	q = q.Enqueue(1, func(yield func(frame) bool) {
		_ = yield(frame{seq: 1, view: 10}) && yield(frame{seq: 2, view: 8}) && yield(frame{seq: 3, view: math.NaN()})
	}, pacing)

	q, _ = q.Advance(20, pacing)
	if v, ok := q.View(22); !ok || v != 12 {
		t.Fatalf("view at 22 is %v (%v), want 12", v, ok)
	}

	for tick := uint64(21); tick <= 22; tick++ {
		var did input.Advanced
		if q, did = q.Advance(tick, pacing); !did.Floored {
			t.Fatalf("tick %d: the view went back unfloored", tick)
		}

		if v, _ := q.View(tick); v != 10 {
			t.Fatalf("tick %d: view %v, want the floor, 10", tick, v)
		}
	}

	if q.Health.FlooredViews != 2 {
		t.Fatalf("floored %d views, want 2", q.Health.FlooredViews)
	}
}

// A queue that runs dry right after a frame coasts once: its target rises a step, up to Limit, and falls
// a step for each Calm ticks after, down to 1.
func TestACoastRaisesTheTarget(t *testing.T) {
	var q input.Queue[frame]

	q = q.Enqueue(1, frames(1), pacing)
	q, _ = q.Advance(1, pacing)

	q, did := q.Advance(2, pacing)
	if did != (input.Advanced{Coasted: true}) || q.Health.Coasts != 1 {
		t.Fatalf("advanced %+v with %d coasts, want one coast", did, q.Health.Coasts)
	}

	if got := q.TargetAt(2, pacing); got != 3 {
		t.Fatalf("target %d, want 1 + a step of 2", got)
	}

	if q, did = q.Advance(3, pacing); did != (input.Advanced{}) {
		t.Fatalf("a queue already dry advanced %+v, want nothing", did)
	}

	for _, c := range []struct {
		tick uint64
		want int
	}{{11, 3}, {12, 1}, {100, 1}} {
		if got := q.TargetAt(c.tick, pacing); got != c.want {
			t.Errorf("target at %d: %d, want %d", c.tick, got, c.want)
		}
	}

	q.Target = 9
	if got := q.TargetAt(2, pacing); got != 4 {
		t.Fatalf("target %d, want the limit, 4", got)
	}
}

// Coasts in a row raise the target to Limit and no further, so it falls from Limit.
func TestCoastsHoldTheTargetToTheLimit(t *testing.T) {
	var q input.Queue[frame]

	// Two frames, each followed by a tick with none: coasts at ticks 2 and 4, to 3 and then 4, not 5.
	q = q.Enqueue(1, frames(1), pacing)
	q, _ = q.Advance(1, pacing)
	q, _ = q.Advance(2, pacing)
	q = q.Enqueue(1, frames(2), pacing)
	q, _ = q.Advance(3, pacing)
	q, _ = q.Advance(4, pacing)

	if got := q.TargetAt(4+uint64(pacing.Calm), pacing); got != 2 {
		t.Fatalf("target %d a Calm after, want the limit less a step, 2", got)
	}
}

// Validate refuses a Pacing with a field below 1: TargetAt divides by Calm, and Enqueue keeps the newest
// Limit frames.
func TestValidateRefusesAPacingBelowOne(t *testing.T) {
	if err := pacing.Validate(); err != nil {
		t.Fatalf("%+v refused: %v", pacing, err)
	}

	for _, p := range []input.Pacing{
		{Step: 2, Calm: 10}, {Limit: 4, Calm: 10}, {Limit: 4, Step: 2}, {Limit: -1, Step: 2, Calm: 10},
		{Limit: 4, Step: 2, Calm: -1},
	} {
		if p.Validate() == nil {
			t.Errorf("%+v passed", p)
		}
	}
}

// Each frame type's queue is its own component, so one world can hold queues of two frame types.
func TestAQueueIsNamedForItsFrame(t *testing.T) {
	if got := (input.Queue[frame]{}).Name(); got != "test_queue" {
		t.Fatalf("named %q, want test_queue", got)
	}
}

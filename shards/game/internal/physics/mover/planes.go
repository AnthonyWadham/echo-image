package mover

import (
	"cmp"

	"github.com/argus-labs/world-engine/pkg/box2d"

	"echo_image/pkg/level"
)

// The plane solver is Box2D v3.2's b2SolvePlanes and b2ClipVector, as world-engine ported them before it
// dropped them (box2d/mover.go at v0.24.0). Pure math: same planes in, same bits out.

// plane is a plane the mover touches, and the push the solver gives it (Box2D's b2CollisionPlane).
type plane struct {
	plane level.Plane
	// pushLimit caps push: math.MaxFloat64 is as rigid as a plane gets.
	pushLimit float64
	push      float64
	// clip says whether clipVector clips against the plane.
	clip bool
}

// solvePlanes returns the translation nearest delta that every plane allows, and writes each plane's
// push (Box2D's b2SolvePlanes). Each plane keeps LinearSlop of room, so the mover doesn't jitter.
func solvePlanes(delta box2d.Vec2, planes []plane) box2d.Vec2 {
	for i := range planes {
		planes[i].push = 0
	}
	for range 20 {
		total := 0.0
		for i := range planes {
			p := &planes[i]
			separation := box2d.Dot(p.plane.Normal, delta) - p.plane.Offset + box2d.LinearSlop
			push := -separation
			before := p.push
			p.push = clamp(p.push+push, 0, p.pushLimit)
			push = p.push - before
			delta = box2d.MulAdd(delta, push, p.plane.Normal)
			total += abs(push)
		}
		if total < box2d.LinearSlop {
			break
		}
	}
	return delta
}

// clipVector returns v without the part that pushes into a plane with a push (Box2D's b2ClipVector).
func clipVector(v box2d.Vec2, planes []plane) box2d.Vec2 {
	for i := range planes {
		p := &planes[i]
		if p.push == 0 || !p.clip {
			continue
		}
		v = box2d.MulSub(v, minimum(0, box2d.Dot(v, p.plane.Normal)), p.plane.Normal)
	}
	return v
}

// clamp, abs and minimum are Box2D's b2ClampFloat, b2AbsFloat and b2MinFloat, which treat -0 and NaN as
// C's comparisons do, where Go's min and math.Abs don't.
func clamp(a, lower, upper float64) float64 {
	if a < lower {
		return lower
	}
	if a > upper {
		return upper
	}
	return a
}

func abs(a float64) float64 {
	if a < 0 {
		return -a
	}
	return a
}

func minimum(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// byGeometry orders planes by normal, then offset.
func byGeometry(a, b plane) int {
	return cmp.Or(
		cmp.Compare(a.plane.Normal.X, b.plane.Normal.X),
		cmp.Compare(a.plane.Normal.Y, b.plane.Normal.Y),
		cmp.Compare(a.plane.Offset, b.plane.Offset),
	)
}

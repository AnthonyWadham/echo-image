// Package mover moves a circle through a map's shapes the way Box2D's geometric character mover does: it
// stops at the shapes a query filter accepts and slides along them. It imports box2d and level, not
// Cardinal, so a client predictor built for wasm can run the same code and get the same bits.
package mover

import (
	"math"
	"slices"

	"github.com/argus-labs/world-engine/pkg/box2d"

	"echo_image/pkg/level"
)

const (
	passes  = 5    // collide, solve and cast at most this many times per move
	minStep = 0.01 // a pass that moves less than this many meters ends the move, unless it met a new wall
)

// Move moves circle by velocity for dt seconds through shapes, stopping at the ones filter accepts and
// sliding along them. It returns the circle's new center, and velocity without the part that pushes into
// those shapes. A circle whose center starts inside a shape isn't pushed out, and can pass through it. A
// chain meets it as Box2D's chains collide: from the front only, and smoothly where two segments join.
//
// Same inputs give the same bits: the box2d helpers round every product (no FMA), and planes are
// solved in geometric order, not the order the shapes' tree reports them in.
func Move(shapes *level.Shapes, circle box2d.Circle, velocity box2d.Vec2, dt float64,
	filter box2d.QueryFilter,
) (center, clipped box2d.Vec2) {
	center = circle.Center
	target := box2d.MulAdd(center, dt, velocity)
	var planes []plane
	collect := func(shape *level.Shape, p level.Plane) bool {
		if shape.Type == box2d.ChainSegmentShape && !chainPlane(&shape.Chain, center, circle.Radius) {
			return true
		}
		// Rigid, like upstream's FLT_MAX push limit.
		planes = append(planes, plane{plane: p, pushLimit: math.MaxFloat64, clip: true})
		return true
	}
	for range passes {
		capsule := box2d.Capsule{Center1: center, Center2: center, Radius: circle.Radius}
		planes = planes[:0]
		shapes.CollideMover(&capsule, filter, collect)
		slices.SortFunc(planes, byGeometry)
		translation := solvePlanes(box2d.Sub(target, center), planes)
		fraction := shapes.CastMover(&capsule, translation, filter)
		step := box2d.MulSV(fraction, translation)
		center = box2d.Add(center, step)
		// A short pass that met a wall it has no plane for yet goes on, to collect it and slide.
		if box2d.LengthSquared(step) < minStep*minStep && (len(planes) > 0 || fraction >= 1) {
			break
		}
	}
	return center, clipVector(velocity, planes)
}

// chainPlane reports whether a chain segment's plane counts, by Box2D's own chain rule: from its front
// only, and not past an end the next segment covers (ghost vertices). Box2D's CollideMover does neither.
func chainPlane(segment *box2d.ChainSegment, center box2d.Vec2, radius float64) bool {
	circle := box2d.Circle{Center: center, Radius: radius}
	return box2d.CollideChainSegmentAndCircle(segment, box2d.TransformIdentity, &circle,
		box2d.TransformIdentity).PointCount > 0
}

package level

import "github.com/argus-labs/world-engine/pkg/box2d"

// The mover queries below are Box2D v3.2's b2World_CollideMover and b2World_CastMover, as world-engine
// ported them before it dropped them (box2d/world_query.go and shape.go at v0.24.0), run on a Shapes'
// own list and tree. Every shape sits on one body at the origin, so each still goes through
// box2d.TransformIdentity, where Box2D used the body's transform: the same calls give the same bits.

// A Plane is where a mover touches a shape: Normal points out of the shape, and Offset is how far the
// mover reaches past the shape's surface along it (Box2D's b2Plane).
type Plane struct {
	Normal box2d.Vec2
	Offset float64
}

// collideQuery is CollideMover's tree context (Box2D's WorldMoverContext).
type collideQuery struct {
	shapes *Shapes
	fn     func(*Shape, Plane) bool
	filter box2d.QueryFilter
	mover  box2d.Capsule
}

// CollideMover calls fn with each shape filter accepts that mover touches, and the plane it touches it
// on, until fn returns false. It reports a segment of a chain from either side. shape is valid only for
// the call. fn may query s again.
func (s *Shapes) CollideMover(mover *box2d.Capsule, filter box2d.QueryFilter, fn func(shape *Shape, plane Plane) bool) {
	r := box2d.Vec2{X: mover.Radius, Y: mover.Radius}
	box := box2d.AABB{
		LowerBound: box2d.Sub(box2d.Min(mover.Center1, mover.Center2), r),
		UpperBound: box2d.Add(box2d.Max(mover.Center1, mover.Center2), r),
	}
	saved := s.collide
	s.collide = collideQuery{shapes: s, fn: fn, filter: filter, mover: *mover}
	s.tree.Query(box, filter.MaskBits, collideShape, &s.collide)
	s.collide = saved
}

// collideShape is CollideMover's tree callback (Box2D's TreeCollideCallback).
func collideShape(_ int, index uint64, context any) bool {
	q := context.(*collideQuery) //nolint:errcheck,forcetypeassert // CollideMover, its only caller, passes it.
	shape := &q.shapes.list[index]
	if !accepts(shape.Filter, q.filter) {
		return true
	}
	plane, hit := collideMover(&q.mover, shape)
	// A mover whose axis meets the shape gets a zero normal, so no plane: Box2D leaves deep overlap to do.
	if hit && box2d.IsNormalized(plane.Normal) {
		return q.fn(shape, plane)
	}
	return true
}

// collideMover collides mover with shape (Box2D's b2CollideMover and its b2CollideMoverAnd* by type).
// A segment's plane reaches the mover's radius alone; the others' add their own radius.
func collideMover(mover *box2d.Capsule, shape *Shape) (Plane, bool) {
	local := box2d.Capsule{
		Center1: box2d.InvTransformPoint(box2d.TransformIdentity, mover.Center1),
		Center2: box2d.InvTransformPoint(box2d.TransformIdentity, mover.Center2),
		Radius:  mover.Radius,
	}
	var proxy box2d.ShapeProxy
	var reach float64
	switch shape.Type {
	case box2d.CapsuleShape:
		c := &shape.Capsule
		proxy, reach = box2d.MakeProxy([]box2d.Vec2{c.Center1, c.Center2}, 2, 0), local.Radius+c.Radius
	case box2d.CircleShape:
		c := &shape.Circle
		proxy, reach = box2d.MakeProxy([]box2d.Vec2{c.Center}, 1, 0), local.Radius+c.Radius
	case box2d.PolygonShape:
		p := &shape.Polygon
		proxy, reach = box2d.MakeProxy(p.Vertices[:], p.Count, p.Radius), local.Radius+p.Radius
	case box2d.ChainSegmentShape:
		seg := &shape.Chain.Segment
		proxy, reach = box2d.MakeProxy([]box2d.Vec2{seg.Point1, seg.Point2}, 2, 0), local.Radius
	default:
		return Plane{}, false
	}
	input := box2d.DistanceInput{
		ProxyA:     proxy,
		ProxyB:     box2d.MakeProxy([]box2d.Vec2{local.Center1, local.Center2}, 2, local.Radius),
		TransformA: box2d.TransformIdentity,
		TransformB: box2d.TransformIdentity,
	}
	var cache box2d.SimplexCache
	out := box2d.ShapeDistance(&input, &cache, nil)
	if out.Distance <= reach {
		return Plane{Normal: box2d.RotateVector(box2d.TransformIdentity.Q, out.Normal), Offset: reach - out.Distance}, true
	}
	return Plane{}, false
}

// castQuery is CastMover's tree context (Box2D's WorldMoverCastContext).
type castQuery struct {
	shapes   *Shapes
	input    box2d.ShapeCastInput
	filter   box2d.QueryFilter
	fraction float64
}

// CastMover returns how far along translation, from 0 to 1, mover goes before it hits a shape filter
// accepts. A shape it already touches doesn't stop it, and a chain segment stops it from the front only.
// It may encroach on a shape it starts near, by up to LinearSlop.
func (s *Shapes) CastMover(mover *box2d.Capsule, translation box2d.Vec2, filter box2d.QueryFilter) float64 {
	saved := s.cast
	q := &s.cast
	*q = castQuery{shapes: s, filter: filter, fraction: 1}
	q.input.Proxy.Points[0] = mover.Center1
	q.input.Proxy.Points[1] = mover.Center2
	q.input.Proxy.Count = 2
	q.input.Proxy.Radius = mover.Radius
	q.input.Translation = translation
	q.input.MaxFraction = 1
	q.input.CanEncroach = true
	s.tree.ShapeCast(&q.input, filter.MaskBits, castShape, q)
	fraction := q.fraction
	s.cast = saved
	return fraction
}

// castShape is CastMover's tree callback (Box2D's MoverCastCallback): it keeps the nearest hit.
func castShape(input *box2d.ShapeCastInput, _ int, index uint64, context any) float64 {
	q := context.(*castQuery) //nolint:errcheck,forcetypeassert // CastMover, its only caller, passes it.
	shape := &q.shapes.list[index]
	if !accepts(shape.Filter, q.filter) {
		return q.fraction
	}
	fraction := castMover(input, shape)
	if fraction == 0 { // a shape it overlaps
		return q.fraction
	}
	q.fraction = fraction
	return fraction
}

// castMover casts input at shape and returns the fraction it hits at, or 0 for none (Box2D's
// b2ShapeCastShape, which returns 0 for an overlap too). A chain segment it starts behind isn't hit.
func castMover(input *box2d.ShapeCastInput, shape *Shape) float64 {
	local := *input
	for i := range local.Proxy.Count {
		local.Proxy.Points[i] = box2d.InvTransformPoint(box2d.TransformIdentity, input.Proxy.Points[i])
	}
	local.Translation = box2d.InvRotateVector(box2d.TransformIdentity.Q, input.Translation)
	switch shape.Type {
	case box2d.CapsuleShape:
		return box2d.ShapeCastCapsule(&shape.Capsule, &local).Fraction
	case box2d.CircleShape:
		return box2d.ShapeCastCircle(&shape.Circle, &local).Fraction
	case box2d.PolygonShape:
		return box2d.ShapeCastPolygon(&shape.Polygon, &local).Fraction
	case box2d.ChainSegmentShape:
		seg := &shape.Chain.Segment
		centroid := local.Proxy.Points[0]
		for i := 1; i < local.Proxy.Count; i++ {
			centroid = box2d.Add(centroid, local.Proxy.Points[i])
		}
		centroid = box2d.MulSV(1.0/float64(local.Proxy.Count), centroid)
		if box2d.Cross(box2d.Sub(centroid, seg.Point1), box2d.Sub(seg.Point2, seg.Point1)) < 0 {
			return 0 // it starts behind the segment
		}
		return box2d.ShapeCastSegment(seg, &local).Fraction
	default:
		return 0
	}
}

// accepts reports whether a query with filter meets a shape with shape's filter: each must take the
// other's category (Box2D's b2ShouldQueryCollide).
func accepts(shape box2d.Filter, filter box2d.QueryFilter) bool {
	return shape.CategoryBits&filter.MaskBits != 0 && shape.MaskBits&filter.CategoryBits != 0
}

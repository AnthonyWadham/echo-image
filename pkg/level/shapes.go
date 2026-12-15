package level

import "github.com/argus-labs/world-engine/pkg/box2d"

// Shapes is a static body at the origin of a Box2D world, and its own list of the shapes added to it, in
// the order they were added. The list answers a mover's queries ([Shapes.CollideMover] and
// [Shapes.CastMover]), which Box2D's World no longer has; the world answers the rest. Its tree of boxes is
// the one Box2D builds for the same shapes. Add shapes only through it, outside a Box2D step, so the world
// and the list hold the same ones. Like a box2d.World, it is not safe for concurrent use.
type Shapes struct {
	world *box2d.World
	body  box2d.BodyID
	list  []Shape
	tree  box2d.DynamicTree
	// collide and cast are the queries' tree contexts, kept here so a query allocates nothing.
	collide collideQuery
	cast    castQuery
}

// A Shape is one shape of a [Shapes]: its type, the filter it was added with, and its geometry in world
// coordinates. Only the geometry its Type names is set.
type Shape struct {
	Type    box2d.ShapeType
	Filter  box2d.Filter
	Circle  box2d.Circle
	Capsule box2d.Capsule
	Polygon box2d.Polygon
	Chain   box2d.ChainSegment
}

// NewShapes adds a static body at the origin of world, for shapes to be added to.
func NewShapes(world *box2d.World) *Shapes {
	def := box2d.DefaultBodyDef()
	return &Shapes{world: world, body: world.CreateBody(&def), tree: box2d.NewDynamicTree()}
}

// World is the Box2D world the shapes are in, for its own queries. Never step or change it.
func (s *Shapes) World() *box2d.World { return s.world }

// AddCircle adds a circle, as box2d.World.CreateCircleShape does.
func (s *Shapes) AddCircle(def *box2d.ShapeDef, circle box2d.Circle) {
	s.world.CreateCircleShape(s.body, def, &circle)
	s.add(Shape{Type: box2d.CircleShape, Filter: def.Filter, Circle: circle},
		box2d.ComputeCircleAABB(&circle, box2d.TransformIdentity))
}

// AddCapsule adds a capsule, as box2d.World.CreateCapsuleShape does: nothing for one whose centers are
// LinearSlop apart or less.
func (s *Shapes) AddCapsule(def *box2d.ShapeDef, capsule box2d.Capsule) {
	if box2d.DistanceSquared(capsule.Center1, capsule.Center2) <= box2d.LinearSlop*box2d.LinearSlop {
		return
	}
	s.world.CreateCapsuleShape(s.body, def, &capsule)
	s.add(Shape{Type: box2d.CapsuleShape, Filter: def.Filter, Capsule: capsule},
		box2d.ComputeCapsuleAABB(&capsule, box2d.TransformIdentity))
}

// AddPolygon adds a polygon, as box2d.World.CreatePolygonShape does.
func (s *Shapes) AddPolygon(def *box2d.ShapeDef, polygon box2d.Polygon) {
	s.world.CreatePolygonShape(s.body, def, &polygon)
	s.add(Shape{Type: box2d.PolygonShape, Filter: def.Filter, Polygon: polygon},
		box2d.ComputePolygonAABB(&polygon, box2d.TransformIdentity))
}

// AddLoop adds a chain loop through def's points, as box2d.World.CreateChain does with IsLoop set: a
// segment from each point to the next, the last back to the first, whose ghosts are the points either
// side of it.
func (s *Shapes) AddLoop(def *box2d.ChainDef) {
	loop := *def
	loop.IsLoop = true
	s.world.CreateChain(s.body, &loop)
	p, n := def.Points, len(def.Points)
	for i := range n {
		chain := box2d.ChainSegment{Ghost1: p[(i+n-1)%n], Segment: box2d.Segment{Point1: p[i], Point2: p[(i+1)%n]},
			Ghost2: p[(i+2)%n]}
		s.add(Shape{Type: box2d.ChainSegmentShape, Filter: def.Filter, Chain: chain},
			box2d.ComputeSegmentAABB(&chain.Segment, box2d.TransformIdentity))
	}
}

// add lists shape and puts its box in the tree as Box2D's broad phase does for a static shape: grown by
// SpeculativeDistance, then by the static margin, which is SpeculativeDistance again.
func (s *Shapes) add(shape Shape, box box2d.AABB) {
	for range 2 {
		box.LowerBound.X -= box2d.SpeculativeDistance
		box.LowerBound.Y -= box2d.SpeculativeDistance
		box.UpperBound.X += box2d.SpeculativeDistance
		box.UpperBound.Y += box2d.SpeculativeDistance
	}
	s.tree.CreateProxy(box, shape.Filter.CategoryBits, uint64(len(s.list))) //nolint:gosec // G115: a length is not negative.
	s.list = append(s.list, shape)
}

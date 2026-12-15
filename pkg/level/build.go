package level

import (
	"slices"

	"github.com/argus-labs/world-engine/pkg/box2d"
)

// Load decodes data and builds it into a new default world.
func Load(data []byte, schema Schema) (Map, *Shapes, error) {
	m, err := Decode(data, schema)
	if err != nil {
		return Map{}, nil, err
	}
	def := box2d.DefaultWorldDef()
	shapes, err := Build(box2d.NewWorld(&def), m, schema)
	if err != nil {
		return Map{}, nil, err
	}
	return m, shapes, nil
}

// Build adds m's shapes to world on one new static body at the origin, and returns them. Shapes go in
// file order (solids, outlines, edges), with the filter the schema gives their kind; a loop adds a
// segment per point, in point order. If m fails Decode's checks, it adds nothing. Call it outside a
// Box2D step.
func Build(world *box2d.World, m Map, schema Schema) (*Shapes, error) {
	if err := m.check(schema); err != nil {
		return nil, err
	}
	shapes := NewShapes(world)
	for _, s := range m.Solids {
		def := box2d.DefaultShapeDef()
		def.Filter = schema.Kinds[s.Kind]
		switch {
		case s.Circle != nil:
			shapes.AddCircle(&def, box2d.Circle{Center: s.Circle.Center.Vec2(), Radius: meters(s.Circle.Radius)})
		case s.Capsule != nil:
			c := s.Capsule
			shapes.AddCapsule(&def, box2d.Capsule{Center1: c.Center1.Vec2(), Center2: c.Center2.Vec2(),
				Radius: meters(c.Radius)})
		default:
			hull := box2d.ComputeHull(vecs(s.Polygon))
			shapes.AddPolygon(&def, box2d.MakePolygon(&hull, 0))
		}
	}
	for _, l := range slices.Concat(m.Outlines, m.Edges) {
		def := box2d.DefaultChainDef()
		def.Points = vecs(l.Points)
		def.Filter = schema.Kinds[l.Kind]
		shapes.AddLoop(&def)
	}
	return shapes, nil
}

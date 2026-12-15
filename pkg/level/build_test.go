package level_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/argus-labs/world-engine/pkg/box2d"

	"echo_image/pkg/level"
)

func newWorld() *box2d.World {
	def := box2d.DefaultWorldDef()
	return box2d.NewWorld(&def)
}

func meters(units int32) float64 { return float64(units) / level.Unit }

// Build makes each shape as the file has it, in file order: its filter its kind's, and its geometry the
// file's, in meters. A loop makes a segment from each point to the next, and the world holds every shape.
func TestBuildMakesEachShapeInFileOrder(t *testing.T) {
	world, m := newWorld(), arena()
	shapes, err := level.Build(world, m, schema)
	if err != nil {
		t.Fatal(err)
	}
	list := shapes.List()
	place := 0
	next := func(kind string) level.Shape {
		t.Helper()
		if place++; place > len(list) || list[place-1].Filter != schema.Kinds[kind] {
			t.Fatalf("shape %d: none, or not kind %s's filter", place, kind)
		}
		return list[place-1]
	}
	for _, s := range m.Solids {
		shape := next(s.Kind)
		switch {
		case s.Circle != nil:
			want := box2d.Circle{Center: s.Circle.Center.Vec2(), Radius: meters(s.Circle.Radius)}
			if shape.Type != box2d.CircleShape || shape.Circle != want {
				t.Errorf("solid %d: %v %+v, want circle %+v", place, shape.Type, shape.Circle, want)
			}
		case s.Capsule != nil:
			c := s.Capsule
			want := box2d.Capsule{Center1: c.Center1.Vec2(), Center2: c.Center2.Vec2(), Radius: meters(c.Radius)}
			if shape.Type != box2d.CapsuleShape || shape.Capsule != want {
				t.Errorf("solid %d: %v %+v, want capsule %+v", place, shape.Type, shape.Capsule, want)
			}
		default:
			got := shape.Polygon
			if shape.Type != box2d.PolygonShape || got.Count != len(s.Polygon) ||
				!slices.Equal(got.Vertices[:got.Count], vecs(s.Polygon)) {
				t.Errorf("solid %d: %v %v, want polygon %v", place, shape.Type, got.Vertices[:got.Count], vecs(s.Polygon))
			}
		}
	}
	for _, l := range slices.Concat(m.Outlines, m.Edges) {
		n := len(l.Points)
		for i := range l.Points {
			shape := next(l.Kind)
			at := func(j int) box2d.Vec2 { return l.Points[(i+j+n)%n].Vec2() }
			want := box2d.ChainSegment{Ghost1: at(-1), Segment: box2d.Segment{Point1: at(0), Point2: at(1)}, Ghost2: at(2)}
			if shape.Type != box2d.ChainSegmentShape || shape.Chain != want {
				t.Errorf("segment %d: %v %+v, want chain segment %+v", place, shape.Type, shape.Chain, want)
			}
		}
	}
	if len(list) != place || world.Counters().ShapeCount != place {
		t.Errorf("%d shapes listed and %d in the world, want %d", len(list), world.Counters().ShapeCount, place)
	}
}

// Build adds nothing for a map it can't build as written: a kind the schema doesn't name, or a bad shape.
func TestBuildRefuses(t *testing.T) {
	noFill := level.Schema{Kinds: maps.Clone(schema.Kinds), Types: schema.Types}
	delete(noFill.Kinds, "fill")
	for _, c := range []struct {
		name   string
		edit   func(*level.Map)
		schema level.Schema
		want   string
	}{
		{"an unknown kind", nil, noFill, `unknown kind "fill"`},
		{"a bad shape", func(m *level.Map) { m.Edges[0].Points = m.Edges[0].Points[:3] }, schema, "want 4 or more"},
	} {
		world, m := newWorld(), arena()
		if c.edit != nil {
			c.edit(&m)
		}
		if _, err := level.Build(world, m, c.schema); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error with %q", c.name, err, c.want)
		}
		if n := world.Counters().BodyCount; n != 0 {
			t.Errorf("%s: it added %d bodies", c.name, n)
		}
	}
}

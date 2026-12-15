package levelstate

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/level"
)

// Current is the live map, in state: a singleton.
type Current struct {
	// ID names the live map.
	ID string
	// Hash is the SHA-256 of the file it was built from.
	Hash [sha256.Size]byte
	// Epoch counts changes of map or file, from 1.
	Epoch uint32
	// Next is the map Change asked for, live from the next tick, or "".
	Next string
}

// Config is a game's maps: each file by map ID, the schema they're read with, the map live at boot, and
// the game's rules for a map.
type Config struct {
	Maps    map[string][]byte
	Schema  level.Schema
	Default string
	// Check runs on each map once it's built, and refuses it with an error. Nil checks nothing.
	Check func(m level.Map, world *box2d.World) error
}

// Maps is every map a build ships, decoded, built and checked. It never changes once New returns, so
// any number of worlds may share it.
type Maps struct {
	byID      map[string]*built
	defaultID string
}

// built is one map, decoded and built.
type built struct {
	m      level.Map
	shapes *level.Shapes
	hash   [sha256.Size]byte
}

// New decodes each map, builds it into a Box2D world of its own and checks it. It returns the first
// error, in ID order: a map with no ID, a map that doesn't decode or that Check refuses, or a default that
// isn't one of the maps.
func New(config Config) (*Maps, error) {
	m := &Maps{byID: make(map[string]*built, len(config.Maps)), defaultID: config.Default}
	for _, id := range slices.Sorted(maps.Keys(config.Maps)) {
		if id == "" {
			return nil, errors.New("levelstate: a map has no ID")
		}
		data := config.Maps[id]
		lm, shapes, err := level.Load(data, config.Schema)
		if err != nil {
			return nil, fmt.Errorf("levelstate: map %s: %w", id, err)
		}
		if config.Check != nil {
			if err := config.Check(lm, shapes.World()); err != nil {
				return nil, fmt.Errorf("levelstate: map %s: %w", id, err)
			}
		}
		m.byID[id] = &built{m: lm, shapes: shapes, hash: sha256.Sum256(data)}
	}
	if _, ok := m.byID[config.Default]; !ok {
		return nil, fmt.Errorf("levelstate: default map %q isn't one of the maps", config.Default)
	}
	return m, nil
}

// Module declares Current and the system that keeps m's live map in it, at Init and first in stage.
// List the module before the game's, so the map is live before anything in stage reads it. It is a
// function, not a method of Maps, so `world gen` finds the module and pins Current in world.lock.
func Module(m *Maps, stage world.StageName) world.ModuleDef {
	return world.Module("levelstate",
		world.Singleton[Current](),
		world.Stage(stage, world.Init(ReconcileSystem{Maps: m}), world.System(ReconcileSystem{Maps: m})),
	)
}

// Change makes id the live map from the next tick. Asking for the live map changes nothing. It returns an
// error for a map the build lacks.
func (m *Maps) Change(current world.WriteSingleton[Current], id string) error {
	if _, ok := m.byID[id]; !ok {
		return fmt.Errorf("levelstate: no map %q", id)
	}
	current.Mut().Next = id
	return nil
}

// live returns the map state names. It panics if the build lacks it: the snapshot came from another build.
func (m *Maps) live(id string) *built {
	b, ok := m.byID[id]
	if !ok {
		panic(fmt.Errorf("levelstate: map %q isn't in this build; run world purge", id))
	}
	return b
}

// Live reads the live map. A system holds one, with Maps set where the system is made.
type Live struct {
	Maps    *Maps
	Current world.ReadSingleton[Current]
}

// Engine returns the Box2D world built from the live map, for queries only: never step or change it.
func (l Live) Engine() *box2d.World { return l.Maps.live(l.Current.Get().ID).shapes.World() }

// Shapes returns the live map's shapes, for a mover's queries: their World is Engine's. Read them only.
func (l Live) Shapes() *level.Shapes { return l.Maps.live(l.Current.Get().ID).shapes }

// Map returns the live map as decoded. Read it only.
func (l Live) Map() level.Map { return l.Maps.live(l.Current.Get().ID).m }

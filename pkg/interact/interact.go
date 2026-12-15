// Package interact decides what happens when one thing meets another, as data. A game declares what a
// thing is (its Kind bits, the Box2D category bits) and what state it is in (its Tags bits). Relation
// is how two things' Sides relate. A feature decides each meeting with a list of rules from content,
// and the first rule that matches wins, so a new rule is data, not code.
//
// It imports only the standard library and go-json, so a client predictor built for wasm can run it.
package interact

import (
	"fmt"

	"github.com/goccy/go-json"
)

// Bits is a game's Kind or Tags type: one flag per bit.
type Bits interface {
	~uint8 | ~uint16 | ~uint32 | ~uint64
}

// Relation is how a thing relates to the one it meets. Each is a bit, so a filter can list several.
type Relation uint8

const (
	Own     Relation = 1 << 0 // the same owner
	Ally    Relation = 1 << 1 // another owner on the same team
	Enemy   Relation = 1 << 2 // an owner on another team
	Neutral Relation = 1 << 3 // no owner's: the map
)

var relationNames = map[string]Relation{ //nolint:gochecknoglobals // name table
	"own": Own, "ally": Ally, "enemy": Enemy, "neutral": Neutral,
}

// UnmarshalJSON reads a list of relation names. An unknown name fails, so bad content fails the boot.
func (r *Relation) UnmarshalJSON(b []byte) error { return Flags(b, "relation", relationNames, r) }

// Side is who a thing acts for: its owner and team. The map has no side, so it is Neutral.
type Side struct {
	Owner uint64
	Team  uint8
}

// Relation returns how b relates to a: the same owner is Own, the same team Ally, and any other Enemy.
func (a Side) Relation(b Side) Relation {
	switch {
	case a.Owner == b.Owner:
		return Own
	case a.Team == b.Team:
		return Ally
	}

	return Enemy
}

// Filter picks the things a rule applies to. An empty field matches anything.
type Filter[K, T Bits] struct {
	Kinds     K        `json:"kinds"`
	Relations Relation `json:"relations"`
	Require   T        `json:"require"` // has all of these
	Forbid    T        `json:"forbid"`  // has none of these
}

// Match reports whether a thing of kind k, relation r and tags t passes f.
func (f Filter[K, T]) Match(k K, r Relation, t T) bool {
	return (f.Kinds == 0 || f.Kinds&k != 0) && (f.Relations == 0 || f.Relations&r != 0) &&
		t&f.Require == f.Require && t&f.Forbid == 0
}

// Rule is any type with a Filter in it.
type Rule[K, T Bits] interface {
	Match(k K, r Relation, t T) bool
}

// First returns the first rule a thing matches and its index, which breaks ties between things met at
// once, or ok=false when none does.
func First[R Rule[K, T], K, T Bits](rules []R, k K, r Relation, t T) (R, int, bool) {
	for i, rule := range rules {
		if rule.Match(k, r, t) {
			return rule, i, true
		}
	}

	var none R

	return none, -1, false
}

// Name sets out to the value of a JSON name. An unknown name fails, so bad content fails the boot.
func Name[T any](b []byte, what string, names map[string]T, out *T) error {
	var name string
	if err := json.Unmarshal(b, &name); err != nil {
		return fmt.Errorf("want a %s name: %w", what, err)
	}

	v, ok := names[name]
	if !ok {
		return fmt.Errorf("unknown %s %q", what, name)
	}

	*out = v

	return nil
}

// Flags sets out to the bits of a JSON list of names. An unknown name fails, so bad content fails the
// boot.
func Flags[T Bits](b []byte, what string, names map[string]T, out *T) error {
	var list []string
	if err := json.Unmarshal(b, &list); err != nil {
		return fmt.Errorf("want a list of %s names: %w", what, err)
	}

	var bits T

	for _, name := range list {
		bit, ok := names[name]
		if !ok {
			return fmt.Errorf("unknown %s %q", what, name)
		}

		bits |= bit
	}

	*out = bits

	return nil
}

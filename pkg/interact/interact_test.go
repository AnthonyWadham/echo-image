package interact_test

import (
	"testing"

	"github.com/goccy/go-json"

	"echo_image/pkg/interact"
)

type kind uint64

const (
	wall kind = 1 << iota
	unit
	missile
)

type tags uint8

const (
	slowed tags = 1 << iota
	rooted
	shielded
)

type filter = interact.Filter[kind, tags]

func TestFilterMatch(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name string
		f    filter
		k    kind
		r    interact.Relation
		t    tags
		want bool
	}{
		{"empty matches anything", filter{}, unit, interact.Enemy, slowed, true},
		{"kind listed", filter{Kinds: wall | missile}, missile, interact.Neutral, 0, true},
		{"kind not listed", filter{Kinds: wall | missile}, unit, interact.Neutral, 0, false},
		{"relation listed", filter{Relations: interact.Own | interact.Ally}, unit, interact.Ally, 0, true},
		{"relation not listed", filter{Relations: interact.Own | interact.Ally}, unit, interact.Enemy, 0, false},
		{"has every required tag", filter{Require: slowed | rooted}, unit, interact.Enemy, slowed | rooted | shielded, true},
		{"misses a required tag", filter{Require: slowed | rooted}, unit, interact.Enemy, slowed, false},
		{"has a forbidden tag", filter{Forbid: shielded}, unit, interact.Enemy, rooted | shielded, false},
		{
			"every field", filter{Kinds: unit, Relations: interact.Enemy, Require: rooted, Forbid: shielded},
			unit, interact.Enemy, rooted, true,
		},
	} {
		if got := c.f.Match(c.k, c.r, c.t); got != c.want {
			t.Errorf("%s: Match = %v, want %v", c.name, got, c.want)
		}
	}
}

// Owner decides own; team decides ally or enemy.
func TestRelation(t *testing.T) {
	t.Parallel()

	me := interact.Side{Owner: 7, Team: 1}
	for _, c := range []struct {
		name  string
		other interact.Side
		want  interact.Relation
	}{
		{"something I made", interact.Side{Owner: 7, Team: 1}, interact.Own},
		{"a teammate", interact.Side{Owner: 8, Team: 1}, interact.Ally},
		{"an enemy", interact.Side{Owner: 9, Team: 0}, interact.Enemy},
		{"something I made, after a team change", interact.Side{Owner: 7, Team: 0}, interact.Own},
	} {
		if got := me.Relation(c.other); got != c.want {
			t.Errorf("%s: %b, want %b", c.name, got, c.want)
		}
	}
}

// Order is the only priority: the first rule that matches wins.
func TestFirstMatchWins(t *testing.T) {
	t.Parallel()

	rules := []filter{{Kinds: wall}, {Relations: interact.Own}, {Kinds: unit}}
	for _, c := range []struct {
		k    kind
		r    interact.Relation
		want int // -1 for none
	}{
		{wall, interact.Neutral, 0},
		{unit, interact.Own, 1}, // rules 1 and 2 both match
		{unit, interact.Enemy, 2},
		{missile, interact.Enemy, -1},
	} {
		if _, i, ok := interact.First(rules, c.k, c.r, 0); i != c.want || ok != (c.want >= 0) {
			t.Errorf("kind %b, relation %b: rule %d (ok %v), want %d", c.k, c.r, i, ok, c.want)
		}
	}
}

// Content names relations and a game's flags. They load as bits, and an unknown name fails the load.
func TestNamesLoadAsBits(t *testing.T) {
	t.Parallel()

	names := map[string]tags{"slowed": slowed, "rooted": rooted}

	var got struct {
		Relations interact.Relation `json:"relations"`
		Tags      json.RawMessage   `json:"tags"`
		One       json.RawMessage   `json:"one"`
	}

	raw := `{"relations": ["own", "ally"], "tags": ["slowed", "rooted"], "one": "rooted"}`
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatal(err)
	}

	if got.Relations != interact.Own|interact.Ally {
		t.Errorf("relations %b, want %b", got.Relations, interact.Own|interact.Ally)
	}

	var bits, one tags
	if err := interact.Flags(got.Tags, "tag", names, &bits); err != nil || bits != slowed|rooted {
		t.Errorf("Flags = %b, %v; want %b", bits, err, slowed|rooted)
	}

	if err := interact.Name(got.One, "tag", names, &one); err != nil || one != rooted {
		t.Errorf("Name = %b, %v; want %b", one, err, rooted)
	}

	var r interact.Relation
	if err := json.Unmarshal([]byte(`["foe"]`), &r); err == nil {
		t.Error(`relation "foe" loaded; want an error`)
	}

	for _, bad := range []string{`["slow"]`, `"slowed"`} {
		if err := interact.Flags([]byte(bad), "tag", names, &bits); err == nil {
			t.Errorf("Flags(%s) loaded; want an error", bad)
		}
	}

	for _, bad := range []string{`"root"`, `["rooted"]`} {
		if err := interact.Name([]byte(bad), "tag", names, &one); err == nil {
			t.Errorf("Name(%s) loaded; want an error", bad)
		}
	}
}

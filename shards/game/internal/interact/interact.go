// Package interact is Echo's words for the interact plugin (pkg/interact): what a thing is (Kind, Map,
// Solid), what state it is in (Tags), and Filter, the plugin's filter bound to them. Side, Relation,
// First and Name are imported from the plugin. It imports only the plugin, so a client predictor can
// run it.
package interact

import interactplugin "echo_image/pkg/interact"

// Kind is what a thing is. The kinds are the Box2D category bits, and snapshots keep each shape's bits,
// so never renumber one.
type Kind uint64

const (
	Wall   Kind = 1 << 0 // a map kind: static walls and obstacles
	Body   Kind = 1 << 1 // a player Body
	Echo   Kind = 1 << 2 // a player Echo
	Shot   Kind = 1 << 3 // a shot: no Box2D body, only a query filter
	Bounds Kind = 1 << 4 // a map kind: the map edge, which no effect passes
	Area   Kind = 1 << 5 // an area's query: a Body or Echo masks it so areas can find it
	Fill   Kind = 1 << 6 // a map kind: the inside of a wall drawn as an outline. It stops no walk: see Solid
)

// Map is the map's kinds. The map is Neutral and has no tags.
const Map = Wall | Bounds | Fill

// Solid is kinds with the walls' fill among them: ask with it for where a thing can't rest, or what it
// flies into. A walk asks without, since a wall's outline stops it and fill pieces would hook it at
// their seams.
func Solid(kinds Kind) Kind {
	if kinds&Wall != 0 {
		return kinds | Fill
	}
	return kinds
}

// Tags are states that several features read. Effects grant them. Snapshots keep the bits, so never
// renumber one. State only one champion reads stays in that champion's own component.
type Tags uint64

const (
	Stunned     Tags = 1 << 0 // no input movement, no casts
	CC          Tags = 1 << 1 // crowd control: Unstoppable blocks it
	EndsOnCC    Tags = 1 << 2 // removed when CC lands (dashes, channels)
	Unstoppable Tags = 1 << 3 // CC can't land
	Out         Tags = 1 << 4 // out of the round, its Echo dead: no casts, and shots pass its Body
)

// Filter is the plugin's filter, bound to Echo's Kind and Tags.
type Filter = interactplugin.Filter[Kind, Tags]

var (
	kindNames = map[string]Kind{"wall": Wall, "body": Body, "echo": Echo, "shot": Shot, "bounds": Bounds, "area": Area}
	tagNames  = map[string]Tags{"stunned": Stunned, "cc": CC, "ends_on_cc": EndsOnCC, "unstoppable": Unstoppable, "out": Out}
)

// UnmarshalJSON reads a list of kind names. An unknown name fails, so bad content fails the boot.
func (k *Kind) UnmarshalJSON(b []byte) error { return interactplugin.Flags(b, "kind", kindNames, k) }

// UnmarshalJSON reads a list of tag names. An unknown name fails, so bad content fails the boot.
func (t *Tags) UnmarshalJSON(b []byte) error { return interactplugin.Flags(b, "tag", tagNames, t) }

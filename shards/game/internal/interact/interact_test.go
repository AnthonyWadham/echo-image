package interact

import (
	"encoding/json"
	"testing"

	interactplugin "echo_image/pkg/interact"
)

// Content names kinds, relations and tags. They load as bits, and an unknown name fails the load.
func TestNamesLoadAsBits(t *testing.T) {
	var f Filter
	raw := `{"kinds": ["wall", "bounds"], "relations": ["own", "ally"], "require": ["stunned"], "forbid": ["unstoppable"]}`
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		t.Fatal(err)
	}
	want := Filter{
		Kinds: Wall | Bounds, Relations: interactplugin.Own | interactplugin.Ally, Require: Stunned, Forbid: Unstoppable,
	}
	if f != want {
		t.Fatalf("got %+v, want %+v", f, want)
	}
	for _, bad := range []string{`{"kinds": ["wal"]}`, `{"relations": ["foe"]}`, `{"forbid": ["stun"]}`, `{"kinds": "wall"}`} {
		if err := json.Unmarshal([]byte(bad), &f); err == nil {
			t.Errorf("%s loaded; want an error", bad)
		}
	}
}

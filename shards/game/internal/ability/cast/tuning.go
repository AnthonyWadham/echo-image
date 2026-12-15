package cast

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"echo_image/pkg/timestep"
	"echo_image/shards/game/internal/ability/hooks"
	"echo_image/shards/game/internal/interact"
)

// Tuning is the ability rows, loaded from content/ability/tuning.json: the kits, how each ability is
// cast, and the hook that does it with its params. Bind binds the hooks after loading.
type Tuning struct {
	Kits      map[string][]string `json:"kits"`       // by champion ID: its ability IDs, slot 0 first
	Abilities map[string]Def      `json:"abilities"`  // by ability ID
	BlockedBy interact.Tags       `json:"blocked_by"` // by default, a caster with any of these tags casts nothing
	bound     map[string]hooks.Hook
}

// Def is how one ability is cast, and what it does.
type Def struct {
	CooldownSeconds float64         `json:"cooldown_seconds"` // from a cast until the next
	Aimed           bool            `json:"aimed"`            // needs an aim direction to cast
	Hook            string          `json:"hook"`             // what it does: a hook name in ability/hooks
	Params          json.RawMessage `json:"params"`           // the hook's numbers and IDs
	BlockedBy       *interact.Tags  `json:"blocked_by"`       // its own blocked tags; nil uses the file's
}

// JSONFile is the path within the content embed.FS.
func (Tuning) JSONFile() string { return "ability/tuning.json" }

// CooldownTicks converts CooldownSeconds to ticks.
func (d Def) CooldownTicks() uint64 {
	return uint64(timestep.Ticks(d.CooldownSeconds))
}

// Bind binds each ability's hook to its params. A missing or bad hook name or a bad param is an
// error, and so is a hook that needs aim on an ability that isn't aimed.
func (t *Tuning) Bind() error {
	t.bound = map[string]hooks.Hook{}
	for _, id := range slices.Sorted(maps.Keys(t.Abilities)) {
		d := t.Abilities[id]
		h, err := hooks.Bind(d.Hook, d.Params)
		if err != nil {
			return fmt.Errorf("ability_tuning: %q: %w", id, err)
		}
		if h.Aimed && !d.Aimed {
			return fmt.Errorf("ability_tuning: %q: hook %q needs an aimed ability", id, d.Hook)
		}
		t.bound[id] = h
	}
	return nil
}

// Refs is the content IDs in other files that ability id's hook names, once bound.
func (t Tuning) Refs(id string) hooks.Refs { return t.bound[id].Refs }

// Validate checks every cooldown, and that every kit names known abilities.
func (t Tuning) Validate() error {
	for _, id := range slices.Sorted(maps.Keys(t.Abilities)) {
		if d := t.Abilities[id]; d.CooldownSeconds < 0 {
			return fmt.Errorf("ability_tuning: %q cooldown_seconds must be >= 0, got %v", id, d.CooldownSeconds)
		}
	}
	for _, champion := range slices.Sorted(maps.Keys(t.Kits)) {
		for _, id := range t.Kits[champion] {
			if _, ok := t.Abilities[id]; !ok {
				return fmt.Errorf("ability_tuning: %q's kit names unknown ability %q", champion, id)
			}
		}
	}
	return nil
}

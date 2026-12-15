// Package levelstate keeps one live map in a World shard.
//
// State names the live map. Memory holds every map the build ships, so a change of map is a swap.
//
// # What it keeps
//
//   - In state: [Current], a singleton. It holds the live map's ID, the hash of its file, and an epoch
//     that counts changes.
//   - In memory: [Maps], each map of [Config], decoded, built into a Box2D world of its own, and
//     checked by the game's rules (Config.Check). [New] does this at boot, so a bad map fails the boot.
//     Maps never change once built, so any number of worlds share them.
//
// # How it is used
//
//  1. Build the maps with [New], and list [Module] before the game's modules, in the stage that runs
//     first.
//  2. Read the live map from a system that holds a [Live]: [Live.Engine] (its Box2D world, for
//     queries), [Live.Shapes] (the same shapes, for a mover's queries) and [Live.Map].
//  3. Ask for another map with [Maps.Change], from a system that writes Current. It is live from the
//     next tick.
//
// # The one system
//
// It runs at Init and first in every tick. It makes state name a map of this build:
//
//   - It takes a requested change.
//   - It takes this build's file for the live map. A snapshot from a build whose file differed gets
//     the new file, and the epoch rises.
//
// State that names a map this build lacks panics: the snapshot came from another build, and a world
// purge starts over.
//
// # Files
//
//   - levelstate.go: Current, Config, Maps, Module and Live.
//   - reconcile.go: the system.
package levelstate

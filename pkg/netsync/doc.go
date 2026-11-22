// Package netsync decides who may receive which game state. The game finds its viewers; netsync filters
// each feature's per-entity state by audience and by what a viewer's team sees. Each feature builds and
// sends its own event, so netsync never names a feature's state and doesn't grow with them.
package netsync

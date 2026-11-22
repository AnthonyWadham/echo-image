// Package history is Echo's wiring of the history plugin (pkg/history), which owns lag compensation:
// Game answers the plugin from Echo's features, RecordWithDeathsSystem tells it each tick's deaths,
// and HistoryTuning is how far back a client's view
// may be judged, as history content.
package history

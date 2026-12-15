// Package history is Echo's wiring of the history plugin (pkg/history), which owns lag compensation:
// SceneSystem builds each tick's scene before every judge, RecordSystem records each tick's rows with
// its deaths, TargetSyncSystem sends them, and HistoryTuning is how far back a client's view may be
// judged, as history content.
package history

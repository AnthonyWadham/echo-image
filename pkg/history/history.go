package history

import (
	"slices"

	"github.com/argus-labs/world-engine/pkg/cardinal"

	"echo_image/pkg/history/past"
)

// History is a thing's rows from its last ticks, as each tick's sync showed it. Its constructor adds it;
// then every screen draws the thing and every judge finds it. Only RecordSystem writes it.
type History struct {
	Rows      cardinal.Slice[past.Row] // a ring: tick t's row at t % len, if kept
	Predicted bool                     // its owner's client predicts it
}

// Name is the ECS component name.
func (History) Name() string { return "history" }

// At is the row of tick, if it is kept.
func (t History) At(tick uint64) (past.Row, bool) { return past.RowAt(t.Rows, tick) }

// Record is t with r in its tick's slot of keep (>= 1: a validated window's KeptRows), in place: Set
// it after. A new keep (its first row, or a window change) sizes the ring once and keeps the rows it
// still spans. An empty slot holds r, whose tick isn't its own, so At never takes it for a row.
func (t History) Record(r past.Row, keep int) History {
	if t.Rows.Len() != keep {
		rows := slices.Repeat([]past.Row{r}, keep)
		//nolint:gosec // G115: keep >= 1, KeptRows of a window Validate passed.
		for tick := r.Tick - min(r.Tick, uint64(keep-1)); tick < r.Tick; tick++ {
			if old, ok := t.At(tick); ok {
				//nolint:gosec // G115: keep >= 1, KeptRows of a window Validate passed.
				rows[tick%uint64(keep)] = old
			}
		}

		t.Rows = cardinal.SliceOf(rows...)
	}

	//nolint:gosec // G115: keep >= 1, KeptRows of a window Validate passed.
	t.Rows.Set(int(r.Tick%uint64(keep)), r)

	return t
}

// AppendRows appends t's kept rows of the ticks before before that the ring spans, oldest first.
func (t History) AppendRows(dst []past.Row, before uint64) []past.Row {
	return past.AppendKept(dst, t.Rows, before)
}

package predict

import "slices"

// Steps is the state each frame's step left since the last Reset, oldest first: what a client compares
// the server's state after the frame with. A step is blind when it acted without what it needed to see
// (lag compensation's syncs of its view), so the server's state can't confirm the steps after it.
type Steps[S any] struct {
	list []stepped[S]
}

type stepped[S any] struct {
	seq   uint32
	state S
	blind bool
}

// Reset forgets every step: the client starts over from the server's state.
func (s *Steps[S]) Reset() { s.list = s.list[:0] }

// Add records the state frame seq's step left.
func (s *Steps[S]) Add(seq uint32, state S, blind bool) {
	s.list = append(s.list, stepped[S]{seq: seq, state: state, blind: blind})
}

// Stepped returns the state frame seq's step left, to compare with the server's state after seq, and
// forgets the steps up to it. False with no step of seq, or with a blind step after it: then the client
// starts over from the server's state and replays the frames since.
func (s *Steps[S]) Stepped(seq uint32) (S, bool) {
	var none S

	i := slices.IndexFunc(s.list, func(st stepped[S]) bool { return st.seq == seq })
	if i < 0 {
		return none, false
	}

	was := s.list[i].state
	s.list = s.list[i+1:]

	if slices.ContainsFunc(s.list, func(st stepped[S]) bool { return st.blind }) {
		return none, false
	}

	return was, true
}

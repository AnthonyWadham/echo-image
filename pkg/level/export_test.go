package level

// EncodeUnchecked writes m as Encode would, without its checks, so tests can write broken files.
var EncodeUnchecked = encode

// List is the shapes in the order they were added.
func (s *Shapes) List() []Shape { return s.list }

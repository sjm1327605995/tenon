package ui

// CursorRole is the backend-neutral pointer shape for the current hit target.
type CursorRole uint8

const (
	CursorDefault CursorRole = iota
	CursorPointer
	CursorText
	CursorColResize
	CursorRowResize
	CursorGrab
	CursorNotAllowed
)

// Cursor overrides the pointer cursor shape when hovering over an enabled host element.
func Cursor(role CursorRole) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) {
		hp.cursor = role
		hp.cursorSet = true
	}}
}

// PointerCursor reports the pointer shape for physical pixel coordinates.
// Disabled targets use CursorDefault and do not fall through to underlying controls.
func (r *BackendRuntime) PointerCursor(x, y float32) CursorRole {
	if r == nil || r.closed {
		return CursorDefault
	}
	for n := r.g.hitTop(x, y); n != nil; n = n.parent {
		if n.isDisabled() {
			return CursorDefault
		}
		if n.cursorSet {
			return n.cursor
		}
		if n.kind == rnInput {
			return CursorText
		}
		if n.onClick != nil {
			return CursorPointer
		}
	}
	return CursorDefault
}

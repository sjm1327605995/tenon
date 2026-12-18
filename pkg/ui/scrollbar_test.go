package ui

import "testing"

func TestScrollbarTrackClickAndThumbDrag(t *testing.T) {
	clicked := 0
	var rows []*Node
	rows = append(rows, Style(Column, Width(240), Height(200)))
	for i := 0; i < 20; i++ {
		rows = append(rows, Div(
			Style(WidthPct(100), Height(40)),
			OnClick(func() { clicked++ }),
			Text("Row"),
		))
	}
	h := Mount(ThemeProvider(DarkTheme, ScrollView(rows...)), 240, 200)
	defer h.Close()

	sv := h.Root().ByKind("scroll")
	if !sv.Exists() {
		t.Fatal("scroll view not found")
	}
	track, thumb, ok := scrollbarGeometry(sv.rn)
	if !ok {
		t.Fatal("expected scrollable geometry")
	}

	// Verify dark theme scrollbar uses light muted foreground (visible on dark surface).
	foundThumb := false
	for _, op := range h.Paint() {
		if op.Kind == "rect" && op.Rect.X >= track.X && op.Rect.W <= 8 && op.Rect.H == thumb.H {
			foundThumb = true
			if op.Color.R < 100 || op.Color.G < 100 || op.Color.B < 100 {
				t.Fatalf("dark mode scrollbar color too dark: %+v", op.Color)
			}
			break
		}
	}
	if !foundThumb {
		t.Fatal("expected painted scrollbar thumb")
	}

	// Clicking the lower scrollbar track jumps scrollY without firing underlying row onClick.
	old := input
	hi := &harnessInput{x: track.X + track.W/2, y: track.Y + track.H - 12}
	hi.btnJust[btnLeft], hi.btnHeld[btnLeft] = true, true
	input = hi
	h.g.handleInput()
	h.settle()
	if sv.ScrollOffset() <= 0 {
		input = old
		t.Fatalf("expected track click to scroll down, got scrollY=%v", sv.ScrollOffset())
	}
	if clicked != 0 {
		input = old
		t.Fatalf("scrollbar track click should not trigger underlying row click, clicked=%d", clicked)
	}

	// Dragging upward while holding left mouse button reduces scrollY smoothly.
	afterJump := sv.ScrollOffset()
	hi.btnJust[btnLeft] = false
	hi.y = track.Y + 20
	h.g.handleInput()
	h.settle()
	if sv.ScrollOffset() >= afterJump {
		input = old
		t.Fatalf("expected dragging thumb up to decrease scrollY: before=%v after=%v", afterJump, sv.ScrollOffset())
	}

	// Releasing mouse button ends scrollbar drag.
	hi.btnHeld[btnLeft] = false
	h.g.handleInput()
	input = old
	if h.g.scrollDrag != nil {
		t.Fatal("expected scrollDrag cleared after mouse release")
	}
}

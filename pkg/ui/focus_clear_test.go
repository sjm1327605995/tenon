package ui

import "testing"

func TestClearFocusBumpsVisualVersionAndResetsTransientState(t *testing.T) {
	h := Mount(Div(Style(Column, Width(300), Height(200)),
		Input(Style(Width(180), Height(32)), Value("hello")),
	), 300, 200)
	defer h.Close()

	// Focus input via Tab.
	h.Tab()
	if h.Focused().Kind() != "input" {
		t.Fatalf("expected input focused after Tab, got %q", h.Focused().Kind())
	}

	// Simulate active selection & IME composition state.
	h.g.inputSelecting = true
	h.g.imeComposing = true
	rn := h.g.focusedFiber.rnode
	rn.composeLo, rn.composeHi = 1, 3
	rn.selAnchor, rn.caretPos = 0, 5

	// Escape with empty escStack clears focus, resets transient state, and bumps visualVersion.
	before := h.g.visualVersion
	h.Escape()
	if h.Focused().Exists() {
		t.Fatal("expected focus cleared after Escape")
	}
	if h.g.visualVersion <= before {
		t.Fatalf("expected visualVersion to bump after Escape blur: before=%d after=%d", before, h.g.visualVersion)
	}
	if h.g.inputSelecting || h.g.imeComposing {
		t.Fatalf("expected inputSelecting/imeComposing cleared after Escape")
	}
	if rn.composeLo != 0 || rn.composeHi != 0 || rn.selAnchor != rn.caretPos {
		t.Fatalf("expected compose range and selection reset: lo=%d hi=%d anchor=%d caret=%d",
			rn.composeLo, rn.composeHi, rn.selAnchor, rn.caretPos)
	}

	// Re-focus and click empty background: same clean reset + visualVersion bump.
	h.Tab()
	h.g.inputSelecting = true
	before = h.g.visualVersion
	h.MouseDown(280, 180)
	if h.Focused().Exists() {
		t.Fatal("expected focus cleared after clicking background")
	}
	if h.g.visualVersion <= before {
		t.Fatalf("expected visualVersion to bump after background blur: before=%d after=%d", before, h.g.visualVersion)
	}
	if h.g.inputSelecting {
		t.Fatal("expected inputSelecting cleared after background click")
	}
}

func TestFocusRingRespectsFocusVisibleAndStaysInset(t *testing.T) {
	h := Mount(ThemeProvider(LightTheme,
		Div(Style(Column, Width(300), Height(200), Gap(12), Padding(16)),
			Button(Style(Width(160), Height(36), Radius(8)), OnClick(func() {}), Text("Alert")),
			Input(Style(Width(160), Height(36), Radius(8)), Value("hello")),
		),
	), 300, 200)
	defer h.Close()

	// Mouse clicking a button should NOT show the focus ring (:focus-visible).
	btn := h.Root().ByText("Alert")
	b := btn.Bounds()
	h.MouseDown(b.X+b.W/2, b.Y+b.H/2)
	if !h.Focused().Exists() {
		t.Fatal("expected button to receive logical focus on click")
	}
	if showFocusRing(h.g.focusedFiber.rnode) {
		t.Fatal("mouse clicking a button must not show focus ring")
	}

	// Keyboard Tab navigation SHOULD show the focus ring, drawn strictly inset within bounds.
	h.Tab() // moves to Input
	h.Tab() // wraps back to Alert button
	if !showFocusRing(h.g.focusedFiber.rnode) {
		t.Fatal("keyboard Tab focus on button must show focus ring")
	}
	btnBounds := h.g.focusedFiber.rnode.bounds
	foundInsetRing := false
	for _, op := range h.Paint() {
		if op.Kind == "stroke" && op.Rect.X >= btnBounds.X && op.Rect.Y >= btnBounds.Y &&
			op.Rect.X+op.Rect.W <= btnBounds.X+btnBounds.W &&
			op.Rect.Y+op.Rect.H <= btnBounds.Y+btnBounds.H {
			foundInsetRing = true
			break
		}
	}
	if !foundInsetRing {
		t.Fatal("expected focus ring strokeRect to stay strictly inside button bounds")
	}

	// Mouse clicking an Input SHOULD show the focus ring.
	inp := h.Root().ByKind("input")
	ib := inp.Bounds()
	h.MouseDown(ib.X+ib.W/2, ib.Y+ib.H/2)
	if !showFocusRing(h.g.focusedFiber.rnode) {
		t.Fatal("mouse clicking an input should show focus ring")
	}
}

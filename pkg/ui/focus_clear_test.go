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

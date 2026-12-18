package ui

import (
	"testing"

	"gioui.org/io/pointer"
)

func TestUseShortcutLIFOAndCleanup(t *testing.T) {
	var calls []string
	app := func(open bool) *Node {
		UseShortcut(true, ModShortcut, KeyK, func() { calls = append(calls, "base") })
		UseShortcut(open, ModShortcut, KeyK, func() { calls = append(calls, "modal") })
		return Div(Text("app"))
	}

	// Base shortcut fires when modal is inactive.
	h := MountDefault(Use(app, false))
	defer h.Close()
	h.Shortcut(ModShortcut, KeyK)
	if len(calls) != 1 || calls[0] != "base" {
		t.Fatalf("calls=%v want [base]", calls)
	}
	// Wrong modifier does not fire.
	h.Shortcut(ModShortcut|ModShift, KeyK)
	if len(calls) != 1 {
		t.Fatalf("unexpected trigger with extra Shift: calls=%v", calls)
	}

	// When modal shortcut is active, topmost (LIFO) wins.
	h2 := MountDefault(Use(app, true))
	defer h2.Close()
	calls = nil
	h2.Shortcut(ModShortcut, KeyK)
	if len(calls) != 1 || calls[0] != "modal" {
		t.Fatalf("calls=%v want [modal]", calls)
	}
}

func typeChars(h *Harness, s string) {
	old := input
	hi := &harnessInput{chars: []rune(s)}
	input = hi
	defer func() { input = old }()
	h.g.handleKeyboardNav()
	h.g.editFocusedInput()
	h.settle()
}

func TestInputUndoRedo(t *testing.T) {
	app := func(_ struct{}) *Node {
		val, setVal := UseState("hi")
		return Div(Style(Column, Width(300), Height(100)),
			Input(Style(Width(200), Height(36)), Value(val), OnChange(setVal)),
		)
	}
	h := Mount(Use(app, struct{}{}), 300, 100)
	defer h.Close()

	h.Tab()
	typeChars(h, "!")
	if got := h.Root().ByKind("input").Value(); got != "hi!" {
		t.Fatalf("after type: value=%q want %q", got, "hi!")
	}
	typeChars(h, "?")
	if got := h.Root().ByKind("input").Value(); got != "hi!?" {
		t.Fatalf("after second type: value=%q want %q", got, "hi!?")
	}

	// Undo twice via Ctrl+Z.
	h.Shortcut(ModShortcut, KeyZ)
	if got := h.Root().ByKind("input").Value(); got != "hi!" {
		t.Fatalf("after 1st undo: value=%q want %q", got, "hi!")
	}
	h.Shortcut(ModShortcut, KeyZ)
	if got := h.Root().ByKind("input").Value(); got != "hi" {
		t.Fatalf("after 2nd undo: value=%q want %q", got, "hi")
	}

	// Redo via Ctrl+Shift+Z and Ctrl+Y.
	h.Shortcut(ModShortcut|ModShift, KeyZ)
	if got := h.Root().ByKind("input").Value(); got != "hi!" {
		t.Fatalf("after Shift+Z redo: value=%q want %q", got, "hi!")
	}
	h.Shortcut(ModShortcut, KeyY)
	if got := h.Root().ByKind("input").Value(); got != "hi!?" {
		t.Fatalf("after Ctrl+Y redo: value=%q want %q", got, "hi!?")
	}

	// New edit clears redo stack.
	h.Shortcut(ModShortcut, KeyZ)
	typeChars(h, ".")
	if got := h.Root().ByKind("input").Value(); got != "hi!." {
		t.Fatalf("after edit post-undo: value=%q want %q", got, "hi!.")
	}
	h.Shortcut(ModShortcut, KeyY)
	if got := h.Root().ByKind("input").Value(); got != "hi!." {
		t.Fatalf("redo stack should be cleared after new edit, got %q", got)
	}
}

func TestExplicitCursorAttributeAndGioMapping(t *testing.T) {
	root := Div(Style(Row, Width(400), Height(60)),
		Div(Style(Width(100), Height(60)), Cursor(CursorColResize)),
		Div(Style(Width(100), Height(60)), Cursor(CursorRowResize)),
		Div(Style(Width(100), Height(60)), Cursor(CursorGrab)),
		Div(Style(Width(100), Height(60)), Cursor(CursorNotAllowed)),
	)
	h := Mount(root, 400, 60)
	defer h.Close()

	cases := []struct {
		x        float32
		wantRole CursorRole
		wantGio  pointer.Cursor
	}{
		{50, CursorColResize, pointer.CursorColResize},
		{150, CursorRowResize, pointer.CursorRowResize},
		{250, CursorGrab, pointer.CursorGrab},
		{350, CursorNotAllowed, pointer.CursorNotAllowed},
	}
	for _, c := range cases {
		rt := &BackendRuntime{g: h.g}
		if got := rt.PointerCursor(c.x, 30); got != c.wantRole {
			t.Errorf("PointerCursor(%v, 30) = %v, want %v", c.x, got, c.wantRole)
		}
		gioIn.setCursor(c.x, 30)
		if got := gioCursor(h.g, gioIn); got != c.wantGio {
			t.Errorf("gioCursor(%v, 30) = %v, want %v", c.x, got, c.wantGio)
		}
	}
}

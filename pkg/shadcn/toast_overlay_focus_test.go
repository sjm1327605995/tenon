package shadcn

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestRemoveToastNoopAndZerosTail(t *testing.T) {
	saved := toastState
	defer func() { toastState = saved }()

	bumps := 0
	toastState.items = []toastItem{
		{id: 1, title: "First"},
		{id: 2, title: "Second"},
	}
	toastState.nextID = 2
	toastState.bump = func() { bumps++ }

	// Removing non-existent id must not bump.
	removeToast(999)
	if bumps != 0 {
		t.Fatalf("removeToast(missing) bumped %d times, want 0", bumps)
	}
	if len(toastState.items) != 2 {
		t.Fatalf("expected 2 items after missing removal, got %d", len(toastState.items))
	}

	// Removing existing id zeroes trailing backing slice slot and bumps once.
	backing := toastState.items[:2]
	removeToast(1)
	if bumps != 1 {
		t.Fatalf("removeToast(1) bumped %d times, want 1", bumps)
	}
	if len(toastState.items) != 1 || toastState.items[0].id != 2 {
		t.Fatalf("unexpected items after removeToast(1): %+v", toastState.items)
	}
	if backing[1] != (toastItem{}) {
		t.Fatalf("trailing slice element was not zeroed: %+v", backing[1])
	}
}

func TestToasterClampsToNarrowViewport(t *testing.T) {
	saved := toastState
	defer func() { toastState = saved }()

	toastState.items = nil
	toastState.nextID = 0
	toastState.bump = nil

	h := ui.Mount(Toaster(), 220, 200)
	defer h.Close()

	Toast("Very long notification title", "Description text that should wrap")
	h.Step(16)

	if len(h.Overlays()) != 1 {
		t.Fatalf("expected 1 toast overlay, got %d", len(h.Overlays()))
	}
	tb := h.Overlays()[0].ByText("Very long notification title").Bounds()
	if tb.X < 0 {
		t.Fatalf("toast overflowed narrow viewport left edge: X=%v", tb.X)
	}
}

func TestPopoverAndDropdownRestoreFocus(t *testing.T) {
	// Popover
	hp := ui.Mount(Popover(ui.Text("OpenPop"), ui.Text("PopBody")), 400, 300)
	defer hp.Close()

	if hp.Focused().Exists() {
		t.Fatalf("Popover stole focus on initial mount: %q", hp.Focused().AllText())
	}
	hp.Tab()
	hp.Enter()
	if len(hp.Overlays()) != 1 {
		t.Fatalf("expected Popover overlay open")
	}
	hp.Escape()
	if len(hp.Overlays()) != 0 {
		t.Fatal("Escape did not close Popover")
	}
	if got := hp.Focused().AllText(); got != "OpenPop" {
		t.Fatalf("Popover after Escape focus=%q, want OpenPop", got)
	}

	// DropdownMenu
	selected := ""
	hd := ui.Mount(DropdownMenu(ui.Text("OpenMenu"), []MenuItem{
		{Label: "ItemA", OnSelect: func() { selected = "A" }},
	}), 400, 300)
	defer hd.Close()

	if hd.Focused().Exists() {
		t.Fatalf("DropdownMenu stole focus on initial mount: %q", hd.Focused().AllText())
	}
	hd.Tab()
	hd.Enter()
	if len(hd.Overlays()) != 1 {
		t.Fatalf("expected DropdownMenu overlay open")
	}
	if !hd.Overlays()[0].ByText("ItemA").Click() || selected != "A" {
		t.Fatalf("selecting ItemA failed: selected=%q", selected)
	}
	if len(hd.Overlays()) != 0 {
		t.Fatal("selecting item did not close DropdownMenu")
	}
	if got := hd.Focused().AllText(); got != "OpenMenu" {
		t.Fatalf("DropdownMenu after selection focus=%q, want OpenMenu", got)
	}
}

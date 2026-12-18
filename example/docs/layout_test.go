package main

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func selectPlaygroundOption(t *testing.T, h *ui.Harness, current, next string) {
	t.Helper()
	trigger := h.Root().ByText(current)
	if !trigger.Exists() {
		t.Fatalf("select trigger %q not found", current)
	}
	bounds := trigger.Bounds()
	focused := h.MouseDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	if len(h.Overlays()) != 1 {
		x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
		candidates := h.Root().FindAll(func(q *ui.Query) bool {
			b := q.Bounds()
			return x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H && q.Clickable()
		})
		hit := h.Hit(x, y)
		t.Fatalf("select %q produced %d overlays at %+v; focused=%q focusedBounds=%+v hit=%q/%s/%+v candidates=%v", current, len(h.Overlays()), bounds, focused.AllText(), focused.Bounds(), hit.AllText(), hit.Kind(), hit.Bounds(), candidates)
	}
	h.Step(150)
	painted := false
	for _, op := range h.Paint() {
		if op.Kind == "text" && op.Text == next {
			painted = true
			break
		}
	}
	if !painted {
		t.Fatalf("select option %q was not painted after enter transition", next)
	}
	option := h.Overlays()[0].ByText(next)
	if !option.Exists() {
		t.Fatalf("select option %q not found", next)
	}
	bounds = option.Bounds()
	h.MouseDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	if len(h.Overlays()) != 0 {
		t.Fatalf("select option %q did not close overlay", next)
	}
}

func clickPlaygroundWrap(t *testing.T, h *ui.Harness) {
	t.Helper()
	for _, node := range h.AccessibilitySnapshot() {
		if node.Role == ui.AccessibilitySwitch {
			h.MouseDown(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
			return
		}
	}
	t.Fatal("wrap switch not found")
}

func TestYogaPlaygroundEveryDirectionAndJustify(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1000, 900)
	defer h.Close()

	selectPlaygroundOption(t, h, "row", "row-reverse")
	if app.playDirection != "row-reverse" || h.Root().ByText("01").Bounds().X <= h.Root().ByText("02").Bounds().X {
		t.Fatal("row-reverse did not reverse horizontal layout")
	}
	selectPlaygroundOption(t, h, "row-reverse", "column")
	if app.playDirection != "column" || h.Root().ByText("01").Bounds().Y >= h.Root().ByText("02").Bounds().Y {
		t.Fatal("column did not change main axis")
	}
	selectPlaygroundOption(t, h, "column", "column-reverse")
	if app.playDirection != "column-reverse" || h.Root().ByText("01").Bounds().Y <= h.Root().ByText("02").Bounds().Y {
		t.Fatal("column-reverse did not reverse vertical layout")
	}
	selectPlaygroundOption(t, h, "column-reverse", "row")

	current := "flex-start"
	for _, next := range []string{"center", "flex-end", "space-between", "space-around", "space-evenly", "flex-start"} {
		selectPlaygroundOption(t, h, current, next)
		if app.playJustify != next {
			t.Fatalf("justify = %q, want %q", app.playJustify, next)
		}
		current = next
	}
}

func TestYogaPlaygroundGapAndWrapAreObservable(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1000, 900)
	defer h.Close()

	gap := h.Root().ByText("gap 12").Bounds()
	thumb := h.Root().Find(func(q *ui.Query) bool {
		b := q.Bounds()
		return b.W == 18 && b.H == 18 && b.Y >= gap.Y && b.Y <= gap.Y+40
	})
	if !thumb.Exists() || !thumb.Drag(220, 0) || app.playGap != 32 {
		t.Fatalf("slider did not reach maximum gap: %v", app.playGap)
	}
	if !h.Root().ByText("gap 32").Exists() {
		t.Fatal("gap label did not update")
	}
	clickPlaygroundWrap(t, h)
	if !app.playWrap {
		t.Fatal("wrap did not turn on")
	}
	first, last := h.Root().ByText("01").Bounds(), h.Root().ByText("05").Bounds()
	if last.Y <= first.Y {
		t.Fatalf("maximum gap with wrap did not create another line: first=%+v last=%+v", first, last)
	}
	clickPlaygroundWrap(t, h)
	if app.playWrap {
		t.Fatal("wrap did not turn off")
	}
	first, last = h.Root().ByText("01").Bounds(), h.Root().ByText("05").Bounds()
	if last.Y != first.Y {
		t.Fatalf("disabling wrap did not restore one line: first=%+v last=%+v", first, last)
	}
}

func TestDocsApplicationNarrowViewport(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 841, 760)
	defer h.Close()
	if !h.Root().ByText("真实 Yoga playground").Exists() {
		t.Fatal("narrow Yoga page did not render")
	}
	selectPlaygroundOption(t, h, "row", "column")
	if app.playDirection != "column" {
		t.Fatal("narrow viewport select did not update")
	}
}

func TestYogaPlaygroundSelectKeyboardNavigation(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1280, 900)
	defer h.Close()

	trigger := h.Root().ByText("row")
	bounds := trigger.Bounds()
	h.MouseDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	if len(h.Overlays()) != 1 {
		t.Fatalf("expected 1 overlay after opening direction select, got %d", len(h.Overlays()))
	}
	// Focus moves immediately to the selected option inside the overlay (no manual Tab needed).
	if got := h.Focused().AllText(); got != "row" {
		t.Fatalf("opening Select focused %q, want selected option %q", got, "row")
	}
	if got := h.Arrow(ui.NavVertical, true).AllText(); got != "column" {
		t.Fatalf("ArrowDown inside direction Select focused %q, want %q", got, "column")
	}
	if !h.Enter() || app.playDirection != "column" {
		t.Fatalf("Enter did not select column: playDirection=%q", app.playDirection)
	}
	if len(h.Overlays()) != 0 {
		t.Fatalf("overlay remained open after keyboard selection")
	}
	if got := h.Focused().AllText(); got != "column" {
		t.Fatalf("closing Select by Enter focused %q, want trigger %q", got, "column")
	}

	// Reopening focuses the newly selected option ("column"); Escape closes and restores trigger focus.
	trigger = h.Root().ByText("column")
	bounds = trigger.Bounds()
	h.MouseDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	if len(h.Overlays()) != 1 {
		t.Fatalf("expected 1 overlay on reopen, got %d", len(h.Overlays()))
	}
	if got := h.Focused().AllText(); got != "column" {
		t.Fatalf("reopening Select focused %q, want selected option %q", got, "column")
	}
	h.Escape()
	if len(h.Overlays()) != 0 {
		t.Fatalf("Escape did not close direction Select")
	}
	if got := h.Focused().AllText(); got != "column" {
		t.Fatalf("closing Select by Escape focused %q, want trigger %q", got, "column")
	}

	// Clicking outside closes the overlay and restores focus to the trigger.
	h.MouseDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	if len(h.Overlays()) != 1 {
		t.Fatalf("expected 1 overlay before outside click, got %d", len(h.Overlays()))
	}
	h.MouseDown(5, 5)
	if len(h.Overlays()) != 0 {
		t.Fatalf("outside click did not close direction Select")
	}
	if got := h.Focused().AllText(); got != "column" {
		t.Fatalf("closing Select by outside click focused %q, want trigger %q", got, "column")
	}
}

func TestYogaPlaygroundSliderTrackClickAndKeyboard(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1280, 900)
	defer h.Close()

	gapLabel := h.Root().ByText("gap 12").Bounds()
	track := h.Root().Find(func(q *ui.Query) bool {
		b := q.Bounds()
		return b.W == 220 && b.H == 20 && b.Y >= gapLabel.Y && b.Y <= gapLabel.Y+40
	})
	if !track.Exists() {
		t.Fatal("gap slider track not found")
	}
	tb := track.Bounds()
	// Clicking near the middle of the track jumps to ~16 (snapped to step=1).
	h.MouseDown(tb.X+tb.W/2, tb.Y+tb.H/2)
	if app.playGap != 16 {
		t.Fatalf("track midpoint click set gap=%v, want 16", app.playGap)
	}
	// Keyboard ArrowRight / ArrowLeft adjust by step while focused on the slider.
	h.Arrow(ui.NavHorizontal, true)
	if app.playGap != 17 {
		t.Fatalf("ArrowRight set gap=%v, want 17", app.playGap)
	}
	h.Arrow(ui.NavHorizontal, false)
	if app.playGap != 16 {
		t.Fatalf("ArrowLeft set gap=%v, want 16", app.playGap)
	}
	// Clicking near the far right edge clamps cleanly to Max (32).
	h.MouseDown(tb.X+tb.W-1, tb.Y+tb.H/2)
	if app.playGap != 32 {
		t.Fatalf("track right-edge click set gap=%v, want 32", app.playGap)
	}
	// ArrowRight at Max remains clamped at 32.
	h.Arrow(ui.NavHorizontal, true)
	if app.playGap != 32 {
		t.Fatalf("ArrowRight past Max set gap=%v, want 32", app.playGap)
	}
}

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

package main

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func applyPlayground(t *testing.T, h *ui.Harness, app *docsApp, update func()) {
	t.Helper()
	app.update(update)
	h.Step(0)
}

func playgroundStage(t *testing.T, h *ui.Harness) *ui.Query {
	t.Helper()
	stage := h.Root().Find(func(q *ui.Query) bool {
		return q.Kind() == "box" && q.Count() == 5 && q.AllText() == "01 02 03 04 05"
	})
	if !stage.Exists() {
		t.Fatal("playground stage not found")
	}
	return stage
}

func TestYogaPlaygroundDirectionRTLAndWrapCombinationsKeepControlsHittable(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1000, 900)
	defer h.Close()

	for _, direction := range []string{"row", "row-reverse", "column", "column-reverse"} {
		for _, rtl := range []bool{false, true} {
			for _, wrap := range []bool{false, true} {
				applyPlayground(t, h, app, func() {
					app.playDirection, app.playRTL, app.playWrap = direction, rtl, wrap
					app.playGap = 32
				})
				if stage := playgroundStage(t, h); stage.Bounds().H < 280 {
					t.Fatalf("%s rtl=%v wrap=%v collapsed to %+v", direction, rtl, wrap, stage.Bounds())
				}
				if direction == "row" {
					first, second := h.Root().ByText("01").Bounds(), h.Root().ByText("02").Bounds()
					if rtl && first.X <= second.X || !rtl && first.X >= second.X {
						t.Fatalf("row order mismatch for rtl=%v: first=%+v second=%+v", rtl, first, second)
					}
				}
				if direction == "row-reverse" {
					first, second := h.Root().ByText("01").Bounds(), h.Root().ByText("02").Bounds()
					if rtl && first.X >= second.X || !rtl && first.X <= second.X {
						t.Fatalf("row-reverse order mismatch for rtl=%v: first=%+v second=%+v", rtl, first, second)
					}
				}
				selectPlaygroundOption(t, h, "flex-start", "center")
				selectPlaygroundOption(t, h, "center", "flex-start")
			}
		}
	}
}

func TestYogaPlaygroundAlignSelfAndContentWorkTogether(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1000, 900)
	defer h.Close()

	applyPlayground(t, h, app, func() {
		app.playAlign, app.playSelf = "flex-start", "center"
	})
	stage := playgroundStage(t, h)
	first, second := h.Root().ByText("01").Bounds(), h.Root().ByText("02").Bounds()
	if second.Y <= first.Y {
		t.Fatalf("centered 02 did not move within the cross axis: stage=%+v first=%+v second=%+v", stage.Bounds(), first, second)
	}

	applyPlayground(t, h, app, func() { app.playSelf = "stretch" })
	stage = playgroundStage(t, h)
	second = stage.Child(1).Bounds()
	if second.H != stage.Bounds().H-48 {
		t.Fatalf("align-self stretch did not fill the cross axis: stage=%+v second=%+v", stage.Bounds(), second)
	}

	applyPlayground(t, h, app, func() {
		app.playSelf, app.playGap, app.playWrap, app.playContent = "auto", 32, true, "center"
	})
	stage = playgroundStage(t, h)
	first = h.Root().ByText("01").Bounds()
	if first.Y <= stage.Bounds().Y+24 {
		t.Fatalf("align-content center did not center wrapped lines: stage=%+v first=%+v", stage.Bounds(), first)
	}
	if last := h.Root().ByText("05").Bounds(); last.Y <= first.Y {
		t.Fatal("combined align-content/gap/wrap did not preserve the second line")
	}
}

func TestYogaPlaygroundContentBoxIncludesPadding(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1000, 900)
	defer h.Close()

	borderBox := playgroundStage(t, h).Bounds()
	applyPlayground(t, h, app, func() { app.playBox = "content-box" })
	contentBox := playgroundStage(t, h).Bounds()
	if contentBox.W-borderBox.W != 48 || contentBox.H-borderBox.H != 48 {
		t.Fatalf("content-box did not include padding: border=%+v content=%+v", borderBox, contentBox)
	}
	applyPlayground(t, h, app, func() { app.playPadding = 32 })
	withPadding := playgroundStage(t, h).Bounds()
	if withPadding.W-contentBox.W != 16 || withPadding.H-contentBox.H != 16 {
		t.Fatalf("padding change did not update content-box: before=%+v after=%+v", contentBox, withPadding)
	}

	h.Root().ByText("重置").Click()
	if app.playBox != "border-box" || app.playPadding != 24 || app.playGap != 12 || app.playDirection != "row" || app.playAlign != "stretch" || app.playContent != "flex-start" {
		t.Fatalf("reset did not restore playground defaults: %+v", app)
	}
	if !h.Root().ByText("border-box").Exists() {
		t.Fatal("reset restored application state but left a stale Select label")
	}
}

func TestYogaPlaygroundPaddingSliderAndRTLSwitch(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1000, 900)
	defer h.Close()

	label := h.Root().ByText("padding 24").Bounds()
	thumb := h.Root().Find(func(q *ui.Query) bool {
		b := q.Bounds()
		return b.W == 18 && b.H == 18 && b.Y >= label.Y && b.Y <= label.Y+40
	})
	if !thumb.Exists() || !thumb.Drag(220, 0) || app.playPadding != 32 {
		t.Fatalf("padding slider did not reach 32: %v", app.playPadding)
	}
	switches := 0
	for _, node := range h.AccessibilitySnapshot() {
		if node.Role == ui.AccessibilitySwitch {
			switches++
			if switches == 2 {
				h.MouseDown(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
			}
		}
	}
	if switches != 2 || !app.playRTL {
		t.Fatalf("RTL switch did not update: switches=%d rtl=%v", switches, app.playRTL)
	}
	first, second := h.Root().ByText("01").Bounds(), h.Root().ByText("02").Bounds()
	if first.X <= second.X {
		t.Fatalf("RTL switch did not reverse row: first=%+v second=%+v", first, second)
	}
}

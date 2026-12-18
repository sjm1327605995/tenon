package main

import (
	"fmt"
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
	"github.com/sjm1327605995/tenon/yoga"
)

type playgroundCase struct {
	direction, justify, align, content, self, box string
	gap, padding                                  float32
	wrap, rtl                                     bool
}

func (c playgroundCase) String() string {
	return fmt.Sprintf("direction=%s justify=%s align=%s content=%s self=%s box=%s gap=%v padding=%v wrap=%v rtl=%v", c.direction, c.justify, c.align, c.content, c.self, c.box, c.gap, c.padding, c.wrap, c.rtl)
}

func referenceAlign(value string) yoga.Align {
	switch value {
	case "stretch":
		return yoga.AlignStretch
	case "center":
		return yoga.AlignCenter
	case "flex-end":
		return yoga.AlignFlexEnd
	case "baseline":
		return yoga.AlignBaseline
	case "space-between":
		return yoga.AlignSpaceBetween
	case "space-around":
		return yoga.AlignSpaceAround
	case "space-evenly":
		return yoga.AlignSpaceEvenly
	default:
		return yoga.AlignFlexStart
	}
}

func referencePlayground(c playgroundCase, stage *ui.Query) (*yoga.Node, []*yoga.Node) {
	root := yoga.NewNode()
	root.StyleSetWidth(560)
	root.StyleSetMaxWidth(560)
	root.StyleSetMinHeight(280)
	root.StyleSetPadding(yoga.EdgeAll, c.padding)
	root.StyleSetGap(yoga.GutterAll, c.gap)
	switch c.direction {
	case "column", "column-reverse":
		root.StyleSetHeight(560)
	}
	switch c.direction {
	case "row":
		root.StyleSetFlexDirection(yoga.FlexDirectionRow)
	case "row-reverse":
		root.StyleSetFlexDirection(yoga.FlexDirectionRowReverse)
	case "column":
		root.StyleSetFlexDirection(yoga.FlexDirectionColumn)
	case "column-reverse":
		root.StyleSetFlexDirection(yoga.FlexDirectionColumnReverse)
	}
	justifies := map[string]yoga.Justify{
		"flex-start": yoga.JustifyFlexStart, "center": yoga.JustifyCenter, "flex-end": yoga.JustifyFlexEnd,
		"space-between": yoga.JustifySpaceBetween, "space-around": yoga.JustifySpaceAround, "space-evenly": yoga.JustifySpaceEvenly,
	}
	root.StyleSetJustifyContent(justifies[c.justify])
	root.StyleSetAlignItems(referenceAlign(c.align))
	root.StyleSetAlignContent(referenceAlign(c.content))
	if c.wrap {
		root.StyleSetFlexWrap(yoga.WrapWrap)
	}
	if c.rtl {
		root.StyleSetDirection(yoga.DirectionRTL)
	} else {
		root.StyleSetDirection(yoga.DirectionLTR)
	}
	if c.box == "content-box" {
		root.StyleSetBoxSizing(yoga.BoxSizingContentBox)
	}
	children := make([]*yoga.Node, 5)
	for i, height := range []float32{64, 94, 64, 84, 64} {
		child := yoga.NewNode()
		width := float32(74)
		if i == 3 {
			width = 110
		}
		child.StyleSetWidth(width)
		textBounds := stage.Child(i).Child(0).Bounds()
		textHeight := textBounds.H
		child.SetBaselineFunc(func(_ *yoga.Node, _, height float32) float32 {
			return (height + textHeight) / 2
		})
		if i != 1 || c.self != "stretch" {
			child.StyleSetHeight(height)
		} else {
			child.SetMeasureFunc(func(_ *yoga.Node, _ float32, _ yoga.MeasureMode, _ float32, _ yoga.MeasureMode) yoga.Size {
				return yoga.Size{Width: textBounds.W, Height: textHeight}
			})
		}
		if i == 1 {
			switch c.self {
			case "auto":
				child.StyleSetAlignSelf(yoga.AlignAuto)
			default:
				child.StyleSetAlignSelf(referenceAlign(c.self))
			}
		}
		root.InsertChild(child, uint32(i))
		children[i] = child
	}
	direction := yoga.DirectionLTR
	if c.rtl {
		direction = yoga.DirectionRTL
	}
	root.CalculateLayout(1000, yoga.Undefined, direction)
	return root, children
}

func closeLayout(a, b float32) bool {
	return closeLayoutDelta(a, b, 0.05)
}

func closeLayoutDelta(a, b, tolerance float32) bool {
	difference := a - b
	return difference < tolerance && difference > -tolerance
}

func TestYogaPlaygroundMatchesIndependentYogaCombinations(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1000, 900)
	defer h.Close()

	directions := []string{"row", "row-reverse", "column", "column-reverse"}
	justifies := []string{"flex-start", "center", "flex-end", "space-between", "space-around", "space-evenly"}
	aligns := []string{"stretch", "flex-start", "center", "flex-end", "baseline"}
	contents := []string{"flex-start", "center", "flex-end", "space-between", "space-around", "space-evenly", "stretch"}
	selves := []string{"auto", "flex-start", "center", "flex-end", "baseline"}
	paddings := []float32{0, 19, 32}
	index := 0
	for _, direction := range directions {
		for _, justify := range justifies {
			for _, wrap := range []bool{false, true} {
				for _, rtl := range []bool{false, true} {
					c := playgroundCase{
						direction: direction, justify: justify,
						align: aligns[index%len(aligns)], content: contents[(index/2)%len(contents)],
						self: selves[(index/4)%len(selves)], box: []string{"border-box", "content-box"}[(index/5)%2],
						gap: []float32{12, 32}[index%2], padding: paddings[index%len(paddings)], wrap: wrap, rtl: rtl,
					}
					applyPlayground(t, h, app, func() {
						app.playDirection, app.playJustify = c.direction, c.justify
						app.playAlign, app.playContent, app.playSelf = c.align, c.content, c.self
						app.playBox, app.playGap, app.playPadding = c.box, c.gap, c.padding
						app.playWrap, app.playRTL = c.wrap, c.rtl
					})
					stage := playgroundStage(t, h)
					expected, expectedChildren := referencePlayground(c, stage)
					actualBounds := stage.Bounds()
					if !closeLayout(actualBounds.W, expected.LayoutWidth()) || !closeLayout(actualBounds.H, expected.LayoutHeight()) {
						t.Fatalf("%s: stage=%+v want %vx%v", c, actualBounds, expected.LayoutWidth(), expected.LayoutHeight())
					}
					for i, expectedChild := range expectedChildren {
						actual := stage.Child(i).Bounds()
						wantX, wantY := actualBounds.X+expectedChild.LayoutLeft(), actualBounds.Y+expectedChild.LayoutTop()
						positionTolerance := float32(1.01)
						if !closeLayoutDelta(actual.X, wantX, positionTolerance) || !closeLayoutDelta(actual.Y, wantY, positionTolerance) ||
							!closeLayout(actual.W, expectedChild.LayoutWidth()) || !closeLayout(actual.H, expectedChild.LayoutHeight()) {
							t.Fatalf("%s: child %d=%+v want x=%v y=%v w=%v h=%v", c, i, actual, wantX, wantY, expectedChild.LayoutWidth(), expectedChild.LayoutHeight())
						}
					}
					index++
				}
			}
		}
	}
	if index != 96 {
		t.Fatalf("combination count=%d, want 96", index)
	}
}

func TestYogaPlaygroundReportedColumnFlexEndCombination(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1000, 900)
	defer h.Close()
	applyPlayground(t, h, app, func() {
		app.playDirection, app.playJustify = "column", "flex-end"
		app.playAlign, app.playContent, app.playSelf = "stretch", "flex-start", "auto"
		app.playBox, app.playGap, app.playPadding = "border-box", 12, 19
		app.playWrap, app.playRTL = false, true
	})
	stage := playgroundStage(t, h).Bounds()
	last := playgroundStage(t, h).Child(4).Bounds()
	if !closeLayout(last.Y+last.H, stage.Y+stage.H-19) {
		t.Fatalf("reported combination does not align content to the bottom: stage=%+v last=%+v", stage, last)
	}
	first := playgroundStage(t, h).Child(0).Bounds()
	if !closeLayout(first.X+first.W, stage.X+stage.W-19) {
		t.Fatalf("RTL did not align content to the right padding edge: stage=%+v first=%+v", stage, first)
	}
}

func TestYogaPlaygroundColumnJustifyHasFreeSpace(t *testing.T) {
	app := &docsApp{page: "layout"}
	h := ui.Mount(ui.Render(app), 1000, 900)
	defer h.Close()
	applyPlayground(t, h, app, func() { app.playDirection, app.playJustify = "column", "flex-start" })
	start := h.Root().ByText("01").Bounds().Y
	applyPlayground(t, h, app, func() { app.playJustify = "flex-end" })
	end := h.Root().ByText("01").Bounds().Y
	if end <= start {
		t.Fatalf("column flex-end has no observable free space: start=%v end=%v", start, end)
	}
}

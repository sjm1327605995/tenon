package ui

import (
	"math"
	"testing"

	"github.com/sjm1327605995/tenon/yoga"
)

func TestGenericLengthsPreserveUnitsAndCustomNumericTypes(t *testing.T) {
	type devicePixels float64
	type ratio float32
	if got := Px(devicePixels(12.5)); got.Unit() != yoga.UnitPoint || got.Value() != 12.5 {
		t.Fatalf("Px() = %#v, want 12.5 points", got)
	}
	if got := Pct(ratio(42.5)); got.Unit() != yoga.UnitPercent || got.Value() != 42.5 {
		t.Fatalf("Pct() = %#v, want 42.5 percent", got)
	}
	if got := Auto(); got.Unit() != yoga.UnitAuto || !yoga.IsNaN(got.Value()) {
		t.Fatalf("Auto() = %#v", got)
	}
	if got := (Length{}); got.Unit() != yoga.UnitUndefined || got != Unset() {
		t.Fatalf("zero Length = %#v, want unset", got)
	}
}

func TestEveryYogaEnumPropertyReachesNode(t *testing.T) {
	node := yoga.NewNode()
	style := styleWith(
		Direction(yoga.DirectionRTL),
		FlexDirection(yoga.FlexDirectionRowReverse),
		JustifyContent(yoga.JustifySpaceEvenly),
		AlignContent(yoga.AlignSpaceAround),
		AlignItems(yoga.AlignBaseline),
		AlignSelf(yoga.AlignFlexEnd),
		PositionType(yoga.PositionTypeStatic),
		FlexWrap(yoga.WrapWrapReverse),
		Overflow(yoga.OverflowScroll),
		Display(yoga.DisplayContents),
		BoxSizing(yoga.BoxSizingContentBox),
		Flex(2), Grow(3), Shrink(4), AspectRatio(1.5),
	)
	syncLayout(node, style.layout, 1)

	checks := []struct {
		name string
		got  any
		want any
	}{
		{"direction", node.StyleGetDirection(), yoga.DirectionRTL},
		{"flex-direction", node.StyleGetFlexDirection(), yoga.FlexDirectionRowReverse},
		{"justify-content", node.StyleGetJustifyContent(), yoga.JustifySpaceEvenly},
		{"align-content", node.StyleGetAlignContent(), yoga.AlignSpaceAround},
		{"align-items", node.StyleGetAlignItems(), yoga.AlignBaseline},
		{"align-self", node.StyleGetAlignSelf(), yoga.AlignFlexEnd},
		{"position-type", node.StyleGetPositionType(), yoga.PositionTypeStatic},
		{"flex-wrap", node.StyleGetFlexWrap(), yoga.WrapWrapReverse},
		{"overflow", node.StyleGetOverflow(), yoga.OverflowScroll},
		{"display", node.StyleGetDisplay(), yoga.DisplayContents},
		{"box-sizing", node.StyleGetBoxSizing(), yoga.BoxSizingContentBox},
		{"flex", node.StyleGetFlex(), float32(2)},
		{"flex-grow", node.StyleGetFlexGrow(), float32(3)},
		{"flex-shrink", node.StyleGetFlexShrink(), float32(4)},
		{"aspect-ratio", node.StyleGetAspectRatio(), float32(1.5)},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %v, want %v", check.name, check.got, check.want)
		}
	}
	if !style.clip {
		t.Fatal("overflow scroll did not enable paint clipping")
	}
}

func TestEveryYogaLengthFamilyReachesNode(t *testing.T) {
	node := yoga.NewNode()
	style := styleWith(
		WidthValue(Pct(60)), HeightValue(Auto()),
		MinDimension(yoga.DimensionWidth, Pct(20)),
		MinDimension(yoga.DimensionHeight, Px(30)),
		MaxDimension(yoga.DimensionWidth, Pct(80)),
		MaxDimension(yoga.DimensionHeight, Px(90)),
		FlexBasisValue(Pct(25)),
		MarginAt(yoga.EdgeStart, Pct(5)),
		MarginAt(yoga.EdgeEnd, Auto()),
		PaddingAt(yoga.EdgeHorizontal, Pct(10)),
		PaddingAt(yoga.EdgeTop, Px(7)),
		BorderAt(yoga.EdgeLeft, Px(3)),
		Inset(yoga.EdgeRight, Pct(15)),
		Inset(yoga.EdgeBottom, Auto()),
		GapAt(yoga.GutterRow, Px(8)),
		GapAt(yoga.GutterColumn, Pct(10)),
	)
	syncLayout(node, style.layout, 2)

	assertValue := func(name string, got yoga.Value, unit yoga.Unit, value float32) {
		t.Helper()
		if got.GetUnit() != unit || (unit != yoga.UnitAuto && got.GetValue() != value) {
			t.Errorf("%s = (%v, %v), want (%v, %v)", name, got.GetUnit(), got.GetValue(), unit, value)
		}
	}
	if got := node.StyleGetWidth(); got != 60 {
		t.Errorf("width = %v, want 60%%", got)
	}
	if !yoga.IsNaN(node.StyleGetHeight()) {
		t.Errorf("height = %v, want auto", node.StyleGetHeight())
	}
	assertValue("min-width", node.StyleGetMinWidth(), yoga.UnitPercent, 20)
	assertValue("min-height", node.StyleGetMinHeight(), yoga.UnitPoint, 60)
	assertValue("max-width", node.StyleGetMaxWidth(), yoga.UnitPercent, 80)
	assertValue("max-height", node.StyleGetMaxHeight(), yoga.UnitPoint, 180)
	assertValue("flex-basis", node.StyleGetFlexBasis(), yoga.UnitPercent, 25)
	assertValue("margin-start", node.StyleGetMargin(yoga.EdgeStart), yoga.UnitPercent, 5)
	assertValue("margin-end", node.StyleGetMargin(yoga.EdgeEnd), yoga.UnitAuto, 0)
	assertValue("padding-left", node.StyleGetPadding(yoga.EdgeLeft), yoga.UnitPercent, 10)
	assertValue("padding-top", node.StyleGetPadding(yoga.EdgeTop), yoga.UnitPoint, 14)
	if got := node.StyleGetBorder(yoga.EdgeLeft); got != 6 {
		t.Errorf("border-left = %v, want 6", got)
	}
	assertValue("right", node.StyleGetPosition(yoga.EdgeRight), yoga.UnitPercent, 15)
	assertValue("bottom", node.StyleGetPosition(yoga.EdgeBottom), yoga.UnitAuto, 0)
	if got := node.StyleGetGap(yoga.GutterRow); got != 16 {
		t.Errorf("row-gap = %v, want 16", got)
	}
	if got := node.StyleGetGap(yoga.GutterColumn); got != 10 {
		t.Errorf("column-gap = %v, want 10%%", got)
	}
}

func TestLayoutStyleReplacementClearsRemovedProperties(t *testing.T) {
	node := yoga.NewNode()
	syncLayout(node, styleWith(
		MinWidth(20), MaxHeightPct(80), Margin(4), Padding(8), Border(2, Black),
		Left(10), Gap(12), AspectRatio(2), FlexBasis(30), Display(yoga.DisplayNone),
	).layout, 1)
	syncLayout(node, newStyleProps().layout, 1)

	if got := node.StyleGetMinWidth(); !got.IsUndefined() {
		t.Fatalf("removed min-width = %#v, want undefined", got)
	}
	if got := node.StyleGetMaxHeight(); !got.IsUndefined() {
		t.Fatalf("removed max-height = %#v, want undefined", got)
	}
	if got := node.StyleGetMargin(yoga.EdgeLeft); !got.IsUndefined() {
		t.Fatalf("removed margin = %#v, want undefined", got)
	}
	if got := node.StyleGetPadding(yoga.EdgeLeft); !got.IsUndefined() {
		t.Fatalf("removed padding = %#v, want undefined", got)
	}
	if got := node.StyleGetBorder(yoga.EdgeLeft); !yoga.IsNaN(got) {
		t.Fatalf("removed border = %v, want undefined", got)
	}
	if got := node.StyleGetPosition(yoga.EdgeLeft); !got.IsUndefined() {
		t.Fatalf("removed inset = %#v, want undefined", got)
	}
	if got := node.StyleGetGap(yoga.GutterAll); !yoga.IsNaN(got) {
		t.Fatalf("removed gap = %v, want undefined", got)
	}
	if !yoga.IsNaN(node.StyleGetAspectRatio()) || node.StyleGetFlexBasis().GetUnit() != yoga.UnitAuto {
		t.Fatal("removed aspect-ratio or flex-basis remained effective")
	}
	if node.StyleGetDisplay() != yoga.DisplayFlex {
		t.Fatal("removed display did not restore flex")
	}
}

func TestCompleteLayoutOptionsProduceExpectedBounds(t *testing.T) {
	h := MountDefault(Div(Style(
		Row, Direction(yoga.DirectionRTL), BoxSizing(yoga.BoxSizingContentBox),
		Width(220), Height(80), Padding(10), ColumnGap(10),
	),
		Div(Style(Width(40), Height(20), AlignSelf(yoga.AlignFlexEnd), MarginAt(yoga.EdgeStart, Px(5)))),
		Div(Style(FlexBasisPct(50), AspectRatio(2))),
	))
	defer h.Close()

	first := h.g.rootRN.children[0].bounds
	second := h.g.rootRN.children[1].bounds
	if first.X != 185 || first.Y != 70 || first.W != 40 || first.H != 20 {
		t.Fatalf("RTL, logical margin and align-self bounds = %+v", first)
	}
	if second.W != 110 || second.H != 55 {
		t.Fatalf("percentage flex-basis and aspect-ratio bounds = %+v", second)
	}
	if got := h.Root().Bounds(); got.W != 240 || got.H != 100 {
		t.Fatalf("content-box root bounds = %+v, want 240x100", got)
	}
}

func TestIconAndVectorKeepIntrinsicAlignSelf(t *testing.T) {
	h := MountDefault(Div(Style(Row, Height(100)), Icon(IconCheck, 20), Vector("M0 0h10v10", 10, 10, 1)))
	defer h.Close()
	for i, child := range h.g.rootRN.children {
		if got := child.yn.StyleGetAlignSelf(); got != yoga.AlignCenter {
			t.Fatalf("child %d align-self = %v, want center", i, got)
		}
	}
}

func TestInvalidLengthUnitsFailAtStyleConstruction(t *testing.T) {
	checks := []StyleOpt{
		PaddingAt(yoga.EdgeAll, Auto()),
		BorderAt(yoga.EdgeAll, Pct(10)),
		MinDimension(yoga.DimensionWidth, Auto()),
		GapAt(yoga.GutterAll, Auto()),
	}
	for _, option := range checks {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("invalid length did not panic")
				}
			}()
			option(nil)
		}()
	}
}

func TestUnsetAndNaNRestoreYogaDefaults(t *testing.T) {
	node := yoga.NewNode()
	syncLayout(node, styleWith(Width(100), Grow(1), AspectRatio(2)).layout, 1)
	syncLayout(node, styleWith(
		WidthValue(Unset()), Grow(float32(math.NaN())), AspectRatio(float32(math.NaN())),
	).layout, 1)
	if !yoga.IsNaN(node.StyleGetWidth()) || !yoga.IsNaN(node.StyleGetFlexGrow()) || !yoga.IsNaN(node.StyleGetAspectRatio()) {
		t.Fatal("unset/NaN did not clear previous scalar values")
	}
}

package ui

import (
	"testing"

	"github.com/sjm1327605995/tenon/yoga"
)

func TestFlexShorthandNotClobberedByDefaultZero(t *testing.T) {
	h := MountDefault(Div(Style(Row, Width(300), Height(60)),
		Div(Style(Width(100), Height(40))),
		Div(Style(Flex(1), Height(40))),
	))
	defer h.Close()

	second := h.g.rootRN.children[1].bounds
	if second.W != 200 {
		t.Fatalf("Flex(1) child width = %v, want 200 (grow=1 should not be clobbered to 0)", second.W)
	}
	if second.X != 100 {
		t.Fatalf("Flex(1) child X = %v, want 100", second.X)
	}

	// Explicit Grow/Shrink still overrides Flex shorthand.
	node := yoga.NewNode()
	syncLayout(node, styleWith(Flex(2), Grow(3), Shrink(4)).layout, 1)
	if node.StyleGetFlexGrow() != 3 || node.StyleGetFlexShrink() != 4 {
		t.Fatalf("explicit Grow/Shrink overridden: grow=%v shrink=%v", node.StyleGetFlexGrow(), node.StyleGetFlexShrink())
	}

	// Removing Flex restores default grow=0, shrink=0.
	syncLayout(node, newStyleProps().layout, 1)
	if node.StyleGetFlexGrow() != 0 || node.StyleGetFlexShrink() != 0 {
		t.Fatalf("removed Flex did not restore 0 defaults: grow=%v shrink=%v", node.StyleGetFlexGrow(), node.StyleGetFlexShrink())
	}
}

func TestScrollContentHIncludesChildMarginAndContainerPaddingBorder(t *testing.T) {
	h := Mount(ScrollView(
		Style(Width(200), Height(100), Padding(10), Border(2, Black)),
		Div(Style(Height(150), MarginAt(yoga.EdgeBottom, Px(15)))),
	), 200, 100)
	defer h.Close()

	sc := h.g.rootRN
	// top padding (10) + top border (2) + child height (150) + child bottom margin (15)
	// + bottom padding (10) + bottom border (2) = 189
	const wantContentH = float32(189)
	if sc.contentH != wantContentH {
		t.Fatalf("scroll contentH = %v, want %v", sc.contentH, wantContentH)
	}
	if sc.scrollY = 999; true {
		computeBounds(sc, 0, 0)
	}
	const wantMaxScroll = wantContentH - 100
	if sc.scrollY != wantMaxScroll {
		t.Fatalf("clamped scrollY = %v, want %v", sc.scrollY, wantMaxScroll)
	}
}

func TestSyncLayoutEdgeDiffClearsRemovedAndKeepsShorthands(t *testing.T) {
	root := yoga.NewNode()
	root.StyleSetWidth(200)
	root.StyleSetHeight(100)
	child := yoga.NewNode()
	root.InsertChild(child, 0)

	// 1. Apply EdgeAll + specific EdgeLeft override across margin, padding, border, position.
	syncLayout(child, styleWith(
		Width(80), Height(40),
		Margin(5), MarginAt(yoga.EdgeLeft, Px(15)),
		Padding(4), PaddingAt(yoga.EdgeLeft, Px(12)),
		Border(1, Black), BorderAt(yoga.EdgeLeft, Px(6)),
		Inset(yoga.EdgeLeft, Px(10)), Inset(yoga.EdgeTop, Px(8)),
	).layout, 1)
	root.CalculateLayout(200, 100, yoga.DirectionLTR)
	if child.LayoutLeft() != 25 || child.LayoutTop() != 13 {
		t.Fatalf("initial layout = (%v, %v), want (25, 13)", child.LayoutLeft(), child.LayoutTop())
	}
	if child.LayoutPadding(yoga.EdgeLeft) != 12 || child.LayoutBorder(yoga.EdgeLeft) != 6 {
		t.Fatalf("initial left padding/border = (%v, %v), want (12, 6)",
			child.LayoutPadding(yoga.EdgeLeft), child.LayoutBorder(yoga.EdgeLeft))
	}

	// 2. Remove EdgeLeft overrides while keeping EdgeAll shorthands + remove Inset.
	syncLayout(child, styleWith(
		Width(80), Height(40),
		Margin(5), Padding(4), Border(1, Black),
	).layout, 1)
	root.CalculateLayout(200, 100, yoga.DirectionLTR)
	if child.LayoutLeft() != 5 || child.LayoutTop() != 5 {
		t.Fatalf("after removing EdgeLeft/Inset layout = (%v, %v), want (5, 5)", child.LayoutLeft(), child.LayoutTop())
	}
	if child.LayoutPadding(yoga.EdgeLeft) != 4 || child.LayoutBorder(yoga.EdgeLeft) != 1 {
		t.Fatalf("EdgeAll fallback failed: padding=%v border=%v, want (4, 1)",
			child.LayoutPadding(yoga.EdgeLeft), child.LayoutBorder(yoga.EdgeLeft))
	}

	// 3. Remove all edges completely.
	syncLayout(child, styleWith(Width(80), Height(40)).layout, 1)
	root.CalculateLayout(200, 100, yoga.DirectionLTR)
	if child.LayoutLeft() != 0 || child.LayoutTop() != 0 ||
		child.LayoutPadding(yoga.EdgeLeft) != 0 || child.LayoutBorder(yoga.EdgeLeft) != 0 {
		t.Fatalf("cleared edges left non-zero layout: left=%v top=%v pad=%v border=%v",
			child.LayoutLeft(), child.LayoutTop(), child.LayoutPadding(yoga.EdgeLeft), child.LayoutBorder(yoga.EdgeLeft))
	}
}

package shadcn

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestFloatPanelPicksRoomierSideWhenNeitherFits(t *testing.T) {
	// Viewport is 300x200. Anchor is near the bottom (Y=150, H=24).
	// Below space: 200 - 8 - (150+24+6) = 12px.
	// Above space: 150 - 6 - 8 = 136px.
	// Panel content is 180px tall (fits in NEITHER side completely),
	// so it must flip to the roomier side (above), clamp MaxHeight to 136px,
	// and never overlap the anchor trigger (bottom <= 150 - 6 = 144).
	anchor := ui.Rect{X: 20, Y: 150, W: 100, H: 24}
	h := ui.Mount(floatPanel(
		ui.LightTheme,
		anchor,
		func() {},
		120,
		[]ui.StyleOpt{ui.Column},
		ui.Div(ui.Style(ui.Height(180)), ui.Text("TallPanel")),
	), 300, 200)
	defer h.Close()

	// Allow measure frames so rect.H converges after MaxHeight tightening.
	h.Step(16)
	h.Step(16)
	scrollBounds := h.Overlays()[0].ByKind("scroll").Bounds()
	if scrollBounds.H > 136.5 {
		t.Fatalf("expected panel height clamped to available above space (<=136), got H=%v", scrollBounds.H)
	}
	if scrollBounds.Y < 7.5 || scrollBounds.Y > 9.0 {
		t.Fatalf("expected panel top near marginY=8, got Y=%v", scrollBounds.Y)
	}
	if scrollBottom := scrollBounds.Y + scrollBounds.H; scrollBottom > anchor.Y-6+0.5 {
		t.Fatalf("tall panel overlapped anchor: bottom=%v, anchorTop-gap=%v", scrollBottom, anchor.Y-6)
	}
}

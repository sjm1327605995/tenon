package shadcn

import (
	"math"
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

type chartArcCounter struct {
	moves, lines int
	minX, maxX   float32
	init         bool
}

func (c *chartArcCounter) rec(x float32) {
	if !c.init || x < c.minX {
		c.minX = x
	}
	if !c.init || x > c.maxX {
		c.maxX = x
	}
	c.init = true
}

func (c *chartArcCounter) MoveTo(x, _ float32) { c.moves++; c.rec(x) }
func (c *chartArcCounter) LineTo(x, _ float32) { c.lines++; c.rec(x) }
func (c *chartArcCounter) CubeTo(_, _, _, _, x, _ float32) {
	c.rec(x)
}
func (c *chartArcCounter) QuadTo(_, _, x, _ float32) { c.rec(x) }
func (c *chartArcCounter) ClosePath()                {}

func TestPieSlicePathFullCircleIsNotDegenerate(t *testing.T) {
	d := pieSlicePath(90, 90, 80, -math.Pi/2, 1.0)
	var c chartArcCounter
	ui.ParseSVGPath(d, 1, &c)
	if c.moves != 1 || c.lines < 8 {
		t.Fatalf("full circle path degenerated: moves=%d lines=%d d=%s", c.moves, c.lines, d)
	}
	if span := c.maxX - c.minX; span < 150 {
		t.Fatalf("full circle width=%.1f, want ~160 (d=%s)", span, d)
	}

	// Negative slice values must not cancel out positive slices.
	h := ui.MountDefault(PieChart(PieChartProps{
		Size: 120,
		Slices: []PieSlice{
			{Value: 100, Color: ui.Hex("#6657e8")},
			{Value: -20, Color: ui.Hex("#ef4444")},
		},
	}))
	defer h.Close()
	if h.Root().Bounds().W != 120 || h.Root().Bounds().H != 120 {
		t.Fatalf("unexpected pie bounds: %+v", h.Root().Bounds())
	}
}

func TestBarChartNormalizesSmallPositiveAndClampsNegative(t *testing.T) {
	h := ui.Mount(BarChart(BarChartProps{
		Data:   []float32{0.2, 0.4},
		Labels: []string{"A", "B"},
		Width:  200,
		Height: 126, // barArea = 100
	}), 300, 200)
	defer h.Close()

	var barHeights []float32
	for _, q := range h.Root().FindAll(func(q *ui.Query) bool {
		return q.Kind() == "box" && q.Bounds().W == 26
	}) {
		barHeights = append(barHeights, q.Bounds().H)
	}
	if len(barHeights) != 2 {
		t.Fatalf("got %d bars, want 2", len(barHeights))
	}
	if math.Abs(float64(barHeights[1]-100)) > 1 || math.Abs(float64(barHeights[0]-50)) > 1 {
		t.Fatalf("fractional bars not normalized: heights=%v want ~[50 100]", barHeights)
	}

	h2 := ui.Mount(BarChart(BarChartProps{
		Data:   []float32{-10, 5},
		Labels: []string{"Neg", "Pos"},
		Width:  200,
		Height: 20, // < 26, barArea must clamp to 0
	}), 300, 200)
	defer h2.Close()
	for _, q := range h2.Root().FindAll(func(q *ui.Query) bool {
		return q.Kind() == "box" && q.Bounds().W == 26
	}) {
		if q.Bounds().H < 0 {
			t.Fatalf("bar height must not be negative: %+v", q.Bounds())
		}
	}
}

func TestCarouselClampsIndexWhenSlidesShrink(t *testing.T) {
	count := 3
	app := func(_ struct{}) *ui.Node {
		slides := make([]*ui.Node, 0, count)
		for i := 0; i < count; i++ {
			slides = append(slides, ui.Text("S"))
		}
		return Carousel(CarouselProps{Slides: slides, Width: 200, Height: 100})
	}
	h := ui.Mount(ui.Use(app, struct{}{}), 400, 300)
	defer h.Close()

	// Advance to last slide (index 2).
	next := h.Root().ByText("›")
	next.Click()
	next.Click()
	h.Step(400)

	// Shrink slides to 1 and trigger re-render via clicking prev.
	count = 1
	h.Root().ByText("‹").Click()
	h.Step(400)

	if h.Root().ByText("S").Bounds().X < 0 {
		t.Fatalf("carousel slide drifted off-screen after shrinking: %+v", h.Root().ByText("S").Bounds())
	}
}

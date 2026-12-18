package icons

import (
	"math"
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

type boundsSink struct {
	moves                  int
	minX, minY, maxX, maxY float32
	invalidCoord           bool
}

func (p *boundsSink) record(x, y float32) {
	if math.IsNaN(float64(x)) || math.IsNaN(float64(y)) || math.IsInf(float64(x), 0) || math.IsInf(float64(y), 0) {
		p.invalidCoord = true
		return
	}
	if p.moves == 0 {
		p.minX, p.maxX = x, x
		p.minY, p.maxY = y, y
		return
	}
	if x < p.minX {
		p.minX = x
	}
	if x > p.maxX {
		p.maxX = x
	}
	if y < p.minY {
		p.minY = y
	}
	if y > p.maxY {
		p.maxY = y
	}
}

func (p *boundsSink) MoveTo(x, y float32) {
	p.record(x, y)
	p.moves++
}
func (p *boundsSink) LineTo(x, y float32) { p.record(x, y) }
func (p *boundsSink) CubeTo(x1, y1, x2, y2, x, y float32) {
	p.record(x1, y1)
	p.record(x2, y2)
	p.record(x, y)
}
func (p *boundsSink) QuadTo(x1, y1, x, y float32) {
	p.record(x1, y1)
	p.record(x, y)
}
func (p *boundsSink) ClosePath() {}

func TestCompleteCatalogProducesGeometry(t *testing.T) {
	if Count() < 1500 || len(Names()) != Count() {
		t.Fatalf("catalog count = %d, names = %d", Count(), len(Names()))
	}
	for _, name := range Names() {
		path := MustPath(name)
		if path == "" {
			t.Fatalf("%s has empty geometry", name)
		}
		var sink boundsSink
		ui.ParseSVGPath(path, 1, &sink)
		if sink.moves == 0 {
			t.Fatalf("%s produced no SVG geometry", name)
		}
		if sink.invalidCoord {
			t.Fatalf("%s produced NaN/Inf coordinate", name)
		}
		// Lucide 图标均基于 24×24 viewBox，防止拼接 m 命令漂移出画布（如旧版 alarm-clock-check 漂移到 29,34）。
		if sink.minX < -2 || sink.minY < -2 || sink.maxX > 26 || sink.maxY > 26 {
			t.Fatalf("%s geometry out of 24x24 viewBox bounds: [%.2f..%.2f, %.2f..%.2f] path=%s",
				name, sink.minX, sink.maxX, sink.minY, sink.maxY, path)
		}
	}
}

func TestIconAPI(t *testing.T) {
	if Icon("house", 20) == nil {
		t.Fatal("house returned nil")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("unknown icon did not panic")
		}
	}()
	MustPath("not-a-lucide-icon")
}

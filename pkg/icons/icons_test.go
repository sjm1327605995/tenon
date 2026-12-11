package icons

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

type pathCounter struct{ moves int }

func (p *pathCounter) MoveTo(x, y float32)                 { p.moves++ }
func (p *pathCounter) LineTo(x, y float32)                 {}
func (p *pathCounter) CubeTo(x1, y1, x2, y2, x, y float32) {}
func (p *pathCounter) QuadTo(x1, y1, x, y float32)         {}
func (p *pathCounter) ClosePath()                          {}

func TestCompleteCatalogProducesGeometry(t *testing.T) {
	if Count() < 1500 || len(Names()) != Count() {
		t.Fatalf("catalog count = %d, names = %d", Count(), len(Names()))
	}
	for _, name := range Names() {
		path := MustPath(name)
		if path == "" {
			t.Fatalf("%s has empty geometry", name)
		}
		var counter pathCounter
		ui.ParseSVGPath(path, 1, &counter)
		if counter.moves == 0 {
			t.Fatalf("%s produced no SVG geometry", name)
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

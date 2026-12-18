package shadcn

import (
	"math"
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestCommandAutoFocusAndTrap(t *testing.T) {
	selected := ""
	h := ui.Mount(ui.Use(func(_ struct{}) *ui.Node {
		open, setOpen := ui.UseState(false)
		return ui.Div(ui.Style(ui.Column),
			ui.Button(ui.OnClick(func() { setOpen(true) }), ui.Text("OpenCmd")),
			Command(CommandProps{
				Open:    open,
				OnClose: func() { setOpen(false) },
				Items: []CommandItem{
					{Label: "New File", OnSelect: func() { selected = "new" }},
					{Label: "Save All", OnSelect: func() { selected = "save" }},
				},
			}),
		)
	}, struct{}{}), 600, 400)
	defer h.Close()

	if !h.Root().ByText("OpenCmd").Click() {
		t.Fatal("OpenCmd button not clickable")
	}
	h.Step(200)
	if len(h.Overlays()) != 1 {
		t.Fatalf("expected 1 overlay after opening Command, got %d", len(h.Overlays()))
	}
	if h.Focused().Kind() != "input" {
		t.Fatalf("expected Command search input focused on open, got kind=%q", h.Focused().Kind())
	}

	// Selecting an item runs callback and closes.
	if !h.Overlays()[0].ByText("Save All").Click() || selected != "save" {
		t.Fatalf("selecting Save All failed: selected=%q", selected)
	}
	h.Step(200)
	if len(h.Overlays()) != 0 {
		t.Fatalf("expected Command overlay closed after selection")
	}
}

func TestResizableZeroWidthSafe(t *testing.T) {
	// Zero width must not produce NaN bounds when dragging.
	h := ui.Mount(Resizable(ResizableProps{
		Width:  0,
		Height: 100,
		Left:   ui.Text("L"),
		Right:  ui.Text("R"),
	}), 200, 120)
	defer h.Close()

	// Drag handle (6px wide at x=0).
	h.Hit(3, 50).Drag(20, 0)
	lb := h.Root().ByText("L").Bounds()
	if math.IsNaN(float64(lb.W)) || math.IsInf(float64(lb.W), 0) {
		t.Fatalf("Resizable left width became non-finite: %v", lb.W)
	}
}

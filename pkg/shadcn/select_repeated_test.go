package shadcn

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestSelectRepeatedOpenChangeAndReopen(t *testing.T) {
	app := func(_ struct{}) *ui.Node {
		value, setValue := ui.UseState("row")
		return Select(SelectProps{Value: value, Options: []string{"row", "row-reverse", "column", "column-reverse"}, Style: []ui.StyleOpt{ui.Width(220)}, OnChange: setValue})
	}
	h := ui.MountDefault(ui.Use(app, struct{}{}))
	defer h.Close()
	current := "row"
	for _, next := range []string{"row-reverse", "column", "column-reverse", "row"} {
		trigger := h.Root().ByText(current)
		bounds := trigger.Bounds()
		h.MouseDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
		if len(h.Overlays()) != 1 {
			t.Fatalf("%q -> %q: open produced %d overlays", current, next, len(h.Overlays()))
		}
		option := h.Overlays()[0].ByText(next)
		bounds = option.Bounds()
		h.MouseDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
		if len(h.Overlays()) != 0 || !h.Root().ByText(next).Exists() {
			t.Fatalf("%q -> %q: selection did not close and update", current, next)
		}
		current = next
	}
}

package shadcn

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestSelectOptionIsVisibleBeforeMeasurementSettles(t *testing.T) {
	h := ui.MountDefault(Select(SelectProps{Value: "row", Options: []string{"row", "column"}}))
	defer h.Close()
	row := h.Root().ByText("row").Bounds()
	h.MouseDown(row.X+row.W/2, row.Y+row.H/2)
	if len(h.Overlays()) != 1 {
		t.Fatal("select did not open")
	}
	for _, op := range h.Paint() {
		if op.Kind == "text" && op.Text == "column" {
			return
		}
	}
	t.Fatal("select option stayed transparent while panel measurement was unsettled")
}

func TestSelectControlledValueChangesWithoutEffectDelay(t *testing.T) {
	app := func(_ struct{}) *ui.Node {
		value, setValue := ui.UseState("row")
		return ui.VStack(8,
			Select(SelectProps{Value: value, Options: []string{"row", "column"}, OnChange: setValue}),
			Button(ButtonProps{OnClick: func() { setValue("row") }}, ui.Text("Reset")),
		)
	}
	h := ui.MountDefault(ui.Use(app, struct{}{}))
	defer h.Close()
	row := h.Root().ByText("row").Bounds()
	h.MouseDown(row.X+row.W/2, row.Y+row.H/2)
	column := h.Overlays()[0].ByText("column").Bounds()
	h.MouseDown(column.X+column.W/2, column.Y+column.H/2)
	if !h.Root().ByText("column").Exists() {
		t.Fatal("controlled selection did not update")
	}
	h.Root().ByText("Reset").Click()
	if !h.Root().ByText("row").Exists() {
		t.Fatal("controlled prop reset left a stale Select label")
	}
}

func TestSwitchCheckedAppearanceChangesImmediately(t *testing.T) {
	app := func(_ struct{}) *ui.Node {
		checked, setChecked := ui.UseState(false)
		return Switch(SwitchProps{Checked: checked, OnChange: setChecked})
	}
	h := ui.MountDefault(ui.Use(app, struct{}{}))
	defer h.Close()
	track := h.Root()
	thumb := track.Child(0)
	before := thumb.Bounds()
	if !track.Click() {
		t.Fatal("switch did not update controlled callback")
	}
	after := thumb.Bounds()
	if after.X-before.X != 14 {
		t.Fatalf("switch thumb moved %v logical pixels immediately, want 14", after.X-before.X)
	}
}

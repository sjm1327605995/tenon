package shadcn

import (
	"testing"
	"time"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestDatePickerFocusAndRestore(t *testing.T) {
	h := ui.Mount(ui.Use(func(_ struct{}) *ui.Node {
		d, set := ui.UseState(time.Time{})
		return DatePicker(DatePickerProps{
			Value:       d,
			OnChange:    set,
			Placeholder: "Pick date",
		})
	}, struct{}{}), 400, 400)
	defer h.Close()

	// Initial mount must not steal focus.
	if h.Focused().Exists() {
		t.Fatalf("DatePicker stole focus on initial mount: %q", h.Focused().AllText())
	}

	// Tab focuses the trigger.
	h.Tab()
	if got := h.Focused().AllText(); got != "Pick date" {
		t.Fatalf("Tab focus=%q, want %q", got, "Pick date")
	}

	// Enter opens the calendar overlay; Escape closes and restores focus to trigger.
	h.Enter()
	if len(h.Overlays()) != 1 {
		t.Fatalf("expected 1 overlay after opening DatePicker, got %d", len(h.Overlays()))
	}
	h.Escape()
	if len(h.Overlays()) != 0 {
		t.Fatal("Escape did not close DatePicker overlay")
	}
	if got := h.Focused().AllText(); got != "Pick date" {
		t.Fatalf("after Escape focus=%q, want %q", got, "Pick date")
	}
}

func TestNavigationMenuAndMenubarArrowNav(t *testing.T) {
	h := ui.Mount(NavigationMenu([]NavItem{
		{Label: "Home", OnSelect: func() {}},
		{Label: "Docs", Items: []MenuItem{{Label: "Guide", OnSelect: func() {}}}},
		{Label: "About", OnSelect: func() {}},
	}), 500, 200)
	defer h.Close()

	h.Tab()
	if got := h.Focused().AllText(); got != "Home" {
		t.Fatalf("initial nav focus=%q, want Home", got)
	}
	h.Arrow(ui.NavHorizontal, true)
	if got := h.Focused().AllText(); got != "Docs" {
		t.Fatalf("ArrowRight nav focus=%q, want Docs", got)
	}
	h.Arrow(ui.NavHorizontal, true)
	if got := h.Focused().AllText(); got != "About" {
		t.Fatalf("second ArrowRight nav focus=%q, want About", got)
	}
	h.Arrow(ui.NavHorizontal, false)
	if got := h.Focused().AllText(); got != "Docs" {
		t.Fatalf("ArrowLeft nav focus=%q, want Docs", got)
	}

	hm := ui.Mount(Menubar([]MenubarMenu{
		{Label: "File", Items: []MenuItem{{Label: "Open", OnSelect: func() {}}}},
		{Label: "Edit", Items: []MenuItem{{Label: "Copy", OnSelect: func() {}}}},
	}), 500, 200)
	defer hm.Close()

	hm.Tab()
	if got := hm.Focused().AllText(); got != "File" {
		t.Fatalf("initial menubar focus=%q, want File", got)
	}
	hm.Arrow(ui.NavHorizontal, true)
	if got := hm.Focused().AllText(); got != "Edit" {
		t.Fatalf("ArrowRight menubar focus=%q, want Edit", got)
	}
}

func TestSheetAndDrawerClampToViewport(t *testing.T) {
	hs := ui.Mount(Sheet(SheetProps{
		Open:  true,
		Width: 400,
	}, ui.Text("SheetBody")), 240, 200)
	defer hs.Close()
	hs.Step(250)
	sb := hs.Overlays()[0].ByText("SheetBody").Bounds()
	if sb.X < -0.5 {
		t.Fatalf("Sheet overflowed narrow viewport left edge: X=%v", sb.X)
	}

	hd := ui.Mount(Drawer(DrawerProps{
		Open:   true,
		Height: 400,
	}, ui.Text("DrawerBody")), 300, 180)
	defer hd.Close()
	hd.Step(250)
	db := hd.Overlays()[0].ByText("DrawerBody").Bounds()
	if db.Y < -0.5 {
		t.Fatalf("Drawer overflowed short viewport top edge: Y=%v", db.Y)
	}
}

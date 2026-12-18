package shadcn

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestComboboxFocusManagement(t *testing.T) {
	selected := ""
	h := ui.Mount(Combobox(ComboboxProps{
		Options: []ComboboxOption{
			{Value: "apple", Label: "Apple"},
			{Value: "banana", Label: "Banana"},
		},
		Placeholder: "Pick fruit",
		OnChange:    func(v string) { selected = v },
	}), 400, 300)
	defer h.Close()

	// Initial mount must not steal focus.
	if h.Focused().Exists() {
		t.Fatalf("Combobox stole focus on initial mount: %q", h.Focused().AllText())
	}

	// Opening automatically focuses the search input.
	trigger := h.Root().ByText("Pick fruit")
	tb := trigger.Bounds()
	h.MouseDown(tb.X+tb.W/2, tb.Y+tb.H/2)
	if len(h.Overlays()) != 1 {
		t.Fatalf("expected 1 overlay after open, got %d", len(h.Overlays()))
	}
	if h.Focused().Kind() != "input" {
		t.Fatalf("opening Combobox focused kind=%q text=%q, want input", h.Focused().Kind(), h.Focused().AllText())
	}

	// Escape closes and restores focus to trigger.
	h.Escape()
	if len(h.Overlays()) != 0 {
		t.Fatal("Escape did not close Combobox")
	}
	if got := h.Focused().AllText(); got != "Pick fruit" {
		t.Fatalf("after Escape focus=%q, want %q", got, "Pick fruit")
	}

	// Selecting an option closes and restores focus to trigger.
	h.MouseDown(tb.X+tb.W/2, tb.Y+tb.H/2)
	if !h.Overlays()[0].ByText("Banana").Click() || selected != "banana" {
		t.Fatalf("selecting Banana failed: selected=%q", selected)
	}
	if len(h.Overlays()) != 0 {
		t.Fatal("selecting option did not close Combobox")
	}
	if got := h.Focused().AllText(); got != "Pick fruit" {
		t.Fatalf("after selection focus=%q, want %q", got, "Pick fruit")
	}

	// Clicking outside closes and restores focus to trigger.
	h.MouseDown(tb.X+tb.W/2, tb.Y+tb.H/2)
	h.MouseDown(390, 290)
	if len(h.Overlays()) != 0 {
		t.Fatal("outside click did not close Combobox")
	}
	if got := h.Focused().AllText(); got != "Pick fruit" {
		t.Fatalf("after outside click focus=%q, want %q", got, "Pick fruit")
	}
}

func TestDataTableSortResetsPage(t *testing.T) {
	h := ui.Mount(DataTable(DataTableProps{
		Columns: []DataColumn{
			{Key: "name", Header: "Name", Sortable: true},
		},
		Rows: []map[string]string{
			{"name": "Charlie"},
			{"name": "Alpha"},
			{"name": "Bravo"},
		},
		PageSize: 2,
	}), 500, 400)
	defer h.Close()

	// Move to page 2 (only Bravo is visible).
	if !h.Root().ByText("下一页").Click() {
		t.Fatal("next page button not clickable")
	}
	if h.Root().ByText("Alpha").Exists() || !h.Root().ByText("Bravo").Exists() {
		t.Fatal("did not navigate to page 2")
	}

	// Sorting by Name resets back to page 1 (Alpha, Bravo visible; Charlie on page 2).
	if !h.Root().ByText("Name").Click() {
		t.Fatal("sortable header not clickable")
	}
	if !h.Root().ByText("Alpha").Exists() || h.Root().ByText("Charlie").Exists() {
		t.Fatalf("sort did not reset DataTable back to page 1: text=%q", h.Root().AllText())
	}
}

package shadcn

import (
	"testing"
	"time"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestCalendarSyncsMonthWhenValueChanges(t *testing.T) {
	h := ui.Mount(ui.Use(func(_ struct{}) *ui.Node {
		d, set := ui.UseState(time.Date(2026, time.May, 10, 0, 0, 0, 0, time.Local))
		return ui.Div(ui.Style(ui.Column),
			Calendar(CalendarProps{
				Value:    d,
				OnChange: set,
			}),
			ui.Button(ui.OnClick(func() {
				set(time.Date(2026, time.November, 3, 0, 0, 0, 0, time.Local))
			}), ui.Text("JumpNov")),
		)
	}, struct{}{}), 400, 480)
	defer h.Close()

	if !h.Root().ByText("2026 年 5 月").Exists() {
		t.Fatalf("expected initial month 2026 年 5 月, got: %q", h.Root().AllText())
	}

	// Manually browse to June without changing Value: stays on June.
	if !h.Root().ByText("›").Click() {
		t.Fatal("next month button not clickable")
	}
	if !h.Root().ByText("2026 年 6 月").Exists() {
		t.Fatalf("expected manual browse to 2026 年 6 月")
	}

	// External Value change jumps displayed month to November.
	if !h.Root().ByText("JumpNov").Click() {
		t.Fatal("JumpNov button not clickable")
	}
	if !h.Root().ByText("2026 年 11 月").Exists() {
		t.Fatalf("expected month synced to 2026 年 11 月 after external Value change, got: %q", h.Root().AllText())
	}
}

func TestAccordionClampsOpenIndexAndArrowNav(t *testing.T) {
	makeItems := func(names ...string) []AccordionItemData {
		out := make([]AccordionItemData, len(names))
		for i, n := range names {
			out[i] = AccordionItemData{
				Title:   n,
				Content: []*ui.Node{ui.Text("body-" + n)},
			}
		}
		return out
	}

	h := ui.Mount(ui.Use(func(_ struct{}) *ui.Node {
		items, set := ui.UseState(makeItems("First", "Second", "Third"))
		return ui.Div(ui.Style(ui.Column),
			Accordion(items),
			ui.Button(ui.OnClick(func() { set(makeItems("First")) }), ui.Text("Shrink")),
			ui.Button(ui.OnClick(func() { set(makeItems("First", "Second", "Third")) }), ui.Text("Grow")),
		)
	}, struct{}{}), 400, 480)
	defer h.Close()

	// Navigate headers via Tab + ArrowDown (roving vertical ArrowNav).
	h.Tab()
	if got := h.Focused().AllText(); got != "First" {
		t.Fatalf("initial Tab focus=%q, want %q", got, "First")
	}
	h.Arrow(ui.NavVertical, true)
	if got := h.Focused().AllText(); got != "Second" {
		t.Fatalf("ArrowDown focus=%q, want %q", got, "Second")
	}
	h.Arrow(ui.NavVertical, true)
	if got := h.Focused().AllText(); got != "Third" {
		t.Fatalf("second ArrowDown focus=%q, want %q", got, "Third")
	}

	collapsedGap := h.Root().ByText("Shrink").Bounds().Y - h.Root().ByText("Third").Bounds().Y

	// Open Third (index 2).
	h.Enter()
	h.Step(300)
	expandedGap := h.Root().ByText("Shrink").Bounds().Y - h.Root().ByText("Third").Bounds().Y
	if expandedGap <= collapsedGap+10 {
		t.Fatalf("expected Third expanded gap > %v, got %v", collapsedGap+10, expandedGap)
	}

	// Shrink items from 3 to 1; openIdx should clamp to 0.
	if !h.Root().ByText("Shrink").Click() {
		t.Fatal("Shrink button not clickable")
	}
	h.Step(300)

	// Grow back to 3; Third must not resurrect as open (index was clamped to 0).
	if !h.Root().ByText("Grow").Click() {
		t.Fatal("Grow button not clickable")
	}
	h.Step(300)
	afterGap := h.Root().ByText("Shrink").Bounds().Y - h.Root().ByText("Third").Bounds().Y
	if afterGap > collapsedGap+1 {
		t.Fatalf("expected Third collapsed after shrink+grow (gap ~%v), got %v", collapsedGap, afterGap)
	}
}

package shadcn

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestInputOTPDisabledAndOverlayBounds(t *testing.T) {
	called := false
	h := ui.Mount(ui.Div(ui.Style(ui.Column, ui.Width(500)),
		InputOTP(InputOTPProps{
			Length:   4,
			Value:    "12",
			Disabled: true,
			OnChange: func(string) { called = true },
		}),
	), 500, 120)
	defer h.Close()

	// Disabled InputOTP must not be focusable via Tab.
	h.Tab()
	if h.Focused().Exists() {
		t.Fatalf("disabled InputOTP unexpectedly accepted focus: kind=%q", h.Focused().Kind())
	}

	// Clicking outside the 4-slot box (4*40 + 3*6 = 178px wide) must not focus anything.
	h.MouseDown(400, 20)
	if h.Focused().Exists() {
		t.Fatalf("click outside InputOTP slots unexpectedly focused: kind=%q", h.Focused().Kind())
	}
	if called {
		t.Fatal("disabled InputOTP unexpectedly invoked OnChange")
	}

	// Enabled InputOTP: overlay aligns tightly to 4-slot width (178px) and accepts focus.
	h2 := ui.Mount(ui.Div(ui.Style(ui.Column, ui.Width(500)),
		InputOTP(InputOTPProps{
			Length: 4,
			Value:  "12",
		}),
	), 500, 120)
	defer h2.Close()

	// Click well outside the 178px slot row -> must not focus.
	h2.MouseDown(400, 20)
	if h2.Focused().Exists() {
		t.Fatalf("click outside enabled InputOTP slots focused input")
	}
	// Click inside the 178px slot row -> focuses input.
	h2.MouseDown(80, 20)
	if h2.Focused().Kind() != "input" {
		t.Fatalf("click inside enabled InputOTP slots focused kind=%q, want input", h2.Focused().Kind())
	}
}

package primitives

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestTabsRootUncontrolledSwitchesContent(t *testing.T) {
	tree := TabsRoot(TabsRootProps{DefaultValue: "account"},
		TabsList(TabsListProps{Style: []ui.StyleOpt{ui.Row}},
			TabsTrigger(TabsTriggerProps{
				Value: "account",
				Render: func(active, _, _ bool) *ui.Node {
					return ui.Text("Account")
				},
			}),
			TabsTrigger(TabsTriggerProps{
				Value: "password",
				Render: func(active, _, _ bool) *ui.Node {
					return ui.Text("Password")
				},
			}),
		),
		TabsContent("account", ui.Text("Account Panel")),
		TabsContent("password", ui.Text("Password Panel")),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if !h.Root().ByText("Account Panel").Exists() || h.Root().ByText("Password Panel").Exists() {
		t.Fatal("initial uncontrolled tab content mismatch")
	}
	if !h.Root().ByText("Password").Click() {
		t.Fatal("failed to click Password tab trigger")
	}
	if !h.Root().ByText("Password Panel").Exists() || h.Root().ByText("Account Panel").Exists() {
		t.Fatal("uncontrolled tab did not switch to Password panel")
	}
}

func TestDialogRootUncontrolledOpenAndClose(t *testing.T) {
	var events []bool
	tree := DialogRoot(DialogRootProps{OnOpenChange: func(v bool) { events = append(events, v) }},
		DialogTrigger(ui.Button(ui.Text("Open"))),
		DialogPortal(func(ctx DialogContextValue) *ui.Node {
			return ui.Div(
				ui.Style(ui.Column, ui.Gap(8)),
				ui.Text("Modal Body"),
				DialogClose(ui.Button(ui.Text("Close"))),
			)
		}),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if len(h.Overlays()) != 0 {
		t.Fatal("dialog should be closed initially")
	}
	if !h.Root().ByText("Open").Click() {
		t.Fatal("failed to click dialog trigger")
	}
	h.Step(250)
	if len(h.Overlays()) != 1 || !h.Overlays()[0].ByText("Modal Body").Exists() {
		t.Fatalf("dialog did not open, events=%v", events)
	}
	closeBtn := h.Overlays()[0].ByText("Close")
	if !closeBtn.Click() {
		t.Fatalf("failed to click dialog close, bounds=%+v", closeBtn.Bounds())
	}
	h.Step(250)
	if len(h.Overlays()) != 0 {
		t.Fatalf("dialog did not close after transition: events=%v overlays=%d closeBounds=%+v", events, len(h.Overlays()), closeBtn.Bounds())
	}
}

func TestAccordionRootMultipleMode(t *testing.T) {
	itemView := func(label, body string) *ui.Node {
		return ui.Use(func(_ struct{}) *ui.Node {
			it := UseAccordionItem()
			return ui.Div(ui.Style(ui.Column),
				ui.Div(ui.OnClick(it.Toggle), ui.Text(label)),
				ui.If(it.Open, ui.Text(body)),
			)
		}, struct{}{})
	}
	tree := AccordionRoot(AccordionRootProps{Mode: AccordionMultiple},
		AccordionItem("a", itemView("First", "Body A")),
		AccordionItem("b", itemView("Second", "Body B")),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if h.Root().ByText("Body A").Exists() || h.Root().ByText("Body B").Exists() {
		t.Fatal("multiple accordion should start collapsed")
	}
	h.Root().ByText("First").Click()
	h.Root().ByText("Second").Click()
	if !h.Root().ByText("Body A").Exists() || !h.Root().ByText("Body B").Exists() {
		t.Fatal("multiple accordion did not keep both items open")
	}
}

func TestToggleControlUncontrolledAndDisabled(t *testing.T) {
	changed := 0
	tree := ToggleControl(ToggleControlProps{
		DefaultChecked: false,
		Role:           ui.AccessibilitySwitch,
		OnChange:       func(bool) { changed++ },
		Render: func(checked, _, _ bool) *ui.Node {
			if checked {
				return ui.Text("ON")
			}
			return ui.Text("OFF")
		},
	})
	h := ui.MountDefault(tree)
	defer h.Close()

	if !h.Root().ByText("OFF").Exists() {
		t.Fatal("expected initial OFF state")
	}
	h.Root().Click()
	if !h.Root().ByText("ON").Exists() || changed != 1 {
		t.Fatalf("expected ON after click, changed=%d", changed)
	}
}

func TestPopoverRootUncontrolledOpenAndClose(t *testing.T) {
	tree := PopoverRoot(PopoverRootProps{},
		PopoverTrigger(ui.Button(ui.Text("Open Popover"))),
		PopoverPortal(func(ctx PopoverContextValue) *ui.Node {
			return ui.Div(
				ui.Style(ui.Column, ui.Gap(8)),
				ui.Text("Popover Body"),
				PopoverClose(ui.Button(ui.Text("Dismiss"))),
			)
		}),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if len(h.Overlays()) != 0 {
		t.Fatal("popover should be closed initially")
	}
	if !h.Root().ByText("Open Popover").Click() {
		t.Fatal("failed to click popover trigger")
	}
	if len(h.Overlays()) != 1 || !h.Overlays()[0].ByText("Popover Body").Exists() {
		t.Fatal("popover did not open")
	}
	if !h.Overlays()[0].ByText("Dismiss").Click() {
		t.Fatal("failed to click popover close")
	}
	if len(h.Overlays()) != 0 {
		t.Fatal("popover did not close")
	}
}

func TestSelectRootUncontrolledSelection(t *testing.T) {
	var picked string
	option := func(val, label string) *ui.Node {
		return ui.Use(func(_ struct{}) *ui.Node {
			ctx := UseSelect()
			return ui.Button(ui.OnClick(func() { ctx.Select(val, label) }), ui.Text(label))
		}, struct{}{}).Key(val)
	}

	tree := SelectRoot(SelectRootProps{OnValueChange: func(v string) { picked = v }},
		SelectTrigger(SelectTriggerProps{
			Render: func(ctx SelectContextValue, _, _ bool) *ui.Node {
				if ctx.Label == "" {
					return ui.Text("Choose")
				}
				return ui.Text(ctx.Label)
			},
		}),
		SelectPortal(func(ctx SelectContextValue) *ui.Node {
			return ui.Div(ui.Style(ui.Column), option("go", "Golang"), option("rs", "Rust"))
		}),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if !h.Root().ByText("Choose").Exists() || len(h.Overlays()) != 0 {
		t.Fatal("select should start closed with placeholder")
	}
	if !h.Root().ByText("Choose").Click() {
		t.Fatal("failed to open select")
	}
	if len(h.Overlays()) != 1 || !h.Overlays()[0].ByText("Golang").Click() {
		t.Fatal("failed to select Golang option")
	}
	if len(h.Overlays()) != 0 || picked != "go" || !h.Root().ByText("Golang").Exists() {
		t.Fatalf("select state mismatch: overlays=%d picked=%q", len(h.Overlays()), picked)
	}
}

func TestRadioGroupRootUncontrolledSelection(t *testing.T) {
	var picked string
	item := func(val, label string) *ui.Node {
		return RadioGroupItem(RadioGroupItemProps{
			Value: val,
			Render: func(selected, _, _ bool) *ui.Node {
				if selected {
					return ui.Text(label + "*")
				}
				return ui.Text(label)
			},
		})
	}
	tree := RadioGroupRoot(RadioGroupRootProps{
		DefaultValue:  "a",
		OnValueChange: func(v string) { picked = v },
	}, item("a", "Alpha"), item("b", "Beta"))
	h := ui.MountDefault(tree)
	defer h.Close()

	if !h.Root().ByText("Alpha*").Exists() || !h.Root().ByText("Beta").Exists() {
		t.Fatal("initial radio group state mismatch")
	}
	if !h.Root().ByText("Beta").Click() {
		t.Fatal("failed to click Beta radio item")
	}
	if picked != "b" || !h.Root().ByText("Beta*").Exists() || !h.Root().ByText("Alpha").Exists() {
		t.Fatalf("radio group did not switch selection: picked=%q", picked)
	}
}

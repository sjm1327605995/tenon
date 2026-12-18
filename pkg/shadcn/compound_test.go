package shadcn

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestCompoundTabsRootSwitchesPanels(t *testing.T) {
	tree := ui.ThemeProvider(ThemePreset("zinc", false),
		TabsRoot(TabsRootProps{DefaultValue: "account"},
			TabsList(
				TabsTrigger("account", ui.Text("Account")),
				TabsTrigger("password", ui.Text("Password")),
			),
			TabsContent("account", ui.Text("Account Settings")),
			TabsContent("password", ui.Text("Password Settings")),
		),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if !h.Root().ByText("Account Settings").Exists() || h.Root().ByText("Password Settings").Exists() {
		t.Fatal("initial compound TabsContent mismatch")
	}
	if !h.Root().ByText("Password").Click() {
		t.Fatal("failed to click compound TabsTrigger")
	}
	if !h.Root().ByText("Password Settings").Exists() || h.Root().ByText("Account Settings").Exists() {
		t.Fatal("compound TabsRoot did not switch panel")
	}
}

func TestCompoundDialogRootOpensAndCloses(t *testing.T) {
	tree := ui.ThemeProvider(ThemePreset("zinc", true),
		DialogRoot(DialogRootProps{},
			DialogTrigger(Button(ButtonProps{Variant: Outline}, ui.Text("Open"))),
			DialogContent(
				DialogHeader(DialogTitle("Edit profile"), DialogDescription("Update details.")),
				DialogFooter(DialogClose(Button(ButtonProps{}, ui.Text("Save")))),
			),
		),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if len(h.Overlays()) != 0 {
		t.Fatal("compound dialog should start closed")
	}
	if !h.Root().ByText("Open").Click() {
		t.Fatal("failed to click DialogTrigger")
	}
	if len(h.Overlays()) != 1 || !h.Overlays()[0].ByText("Edit profile").Exists() {
		t.Fatal("compound dialog did not open")
	}
	if !h.Overlays()[0].ByText("Save").Click() {
		t.Fatal("failed to click DialogClose")
	}
	h.Step(250)
	if len(h.Overlays()) != 0 {
		t.Fatal("compound dialog did not close")
	}
}

func TestThemePresetsDifferentiateDarkSurfaces(t *testing.T) {
	dark := ThemePreset("zinc", true)
	if dark.Card == dark.Background {
		t.Fatal("dark theme Card surface should be distinct from Background")
	}
	rose := ThemePreset("rose", false)
	if rose.Primary == ThemePreset("zinc", false).Primary {
		t.Fatal("rose preset should override Primary color")
	}
}

func TestCompoundAccordionRootTogglesItems(t *testing.T) {
	tree := ui.ThemeProvider(ThemePreset("zinc", false),
		AccordionRoot(AccordionRootProps{Collapsible: true, DefaultValue: "item-1"},
			AccordionItem("item-1",
				AccordionTrigger(ui.Text("Is it accessible?")),
				AccordionContent(ui.Text("Yes. WAI-ARIA compliant.")),
			),
			AccordionItem("item-2",
				AccordionTrigger(ui.Text("Is it styled?")),
				AccordionContent(ui.Text("Yes. Matches shadcn/ui.")),
			),
		),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if !h.Root().ByText("Yes. WAI-ARIA compliant.").Exists() || h.Root().ByText("Yes. Matches shadcn/ui.").Exists() {
		t.Fatal("initial compound Accordion state mismatch")
	}
	if !h.Root().ByText("Is it styled?").Click() {
		t.Fatal("failed to click second AccordionTrigger")
	}
	h.Step(250)
	if !h.Root().ByText("Yes. Matches shadcn/ui.").Exists() || h.Root().ByText("Yes. WAI-ARIA compliant.").Exists() {
		t.Fatal("compound Accordion did not switch active item")
	}
	if !h.Root().ByText("Is it styled?").Click() {
		t.Fatal("failed to collapse active AccordionTrigger")
	}
	h.Step(250)
	if h.Root().ByText("Yes. Matches shadcn/ui.").Exists() {
		t.Fatal("collapsible Accordion did not close active item")
	}
}

func TestCompoundPopoverRootOpensAndCloses(t *testing.T) {
	tree := ui.ThemeProvider(ThemePreset("zinc", true),
		PopoverRoot(PopoverRootProps{},
			PopoverTrigger(Button(ButtonProps{Variant: Outline}, ui.Text("Open Popover"))),
			PopoverContent(
				ui.Text("Dimensions"),
				PopoverClose(Button(ButtonProps{Size: SizeSm}, ui.Text("Done"))),
			),
		),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if len(h.Overlays()) != 0 {
		t.Fatal("compound popover should start closed")
	}
	if !h.Root().ByText("Open Popover").Click() {
		t.Fatal("failed to click PopoverTrigger")
	}
	if len(h.Overlays()) != 1 || !h.Overlays()[0].ByText("Dimensions").Exists() {
		t.Fatal("compound popover did not open")
	}
	if !h.Overlays()[0].ByText("Done").Click() {
		t.Fatal("failed to click PopoverClose")
	}
	if len(h.Overlays()) != 0 {
		t.Fatal("compound popover did not close")
	}
}

func TestCompoundSelectRootSelectsValue(t *testing.T) {
	var selected string
	tree := ui.ThemeProvider(ThemePreset("zinc", false),
		SelectRoot(SelectRootProps{OnValueChange: func(v string) { selected = v }},
			SelectTrigger(SelectValue("Select a fruit")),
			SelectContent(
				SelectItem("apple", "Apple"),
				SelectItem("banana", "Banana"),
			),
		),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if !h.Root().ByText("Select a fruit").Exists() || len(h.Overlays()) != 0 {
		t.Fatal("compound select should start closed with placeholder")
	}
	if !h.Root().ByText("Select a fruit").Click() {
		t.Fatal("failed to open compound SelectTrigger")
	}
	if len(h.Overlays()) != 1 || !h.Overlays()[0].ByText("Banana").Click() {
		t.Fatal("failed to click compound SelectItem")
	}
	if len(h.Overlays()) != 0 || selected != "banana" || !h.Root().ByText("Banana").Exists() {
		t.Fatalf("compound select state mismatch: overlays=%d selected=%q", len(h.Overlays()), selected)
	}
}

func TestCompoundSheetRootOpensAndCloses(t *testing.T) {
	tree := ui.ThemeProvider(ThemePreset("zinc", true),
		SheetRoot(SheetRootProps{Side: SheetRight},
			SheetTrigger(Button(ButtonProps{Variant: Outline}, ui.Text("Open Sheet"))),
			SheetContent(
				SheetHeader(SheetTitle("Edit profile"), SheetDescription("Sheet body.")),
				SheetFooter(SheetClose(Button(ButtonProps{}, ui.Text("Done")))),
			),
		),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if len(h.Overlays()) != 0 {
		t.Fatal("compound sheet should start closed")
	}
	if !h.Root().ByText("Open Sheet").Click() {
		t.Fatal("failed to click SheetTrigger")
	}
	h.Step(250)
	if len(h.Overlays()) != 1 || !h.Overlays()[0].ByText("Edit profile").Exists() {
		t.Fatal("compound sheet did not open")
	}
	if !h.Overlays()[0].ByText("Done").Click() {
		t.Fatal("failed to click SheetClose")
	}
	h.Step(260)
	if len(h.Overlays()) != 0 {
		t.Fatal("compound sheet did not close")
	}
}

func TestCompoundDrawerRootOpensAndCloses(t *testing.T) {
	tree := ui.ThemeProvider(ThemePreset("zinc", false),
		DrawerRoot(DrawerRootProps{Height: 280},
			DrawerTrigger(Button(ButtonProps{Variant: Outline}, ui.Text("Open Drawer"))),
			DrawerContent(
				DrawerHeader(DrawerTitle("Move Goal"), DrawerDescription("Set daily target.")),
				DrawerFooter(DrawerClose(Button(ButtonProps{}, ui.Text("Submit")))),
			),
		),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if len(h.Overlays()) != 0 {
		t.Fatal("compound drawer should start closed")
	}
	if !h.Root().ByText("Open Drawer").Click() {
		t.Fatal("failed to click DrawerTrigger")
	}
	h.Step(280)
	if len(h.Overlays()) != 1 || !h.Overlays()[0].ByText("Move Goal").Exists() {
		t.Fatal("compound drawer did not open")
	}
	if !h.Overlays()[0].ByText("Submit").Click() {
		t.Fatal("failed to click DrawerClose")
	}
	h.Step(280)
	if len(h.Overlays()) != 0 {
		t.Fatal("compound drawer did not close")
	}
}

func TestCompoundRadioGroupRootSelectsItem(t *testing.T) {
	var picked string
	tree := ui.ThemeProvider(ThemePreset("zinc", false),
		RadioGroupRoot(RadioGroupRootProps{
			DefaultValue:  "default",
			OnValueChange: func(v string) { picked = v },
		},
			RadioGroupItem("default", "Default"),
			RadioGroupItem("comfortable", "Comfortable"),
		),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if !h.Root().ByText("Comfortable").Click() {
		t.Fatal("failed to click RadioGroupItem")
	}
	if picked != "comfortable" {
		t.Fatalf("picked = %q, want comfortable", picked)
	}
}

func TestCompoundDropdownMenuRootSelectsAndCloses(t *testing.T) {
	var chosen string
	tree := ui.ThemeProvider(ThemePreset("zinc", false),
		DropdownMenuRoot(DropdownMenuRootProps{},
			DropdownMenuTrigger(Button(ButtonProps{Variant: Outline}, ui.Text("Open Menu"))),
			DropdownMenuContent(
				DropdownMenuLabel("My Account"),
				DropdownMenuSeparator(),
				DropdownMenuItem("Profile", func() { chosen = "profile" }),
				DropdownMenuItem("Billing", func() { chosen = "billing" }),
			),
		),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	if len(h.Overlays()) != 0 {
		t.Fatal("compound dropdown menu should start closed")
	}
	if !h.Root().ByText("Open Menu").Click() {
		t.Fatal("failed to click DropdownMenuTrigger")
	}
	if len(h.Overlays()) != 1 || !h.Overlays()[0].ByText("My Account").Exists() {
		t.Fatal("compound dropdown menu did not open")
	}
	if !h.Overlays()[0].ByText("Billing").Click() {
		t.Fatal("failed to click DropdownMenuItem")
	}
	if len(h.Overlays()) != 0 || chosen != "billing" {
		t.Fatalf("dropdown menu state mismatch: overlays=%d chosen=%q", len(h.Overlays()), chosen)
	}
}

func TestInputAndInputGroupFocusCallbacks(t *testing.T) {
	focusCount, blurCount := 0, 0
	tree := ui.ThemeProvider(ThemePreset("zinc", false),
		ui.Div(ui.Style(ui.Column, ui.Gap(12), ui.Padding(16)),
			Input(InputProps{
				Placeholder: "Email",
				OnFocus:     func() { focusCount++ },
				OnBlur:      func() { blurCount++ },
			}),
			InputGroup(InputGroupProps{
				Placeholder: "Search...",
			}),
		),
	)
	h := ui.MountDefault(tree)
	defer h.Close()

	email := h.Root().ByPlaceholder("Email").Bounds()
	h.MouseDown(email.X+email.W/2, email.Y+email.H/2)
	if focusCount != 1 || blurCount != 0 {
		t.Fatalf("after focus: focus=%d blur=%d", focusCount, blurCount)
	}

	search := h.Root().ByPlaceholder("Search...").Bounds()
	h.MouseDown(search.X+search.W/2, search.Y+search.H/2)
	if focusCount != 1 || blurCount != 1 {
		t.Fatalf("after moving to InputGroup: focus=%d blur=%d", focusCount, blurCount)
	}
}

func TestFormInputAndButtonShortcuts(t *testing.T) {
	var submitted string
	app := func(_ struct{}) *ui.Node {
		form := ui.UseForm(
			map[string]string{"username": ""},
			map[string]func(string) string{
				"username": func(v string) string {
					if len(v) < 3 {
						return "at least 3 chars"
					}
					return ""
				},
			},
		)
		return ui.ThemeProvider(ThemePreset("zinc", false),
			ui.Div(ui.Style(ui.Column, ui.Gap(10), ui.Padding(16)),
				FormInput(form, "username", "Username", "tenon"),
				ui.Div(ui.Style(ui.Row, ui.Gap(8)),
					OutlineButton("Reset", form.Reset),
					TextButton("Save", func() {
						form.Submit(func(v map[string]string) { submitted = v["username"] })
					}),
				),
			),
		)
	}
	h := ui.MountDefault(ui.Use(app, struct{}{}))
	defer h.Close()

	h.Root().ByText("Save").Click()
	if submitted != "" || !h.Root().ByText("at least 3 chars").Exists() {
		t.Fatalf("expected FormInput error on invalid submit, texts=%v", h.Root().Texts())
	}
	h.Root().ByPlaceholder("tenon").SetValue("alice")
	h.Root().ByText("Save").Click()
	if submitted != "alice" || h.Root().ByText("at least 3 chars").Exists() {
		t.Fatalf("expected valid FormInput submit: submitted=%q", submitted)
	}
	h.Root().ByText("Reset").Click()
	if h.Root().ByPlaceholder("tenon").Value() != "" {
		t.Fatal("OutlineButton Reset did not clear FormInput")
	}
}

func TestButtonPressAndDarkSwitchTrackColors(t *testing.T) {
	// Light theme Ghost and Outline buttons must stay light gray on press (not black-on-black).
	h := ui.Mount(ui.ThemeProvider(ThemePreset("zinc", false),
		ui.Div(ui.Style(ui.Column, ui.Gap(8), ui.Padding(16)),
			Button(ButtonProps{Variant: Ghost, OnClick: func() {}}, ui.Text("InputGroup")),
			Button(ButtonProps{Variant: Outline, OnClick: func() {}}, ui.Text("OutlineBtn")),
		),
	), 320, 160)
	defer h.Close()

	for _, label := range []string{"InputGroup", "OutlineBtn"} {
		btn := h.Root().ByText(label)
		b := btn.Bounds()
		btn.Press(true)
		found := false
		for _, op := range h.Paint() {
			if op.Kind == "rect" && op.Rect.X <= b.X && op.Rect.Y <= b.Y &&
				op.Rect.X+op.Rect.W >= b.X+b.W && op.Rect.Y+op.Rect.H >= b.Y+b.H &&
				op.Rect.W < 300 && op.Color.A == 255 {
				found = true
				if op.Color.R < 180 || op.Color.G < 180 || op.Color.B < 180 {
					t.Fatalf("%s pressed background too dark in light theme: %+v", label, op.Color)
				}
				break
			}
		}
		if !found {
			t.Fatalf("did not find painted background rect for pressed %s", label)
		}
		btn.Press(false)
	}

	// Dark theme unchecked Switch track must stay dark muted gray (not inverted bright white).
	hDark := ui.Mount(ui.ThemeProvider(ThemePreset("zinc", true),
		ui.Div(ui.Style(ui.Padding(16)), Switch(SwitchProps{Checked: false})),
	), 160, 80)
	defer hDark.Close()

	foundTrack := false
	for _, op := range hDark.Paint() {
		if op.Kind == "rect" && op.Rect.W == 32 && op.Rect.H == 18 {
			foundTrack = true
			if op.Color.R > 120 || op.Color.G > 120 || op.Color.B > 120 {
				t.Fatalf("dark mode unchecked Switch track too bright: %+v", op.Color)
			}
			break
		}
	}
	if !foundTrack {
		t.Fatal("did not find painted Switch track rect")
	}
}

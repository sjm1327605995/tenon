package main

import (
	"os"
	"strings"
	"time"

	"github.com/sjm1327605995/tenon/pkg/icons"
	"github.com/sjm1327605995/tenon/pkg/shadcn"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
	"github.com/sjm1327605995/tenon/yoga"
)

type docsApp struct {
	ui.Component
	page, selected     string
	query, copied      string
	dark               bool
	globalCommand      bool
	previewText        string
	previewOTP         string
	previewChecked     bool
	previewRadio       string
	previewSelect      string
	previewCombo       string
	previewTab         int
	previewPage        int
	previewToggle      bool
	previewDialog      bool
	previewAlertDialog bool
	previewCollapsible bool
	previewSheet       bool
	previewDrawer      bool
	previewCommand     bool
	previewDate        time.Time
	previewValue       float32
	playDirection      string
	playJustify        string
	playAlign          string
	playContent        string
	playSelf           string
	playBox            string
	playGap            float32
	playPadding        float32
	playWrap           bool
	playRTL            bool
	playReady          bool
}

func (a *docsApp) update(fn func()) { a.Context().Update(fn) }

func (a *docsApp) navigate(page string) {
	a.update(func() {
		a.page, a.query = page, ""
	})
}

func (a *docsApp) theme() ui.Theme {
	return shadcn.ThemePreset("zinc", a.dark)
}

func (a *docsApp) Render() ui.NodeSource {
	if a.page == "" {
		a.page = "home"
	}
	if a.selected == "" {
		a.selected = "Button"
	}
	if !a.playReady {
		a.resetPlayground()
	}
	ui.UseShortcut(true, ui.ModShortcut, ui.KeyK, func() {
		a.update(func() { a.globalCommand = !a.globalCommand })
	})
	theme := a.theme()
	content := ui.Div(ui.Style(ui.Grow(1), ui.MinHeight(0)),
		a.homePage(), a.componentsPage(), a.layoutPage(), a.iconsPage())
	content = ui.ErrorBoundary(func(err any, retry func()) *ui.Node {
		return ui.VStack(12,
			ui.Text("文档渲染错误："+ui.ErrText(err), ui.TextColor(theme.Destructive)),
			shadcn.Button(shadcn.ButtonProps{OnClick: retry}, ui.Text("重试")),
		).Style(ui.Padding(32))
	}, content)
	root := ui.Div(ui.Style(ui.Column, ui.Fill, ui.Bg(theme.Background), ui.TextColor(theme.Foreground)),
		a.header(theme),
		ui.Div(ui.Style(ui.Height(1), ui.WidthPct(100), ui.Bg(theme.Border))),
		ui.Div(ui.Style(ui.Grow(1), ui.MinHeight(0)), content),
	)
	return ui.ThemeProvider(theme, root, a.globalCommandPalette(), shadcn.Toaster())
}

func (a *docsApp) globalCommandPalette() *ui.Node {
	items := []shadcn.CommandItem{
		{Label: "首页 · Home", OnSelect: func() { a.navigate("home") }},
		{Label: "组件 · Components", OnSelect: func() { a.navigate("components") }},
		{Label: "布局 · Yoga CSS", OnSelect: func() { a.navigate("layout") }},
		{Label: "图标 · Icons", OnSelect: func() { a.navigate("icons") }},
		{Label: "切换明暗主题 · Toggle Theme", OnSelect: func() { a.update(func() { a.dark = !a.dark }) }},
	}
	for _, component := range docComponents {
		name := component.Name
		items = append(items, shadcn.CommandItem{
			Label: name,
			OnSelect: func() {
				a.update(func() {
					a.page = "components"
					a.selected = name
					a.query = ""
				})
			},
		})
	}
	return shadcn.Command(shadcn.CommandProps{
		Open:        a.globalCommand,
		Placeholder: "搜索组件或页面… (Ctrl+K)",
		OnClose:     func() { a.update(func() { a.globalCommand = false }) },
		Items:       items,
	})
}

func (a *docsApp) header(theme ui.Theme) *ui.Node {
	viewport := ui.Viewport()
	nav := func(page, label string) *ui.Node {
		style := []ui.StyleOpt{ui.TextColor(theme.MutedForeground)}
		if a.page == page {
			style = []ui.StyleOpt{ui.TextColor(theme.Primary), ui.Bg(theme.Accent)}
		}
		return shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Ghost, OnClick: func() { a.navigate(page) }},
			ui.Text(label, ui.Styles(style...)))
	}
	return ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(18), ui.WidthPct(100), ui.Height(64), ui.PaddingXY(28, 0), ui.Bg(theme.Background)),
		shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Ghost, OnClick: func() { a.navigate("home") }}, ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(10)),
			ui.Div(ui.Style(ui.Width(32), ui.Height(32), ui.Radius(9), ui.Bg(theme.Primary), ui.ItemsCenter, ui.JustifyCenter), ui.Text("T", ui.Bold, ui.TextColor(theme.PrimaryForeground))),
			ui.Text("tenon", ui.FontSize(22), ui.Bold))),
		nav("components", "组件"), nav("layout", "Yoga CSS"), nav("icons", "图标"),
		ui.Div(ui.Style(ui.Grow(1))),
		ui.If(viewport.W >= 720, shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, Size: shadcn.SizeSm, OnClick: func() {
			a.update(func() { a.globalCommand = true })
		}}, ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(8)),
			ui.Text("快速搜索…", ui.FontSize(13), ui.TextColor(theme.MutedForeground)),
			shadcn.Kbd("⌘K"),
		))),
		shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, OnClick: func() { a.update(func() { a.dark = !a.dark }) }}, ui.Text("明暗主题")),
		ui.If(viewport.W >= 600, shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Ghost, OnClick: func() {
			ui.SetClipboardText("https://github.com/sjm1327605995/tenon")
			shadcn.Toast("GitHub 链接已复制", "在浏览器中打开仓库")
		}}, ui.Text("GitHub ↗"))),
	)
}

func docScroll(children ...*ui.Node) *ui.Node {
	kids := append([]*ui.Node{ui.Style(ui.Fill, ui.ItemsCenter)}, children...)
	return ui.ScrollView(kids...)
}

func docColumn(children ...*ui.Node) *ui.Node {
	kids := append([]*ui.Node{ui.Style(ui.WidthPct(100), ui.MaxWidth(1100), ui.Padding(32))}, children...)
	return ui.VStack(24, kids...)
}

func docCode(code string) *ui.Node {
	return ui.Div(ui.Style(ui.WidthPct(100), ui.Shrink(1), ui.MinWidth(0), ui.Padding(22), ui.Radius(14), ui.Bg(ui.Hex("#17181d")), ui.TextColor(ui.Hex("#e7e8ed"))),
		ui.Text(code, ui.FontSize(13)))
}

func docCopyButton(code string) *ui.Node {
	return shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, Size: shadcn.SizeSm, OnClick: func() {
		ui.SetClipboardText(code)
		shadcn.Toast("已复制", "代码已写入剪贴板")
	}}, ui.Text("复制"))
}

func docSectionTitle(kicker, title, description string) *ui.Node {
	return ui.Use(docSectionTitleC, [3]string{kicker, title, description})
}

func docSectionTitleC(p [3]string) *ui.Node {
	th := ui.UseTheme()
	return ui.VStack(8,
		ui.Text(p[0], ui.FontSize(11), ui.Bold, ui.TextColor(th.MutedForeground)),
		ui.Text(p[1], ui.FontSize(32), ui.Bold, ui.TextColor(th.Foreground)),
		ui.Text(p[2], ui.FontSize(15), ui.TextColor(th.MutedForeground)),
	)
}

func (a *docsApp) componentByName(name string) docComponent {
	for _, component := range docComponents {
		if component.Name == name {
			return component
		}
	}
	return docComponents[0]
}

func filteredComponents(query string) []docComponent {
	query = strings.ToLower(strings.TrimSpace(query))
	result := make([]docComponent, 0, len(docComponents))
	for _, component := range docComponents {
		if strings.Contains(strings.ToLower(component.Name+" "+component.Description+" "+component.Category), query) {
			result = append(result, component)
		}
	}
	return result
}

var documentationIconNames = icons.Names()

func filteredIcons(query string) []string {
	query = strings.ToLower(strings.TrimSpace(query))
	result := make([]string, 0, 96)
	for _, name := range documentationIconNames {
		if strings.Contains(name, query) {
			result = append(result, name)
			if len(result) == 96 {
				break
			}
		}
	}
	return result
}

func (a *docsApp) preview(component string) *ui.Node {
	if a.previewRadio == "" {
		a.previewRadio = "Default"
	}
	if a.previewPage <= 0 {
		a.previewPage = 1
	}
	switch component {
	case "Button":
		return ui.Div(ui.Style(ui.Row, ui.Wrap, ui.ItemsCenter, ui.Gap(10)),
			shadcn.Button(shadcn.ButtonProps{OnClick: func() { shadcn.Toast("Button", "Primary clicked") }}, ui.Text("Primary")),
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Secondary}, ui.Text("Secondary")),
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline}, ui.Text("Outline")),
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Ghost}, ui.Text("Ghost")),
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Destructive}, ui.Text("Destructive")),
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Link}, ui.Text("Link")),
		)
	case "ButtonGroup":
		return shadcn.ButtonGroup([]shadcn.ButtonGroupItem{
			{Label: "Left", Active: a.previewTab == 0, OnClick: func() { a.update(func() { a.previewTab = 0 }) }},
			{Label: "Center", Active: a.previewTab == 1, OnClick: func() { a.update(func() { a.previewTab = 1 }) }},
			{Label: "Right", Active: a.previewTab == 2, OnClick: func() { a.update(func() { a.previewTab = 2 }) }},
		})
	case "Badge":
		return ui.Div(ui.Style(ui.Row, ui.Wrap, ui.ItemsCenter, ui.Gap(8)),
			shadcn.Badge(shadcn.BadgeProps{}, ui.Text("Default")),
			shadcn.Badge(shadcn.BadgeProps{Variant: shadcn.BadgeSecondary}, ui.Text("Secondary")),
			shadcn.Badge(shadcn.BadgeProps{Variant: shadcn.BadgeOutline}, ui.Text("Outline")),
			shadcn.Badge(shadcn.BadgeProps{Variant: shadcn.BadgeDestructive}, ui.Text("Destructive")),
		)
	case "Card":
		return shadcn.Card(
			shadcn.CardHeader(shadcn.CardTitle("Create project"), shadcn.CardDescription("Deploy your new project in one-click.")),
			shadcn.CardContent(shadcn.Input(shadcn.InputProps{Value: a.previewText, Placeholder: "Name of your project", OnChange: func(v string) { a.update(func() { a.previewText = v }) }})),
			shadcn.CardFooter(
				shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline}, ui.Text("Cancel")),
				shadcn.Button(shadcn.ButtonProps{}, ui.Text("Deploy")),
			),
		).Style(ui.Width(360))
	case "Input":
		return shadcn.Input(shadcn.InputProps{Value: a.previewText, Placeholder: "Email", OnChange: func(value string) { a.update(func() { a.previewText = value }) }}).Style(ui.Width(280))
	case "Textarea":
		return shadcn.Textarea(shadcn.TextareaProps{Value: a.previewText, Placeholder: "Type your message here.", Rows: 3, OnChange: func(value string) { a.update(func() { a.previewText = value }) }})
	case "InputGroup":
		return shadcn.InputGroup(shadcn.InputGroupProps{
			Leading: ui.Icon(ui.IconSearch, 16), Trailing: shadcn.Kbd("⌘K"),
			Placeholder: "Search…", Value: a.previewText,
			OnChange: func(value string) { a.update(func() { a.previewText = value }) },
		})
	case "InputOTP":
		return shadcn.InputOTP(shadcn.InputOTPProps{Length: 6, Value: a.previewOTP, OnChange: func(value string) { a.update(func() { a.previewOTP = value }) }})
	case "Label":
		return shadcn.Label("Accept terms and conditions")
	case "Field":
		return shadcn.Field(shadcn.FieldProps{Label: "Username", Description: "This is your public display name."},
			shadcn.Input(shadcn.InputProps{Value: a.previewText, Placeholder: "shadcn", OnChange: func(value string) { a.update(func() { a.previewText = value }) }}),
		).Style(ui.Width(300))
	case "Form":
		return shadcn.Form(shadcn.FormProps{
			SubmitLabel: "Submit",
			Fields: []shadcn.FormField{
				{
					Name: "username", Label: "Username", Description: "This is your public display name.",
					Validate: func(v string) string {
						if len(strings.TrimSpace(v)) < 2 {
							return "Username must be at least 2 characters."
						}
						return ""
					},
					Control: func(v string, set func(string)) *ui.Node {
						return shadcn.Input(shadcn.InputProps{Value: v, Placeholder: "shadcn", OnChange: set})
					},
				},
			},
			OnSubmit: func(vals map[string]string) { shadcn.Toast("Form submitted", vals["username"]) },
		}).Style(ui.Width(320))
	case "Checkbox":
		return ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(8)),
			shadcn.Checkbox(shadcn.CheckboxProps{Checked: a.previewChecked, OnChange: func(v bool) { a.update(func() { a.previewChecked = v }) }}),
			shadcn.Label("Accept terms and conditions"),
		)
	case "Switch":
		return ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(8)),
			shadcn.Switch(shadcn.SwitchProps{Checked: a.previewChecked, OnChange: func(v bool) { a.update(func() { a.previewChecked = v }) }}),
			shadcn.Label("Airplane Mode"),
		)
	case "RadioGroup":
		return shadcn.RadioGroup(shadcn.RadioGroupProps{Value: a.previewRadio, Options: []string{"Default", "Comfortable", "Compact"}, OnChange: func(v string) { a.update(func() { a.previewRadio = v }) }})
	case "Toggle":
		return shadcn.Toggle(shadcn.ToggleProps{Pressed: a.previewToggle, OnChange: func(v bool) { a.update(func() { a.previewToggle = v }) }}, ui.Text("Bold"))
	case "ToggleGroup":
		return shadcn.ToggleGroup(shadcn.ToggleGroupProps{Value: a.previewRadio, Options: []string{"Default", "Comfortable", "Compact"}, OnChange: func(v string) { a.update(func() { a.previewRadio = v }) }})
	case "Slider":
		return shadcn.Slider(shadcn.SliderProps{Min: 0, Max: 100, Value: a.previewValue, OnChange: func(value float32) { a.update(func() { a.previewValue = value }) }})
	case "Progress":
		return shadcn.Progress(0.65)
	case "Spinner":
		return shadcn.Spinner(shadcn.SpinnerProps{Size: 28})
	case "Skeleton":
		return ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(12)),
			shadcn.Skeleton(44, 44).Style(ui.Radius(9999)),
			ui.VStack(8, shadcn.Skeleton(220, 14), shadcn.Skeleton(160, 14)),
		)
	case "Avatar":
		return ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(10)), shadcn.Avatar("CN", 40), shadcn.Avatar("TN", 32))
	case "Separator":
		return ui.VStack(8, ui.Text("Tenon Primitives", ui.Medium), shadcn.Separator(shadcn.SeparatorProps{}), ui.Text("An open-source UI component library.")).Style(ui.Width(280))
	case "Alert":
		return ui.VStack(10,
			shadcn.Alert(shadcn.AlertProps{}, shadcn.AlertTitle("Heads up!"), shadcn.AlertDescription("You can add components to your app using Tenon.")),
			shadcn.Alert(shadcn.AlertProps{Variant: shadcn.AlertDestructive}, shadcn.AlertTitle("Error"), shadcn.AlertDescription("Your session has expired. Please log in again.")),
		).Style(ui.Width(420))
	case "Tabs":
		return shadcn.TabsRoot(shadcn.TabsRootProps{DefaultValue: "account"},
			shadcn.TabsList(
				shadcn.TabsTrigger("account", ui.Text("Account")),
				shadcn.TabsTrigger("password", ui.Text("Password")),
			),
			shadcn.TabsContent("account", shadcn.Card(shadcn.CardHeader(shadcn.CardTitle("Account"), shadcn.CardDescription("Make changes to your account here.")))),
			shadcn.TabsContent("password", shadcn.Card(shadcn.CardHeader(shadcn.CardTitle("Password"), shadcn.CardDescription("Change your password here.")))),
		).Style(ui.Width(360))
	case "Select":
		return shadcn.Select(shadcn.SelectProps{
			Value: a.previewSelect, Placeholder: "Select a fruit",
			Options:  []string{"Apple", "Banana", "Blueberry", "Grapes", "Pineapple"},
			OnChange: func(v string) { a.update(func() { a.previewSelect = v }) },
		})
	case "Combobox":
		return shadcn.Combobox(shadcn.ComboboxProps{
			Value: a.previewCombo, Placeholder: "Select framework…",
			Options: []shadcn.ComboboxOption{
				{Value: "tenon", Label: "Tenon"}, {Value: "gio", Label: "Gio"}, {Value: "yoga", Label: "Yoga"},
			},
			OnChange: func(v string) { a.update(func() { a.previewCombo = v }) },
		})
	case "Dialog":
		return shadcn.DialogRoot(shadcn.DialogRootProps{},
			shadcn.DialogTrigger(shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline}, ui.Text("Open Dialog"))),
			shadcn.DialogContent(
				shadcn.DialogHeader(shadcn.DialogTitle("Edit profile"), shadcn.DialogDescription("Make changes to your profile here. Click save when you're done.")),
				shadcn.Input(shadcn.InputProps{Value: a.previewText, Placeholder: "Pedro Duarte", OnChange: func(v string) { a.update(func() { a.previewText = v }) }}),
				shadcn.DialogFooter(
					shadcn.DialogClose(shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline}, ui.Text("Cancel"))),
					shadcn.DialogClose(shadcn.Button(shadcn.ButtonProps{}, ui.Text("Save changes"))),
				),
			),
		)
	case "AlertDialog":
		return ui.Fragment(
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, OnClick: func() { a.update(func() { a.previewAlertDialog = true }) }}, ui.Text("Show Alert Dialog")),
			shadcn.AlertDialog(shadcn.AlertDialogProps{
				Open:        a.previewAlertDialog,
				Title:       "Are you absolutely sure?",
				Description: "This action cannot be undone. This will permanently delete your account.",
				CancelLabel: "Cancel",
				ActionLabel: "Continue",
				Destructive: true,
				OnCancel:    func() { a.update(func() { a.previewAlertDialog = false }) },
				OnAction: func() {
					a.update(func() { a.previewAlertDialog = false })
					shadcn.Toast("Confirmed", "Action executed")
				},
			}),
		)
	case "Sheet":
		return ui.Fragment(
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, OnClick: func() { a.update(func() { a.previewSheet = true }) }}, ui.Text("Open Sheet")),
			shadcn.Sheet(shadcn.SheetProps{Open: a.previewSheet, OnClose: func() { a.update(func() { a.previewSheet = false }) }},
				shadcn.SheetHeader(shadcn.SheetTitle("Edit profile"), shadcn.SheetDescription("Make changes to your profile here.")),
				shadcn.SheetFooter(shadcn.Button(shadcn.ButtonProps{OnClick: func() { a.update(func() { a.previewSheet = false }) }}, ui.Text("Save changes"))),
			),
		)
	case "Drawer":
		return ui.Fragment(
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, OnClick: func() { a.update(func() { a.previewDrawer = true }) }}, ui.Text("Open Drawer")),
			shadcn.Drawer(shadcn.DrawerProps{Open: a.previewDrawer, OnClose: func() { a.update(func() { a.previewDrawer = false }) }},
				shadcn.DialogTitle("Move Goal"),
				shadcn.DialogDescription("Set your daily activity goal."),
				shadcn.Button(shadcn.ButtonProps{OnClick: func() { a.update(func() { a.previewDrawer = false }) }}, ui.Text("Submit")),
			),
		)
	case "Command":
		return ui.Fragment(
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, OnClick: func() { a.update(func() { a.previewCommand = true }) }}, ui.Text("Open Command (⌘K)")),
			shadcn.Command(shadcn.CommandProps{Open: a.previewCommand, OnClose: func() { a.update(func() { a.previewCommand = false }) }, Items: []shadcn.CommandItem{
				{Label: "Calendar", OnSelect: func() { shadcn.Toast("Command", "Calendar") }},
				{Label: "Search Emoji", OnSelect: func() { shadcn.Toast("Command", "Search Emoji") }},
				{Label: "Settings", OnSelect: func() { shadcn.Toast("Command", "Settings") }},
			}}),
		)
	case "Popover":
		return shadcn.Popover(
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline}, ui.Text("Open popover")),
			ui.Text("Dimensions", ui.Medium),
			ui.Text("Set the dimensions for the layer.", ui.FontSize(13), ui.TextColor(a.theme().MutedForeground)),
		)
	case "Tooltip":
		return shadcn.Tooltip("Add to library", shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline}, ui.Text("Hover")))
	case "HoverCard":
		return shadcn.HoverCard(shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Link}, ui.Text("@tenon")), ui.Text("Tenon UI", ui.Semibold), ui.Text("React-style Go GUI toolkit.", ui.FontSize(13)))
	case "DropdownMenu":
		return shadcn.DropdownMenu(shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline}, ui.Text("Open Menu")), []shadcn.MenuItem{
			{Label: "Profile", OnSelect: func() { shadcn.Toast("Menu", "Profile") }},
			{Label: "Billing", OnSelect: func() { shadcn.Toast("Menu", "Billing") }},
			{Label: "Settings", OnSelect: func() { shadcn.Toast("Menu", "Settings") }},
		})
	case "ContextMenu":
		return shadcn.ContextMenu(
			ui.Div(
				ui.Style(ui.Width(300), ui.Height(110), ui.ItemsCenter, ui.JustifyCenter,
					ui.Border(1, a.theme().Border), ui.Radius(a.theme().Radius), ui.Bg(a.theme().Muted)),
				ui.Text("Right click here", ui.FontSize(14), ui.TextColor(a.theme().MutedForeground)),
			),
			[]shadcn.MenuItem{
				{Label: "Back", OnSelect: func() { shadcn.Toast("ContextMenu", "Back") }},
				{Label: "Reload", OnSelect: func() { shadcn.Toast("ContextMenu", "Reload") }},
				{Label: "Inspect", OnSelect: func() { shadcn.Toast("ContextMenu", "Inspect") }},
			},
		)
	case "Collapsible":
		return shadcn.Collapsible(
			a.previewCollapsible,
			func() { a.update(func() { a.previewCollapsible = !a.previewCollapsible }) },
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline}, ui.Text("Toggle details")),
			ui.Div(ui.Style(ui.PaddingXY(12, 8), ui.Border(1, a.theme().Border), ui.Radius(a.theme().Radius-2)), ui.Text("@tenon/primitives", ui.FontSize(13))),
			ui.Div(ui.Style(ui.PaddingXY(12, 8), ui.Border(1, a.theme().Border), ui.Radius(a.theme().Radius-2)), ui.Text("@tenon/shadcn", ui.FontSize(13))),
		).Style(ui.Width(300))
	case "NavigationMenu":
		return shadcn.NavigationMenu([]shadcn.NavItem{
			{Label: "Getting started", Items: []shadcn.MenuItem{
				{Label: "Introduction", OnSelect: func() { shadcn.Toast("Navigation", "Introduction") }},
				{Label: "Installation", OnSelect: func() { shadcn.Toast("Navigation", "Installation") }},
			}},
			{Label: "Components", OnSelect: func() { shadcn.Toast("Navigation", "Components") }},
			{Label: "Docs", OnSelect: func() { shadcn.Toast("Navigation", "Docs") }},
		})
	case "Menubar":
		return shadcn.Menubar([]shadcn.MenubarMenu{
			{Label: "File", Items: []shadcn.MenuItem{
				{Label: "New Tab", OnSelect: func() { shadcn.Toast("File", "New Tab") }},
				{Label: "New Window", OnSelect: func() { shadcn.Toast("File", "New Window") }},
			}},
			{Label: "Edit", Items: []shadcn.MenuItem{
				{Label: "Undo", OnSelect: func() { shadcn.Toast("Edit", "Undo") }},
				{Label: "Redo", OnSelect: func() { shadcn.Toast("Edit", "Redo") }},
			}},
			{Label: "View", Items: []shadcn.MenuItem{
				{Label: "Reload", OnSelect: func() { shadcn.Toast("View", "Reload") }},
			}},
		})
	case "Toast":
		return ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(10)),
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, OnClick: func() {
				shadcn.Toast("Event has been created", "Sunday, December 03 at 9:00 AM")
			}}, ui.Text("Show Toast")),
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Destructive, OnClick: func() {
				shadcn.ToastError("Uh oh! Something went wrong.", "There was a problem with your request.")
			}}, ui.Text("Show Error")),
		)
	case "AspectRatio":
		return shadcn.AspectRatio(280, 16.0/9.0,
			ui.Div(ui.Style(ui.Fill, ui.ItemsCenter, ui.JustifyCenter, ui.Bg(a.theme().Muted), ui.Radius(a.theme().Radius), ui.Border(1, a.theme().Border)),
				ui.Text("16 : 9", ui.FontSize(16), ui.Semibold, ui.TextColor(a.theme().MutedForeground))),
		)
	case "ScrollArea":
		tags := make([]*ui.Node, 0, 12)
		for _, tag := range []string{"v1.2.0-beta.50", "v1.2.0-beta.49", "v1.2.0-beta.48", "v1.2.0-beta.47", "v1.2.0-beta.46", "v1.2.0-beta.45", "v1.2.0-beta.44"} {
			tags = append(tags, ui.Text(tag, ui.FontSize(13)), shadcn.Separator(shadcn.SeparatorProps{}))
		}
		return ui.Div(ui.Style(ui.Width(240), ui.Padding(12), ui.Border(1, a.theme().Border), ui.Radius(a.theme().Radius)),
			shadcn.ScrollArea(130, ui.VStack(8, tags...)),
		)
	case "Resizable":
		return shadcn.Resizable(shadcn.ResizableProps{
			Width: 420, Height: 120,
			Left:  ui.Div(ui.Style(ui.Fill, ui.ItemsCenter, ui.JustifyCenter), ui.Text("One", ui.Medium)),
			Right: ui.Div(ui.Style(ui.Fill, ui.ItemsCenter, ui.JustifyCenter), ui.Text("Two", ui.Medium)),
		})
	case "Sidebar":
		return ui.Div(ui.Style(ui.Width(260), ui.Height(210), ui.Border(1, a.theme().Border), ui.Radius(a.theme().Radius), ui.Clip),
			shadcn.Sidebar(shadcn.SidebarProps{
				Header: ui.Text("Tenon", ui.FontSize(15), ui.Semibold),
				Groups: []shadcn.SidebarGroup{
					{Label: "Application", Items: []shadcn.SidebarItem{
						{Label: "Home", Icon: icons.Icon("house", 16), Active: true},
						{Label: "Inbox", Icon: icons.Icon("inbox", 16)},
						{Label: "Settings", Icon: icons.Icon("settings", 16)},
					}},
				},
			}),
		)
	case "Item":
		return shadcn.Item(shadcn.ItemProps{
			Media:       shadcn.Avatar("CN", 36),
			Title:       "Profile",
			Description: "Manage your public account details.",
			Trailing:    shadcn.Badge(shadcn.BadgeProps{Variant: shadcn.BadgeOutline}, ui.Text("Active")),
			OnClick:     func() { shadcn.Toast("Item", "Profile clicked") },
		}).Style(ui.Width(360))
	case "Typography":
		return ui.VStack(8,
			shadcn.H3("The Joke Tax"),
			shadcn.P("Once upon a time, in a far-off land, there was a very lazy king."),
			shadcn.InlineCode("go get github.com/sjm1327605995/tenon"),
			shadcn.Blockquote("\"After all,\" he said, \"everyone enjoys a good joke.\""),
		).Style(ui.Width(420))
	case "Carousel":
		slide := func(n string) *ui.Node {
			return ui.Div(ui.Style(ui.Width(260), ui.Height(110), ui.ItemsCenter, ui.JustifyCenter, ui.Bg(a.theme().Muted), ui.Radius(a.theme().Radius)),
				ui.Text("Slide "+n, ui.FontSize(22), ui.Semibold))
		}
		return shadcn.Carousel(shadcn.CarouselProps{
			Width: 280, Height: 120,
			Slides: []*ui.Node{slide("1"), slide("2"), slide("3")},
		})
	case "Accordion":
		return shadcn.Accordion([]shadcn.AccordionItemData{
			{Title: "Is it accessible?", Content: []*ui.Node{ui.Text("Yes. It adheres to the WAI-ARIA design pattern.")}},
			{Title: "Is it styled?", Content: []*ui.Node{ui.Text("Yes. It comes with default styles matching shadcn/ui.")}},
		}).Style(ui.Width(420))
	case "Table":
		return shadcn.Table(
			shadcn.TableRow(shadcn.TableHead("Invoice"), shadcn.TableHead("Status"), shadcn.TableHead("Amount")),
			shadcn.TableRow(shadcn.TableCell(ui.Text("INV001")), shadcn.TableCell(ui.Text("Paid")), shadcn.TableCell(ui.Text("$250.00"))),
			shadcn.TableRow(shadcn.TableCell(ui.Text("INV002")), shadcn.TableCell(ui.Text("Pending")), shadcn.TableCell(ui.Text("$150.00"))),
		).Style(ui.Width(440))
	case "DataTable":
		return shadcn.DataTable(shadcn.DataTableProps{
			Search: true, PageSize: 3,
			Columns: []shadcn.DataColumn{{Key: "name", Header: "Name", Sortable: true}, {Key: "status", Header: "Status", Sortable: true}},
			Rows:    []map[string]string{{"name": "INV001", "status": "Paid"}, {"name": "INV002", "status": "Pending"}, {"name": "INV003", "status": "Unpaid"}},
		}).Style(ui.Width(440))
	case "Calendar":
		return shadcn.Calendar(shadcn.CalendarProps{Value: a.previewDate, OnChange: func(t time.Time) { a.update(func() { a.previewDate = t }) }})
	case "DatePicker":
		return shadcn.DatePicker(shadcn.DatePickerProps{Value: a.previewDate, Placeholder: "Pick a date", OnChange: func(t time.Time) { a.update(func() { a.previewDate = t }) }})
	case "Breadcrumb":
		return shadcn.Breadcrumb([]string{"Home", "Components", "Breadcrumb"}, func(i int) { shadcn.Toast("Breadcrumb", "Clicked level") })
	case "Pagination":
		return shadcn.Pagination(shadcn.PaginationProps{Page: a.previewPage, Total: 4, OnChange: func(p int) { a.update(func() { a.previewPage = p }) }})
	case "Kbd":
		return shadcn.KbdGroup("Ctrl", "K")
	case "Empty":
		return shadcn.Empty(shadcn.EmptyProps{Icon: ui.Icon(ui.IconSearch, 24), Title: "No results found", Description: "Try adjusting your search or filter."})
	case "BarChart":
		return shadcn.BarChart(shadcn.BarChartProps{Data: []float32{2, 5, 3, 8}, Labels: []string{"A", "B", "C", "D"}, Width: 360, Height: 160})
	case "LineChart":
		return shadcn.LineChart(shadcn.LineChartProps{Data: []float32{2, 5, 3, 8}, Width: 360, Height: 160, Area: true})
	case "PieChart":
		return shadcn.PieChart(shadcn.PieChartProps{Size: 160, Slices: []shadcn.PieSlice{{Value: 5, Color: ui.Hex("#18181b")}, {Value: 3, Color: ui.Hex("#71717a")}, {Value: 2, Color: ui.Hex("#d4d4d8")}}})
	default:
		return ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(14)),
			icons.Icon("component", 28, ui.TextColor(a.theme().Primary)),
			ui.Text(component+" 使用同一组件生命周期", ui.FontSize(14)),
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, OnClick: func() {
				ui.SetClipboardText("go run ./example/catalog")
				shadcn.Toast("命令已复制", "运行完整交互目录")
			}}, ui.Text("复制 catalog 命令")))
	}
}

func (a *docsApp) resetPlayground() {
	a.playDirection, a.playJustify = "row", "flex-start"
	a.playAlign, a.playContent, a.playSelf = "stretch", "flex-start", "auto"
	a.playBox = "border-box"
	a.playGap, a.playPadding = 12, 24
	a.playWrap, a.playRTL = false, false
	a.playReady = true
}

func (a *docsApp) playgroundStyle() []ui.StyleOpt {
	opts := []ui.StyleOpt{ui.WidthPct(100), ui.MaxWidth(560), ui.Shrink(1), ui.MinHeight(280), ui.Padding(a.playPadding), ui.Gap(a.playGap), ui.Bg(a.theme().Muted), ui.Radius(12), ui.Clip}
	switch a.playDirection {
	case "column":
		opts = append(opts, ui.Column, ui.Height(560))
	case "row-reverse":
		opts = append(opts, ui.RowReverse)
	case "column-reverse":
		opts = append(opts, ui.ColumnReverse, ui.Height(560))
	default:
		opts = append(opts, ui.Row)
	}
	switch a.playJustify {
	case "center":
		opts = append(opts, ui.JustifyCenter)
	case "flex-end":
		opts = append(opts, ui.JustifyEnd)
	case "space-between":
		opts = append(opts, ui.JustifyBetween)
	case "space-around":
		opts = append(opts, ui.JustifyAround)
	case "space-evenly":
		opts = append(opts, ui.JustifyEvenly)
	}
	if a.playWrap {
		opts = append(opts, ui.Wrap)
	}
	align := map[string]yoga.Align{
		"stretch": yoga.AlignStretch, "flex-start": yoga.AlignFlexStart, "center": yoga.AlignCenter,
		"flex-end": yoga.AlignFlexEnd, "baseline": yoga.AlignBaseline,
	}
	if value, ok := align[a.playAlign]; ok {
		opts = append(opts, ui.AlignItems(value))
	}
	if value, ok := align[a.playContent]; ok {
		opts = append(opts, ui.AlignContent(value))
	} else if a.playContent == "space-between" {
		opts = append(opts, ui.AlignContent(yoga.AlignSpaceBetween))
	} else if a.playContent == "space-around" {
		opts = append(opts, ui.AlignContent(yoga.AlignSpaceAround))
	} else if a.playContent == "space-evenly" {
		opts = append(opts, ui.AlignContent(yoga.AlignSpaceEvenly))
	}
	if a.playRTL {
		opts = append(opts, ui.Direction(yoga.DirectionRTL))
	} else {
		opts = append(opts, ui.Direction(yoga.DirectionLTR))
	}
	if a.playBox == "content-box" {
		opts = append(opts, ui.BoxSizing(yoga.BoxSizingContentBox))
	} else {
		opts = append(opts, ui.BoxSizing(yoga.BoxSizingBorderBox))
	}
	return opts
}

func newDocsAppFromEnv() *docsApp {
	darkEnv := strings.TrimSpace(strings.ToLower(os.Getenv("TENON_DOCS_DARK")))
	return &docsApp{
		dark:     darkEnv == "1" || darkEnv == "true",
		page:     strings.TrimSpace(os.Getenv("TENON_DOCS_PAGE")),
		selected: strings.TrimSpace(os.Getenv("TENON_DOCS_COMPONENT")),
	}
}

func main() {
	ui.WindowTitle("Tenon — Documentation")
	ui.WindowSize(1280, 900)
	ui.WindowMinSize(1000, 700)
	ui.Run(ui.Render(newDocsAppFromEnv()))
}

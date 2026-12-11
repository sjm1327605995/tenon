package main

import (
	"fmt"
	"time"

	"github.com/sjm1327605995/tenon/pkg/icons"
	"github.com/sjm1327605995/tenon/pkg/shadcn"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
	"github.com/sjm1327605995/tenon/pkg/value"
)

func catalogSection(name string, node *ui.Node) *ui.Node {
	return shadcn.Card(
		shadcn.CardHeader(shadcn.CardTitle(name)),
		shadcn.CardContent(node),
	)
}

func catalogInline(children ...*ui.Node) *ui.Node {
	return ui.Div(append([]*ui.Node{ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(8))}, children...)...)
}

type catalogApp struct {
	ui.Component
	text, message value.Bind[string]
	otp           value.Bind[string]
	status        value.Bind[string]
	checked       bool
	switched      bool
	radio         string
	slider        float32
	activeTab     int
	pressed       bool
	toggleGroup   string
	page          int
	date          time.Time
	collapsible   bool
	dialog        bool
	alertDialog   bool
	drawer        bool
	sheet         bool
	command       bool
	selectValue   string
	comboboxValue string
}

func (a *catalogApp) Render() ui.NodeSource {
	if a.status == nil {
		a.text, a.message = value.New(""), value.New("")
		a.otp = value.New("")
		a.status = value.New("Ready")
		a.radio, a.toggleGroup, a.page = "A", "A", 1
	}
	sections := []*ui.Node{
		ui.VStack(6,
			ui.Text("Component catalog", ui.FontSize(28), ui.Bold),
			ui.Text("Themeable controls with keyboard, pointer and reactive state.").FontSize(14).TextColor(ui.Hex("#64748b")),
		),
		catalogSection("Interaction status", ui.Text(a.status)),
		catalogSection("Button", catalogInline(shadcn.Button(shadcn.ButtonProps{OnClick: func() { a.status.Set("Button clicked") }}, ui.Text("Continue")))),
		catalogSection("Badge", catalogInline(shadcn.Badge(shadcn.BadgeProps{}, ui.Text("New")))),
		catalogSection("Card", shadcn.Card(shadcn.CardContent(ui.Text("Content")))),
		catalogSection("Input", shadcn.Input(shadcn.InputProps{Placeholder: "Email", Bind: a.text})),
		catalogSection("Textarea", shadcn.Textarea(shadcn.TextareaProps{Placeholder: "Message", Rows: 3, Bind: a.message})),
		catalogSection("Label", shadcn.Label("Label")),
		catalogSection("Checkbox", shadcn.Checkbox(shadcn.CheckboxProps{Checked: a.checked, OnChange: func(v bool) {
			a.Context().Update(func() { a.checked = v })
			a.status.Set("Checkbox changed")
		}})),
		catalogSection("Switch", shadcn.Switch(shadcn.SwitchProps{Checked: a.switched, OnChange: func(v bool) {
			a.Context().Update(func() { a.switched = v })
			a.status.Set("Switch changed")
		}})),
		catalogSection("RadioGroup", shadcn.RadioGroup(shadcn.RadioGroupProps{Value: a.radio, Options: []string{"A", "B"}, OnChange: func(v string) {
			a.Context().Update(func() { a.radio = v })
			a.status.Set("Radio selection: " + v)
		}})),
		catalogSection("Slider", shadcn.Slider(shadcn.SliderProps{Value: a.slider, Min: 0, Max: 10, OnChange: func(v float32) {
			a.Context().Update(func() { a.slider = v })
			a.status.Set("Slider changed")
		}})),
		catalogSection("Progress", shadcn.Progress(0.6)),
		catalogSection("Separator", shadcn.Separator(shadcn.SeparatorProps{})),
		catalogSection("Skeleton", shadcn.Skeleton(240, 18)),
		catalogSection("Avatar", catalogInline(shadcn.Avatar("TN", 44))),
		catalogSection("Alert", shadcn.Alert(shadcn.AlertProps{}, shadcn.AlertTitle("Ready"), shadcn.AlertDescription("Component rendered"))),
		catalogSection("Tabs", shadcn.Tabs(shadcn.TabsProps{Tabs: []string{"A", "B"}, Active: a.activeTab, OnChange: func(v int) {
			a.Context().Update(func() { a.activeTab = v })
			a.status.Set("Tab changed")
		}})),
		catalogSection("Toggle", catalogInline(shadcn.Toggle(shadcn.ToggleProps{Pressed: a.pressed, OnChange: func(v bool) {
			a.Context().Update(func() { a.pressed = v })
			a.status.Set("Toggle changed")
		}}, ui.Text("Bold")))),
		catalogSection("Dialog", ui.VStack(8,
			shadcn.Button(shadcn.ButtonProps{OnClick: func() {
				a.Context().Update(func() { a.dialog = true })
			}}, ui.Text("Open dialog")),
			shadcn.Dialog(shadcn.DialogProps{Open: a.dialog, OnClose: func() {
				a.Context().Update(func() { a.dialog = false })
			}}, shadcn.DialogTitle("Dialog"), ui.Text("Dialog content")),
		)),
		catalogSection("Popover", catalogInline(shadcn.Popover(ui.Text("Open popover"), ui.Text("Popover content")))),
		catalogSection("Tooltip", catalogInline(shadcn.Tooltip("Helpful hint", ui.Text("Hover for tooltip")))),
		catalogSection("DropdownMenu", catalogInline(shadcn.DropdownMenu(ui.Text("Open menu"), []shadcn.MenuItem{{Label: "Item", OnSelect: func() { a.status.Set("Dropdown item selected") }}}))),
		catalogSection("Select", shadcn.Select(shadcn.SelectProps{Options: []string{"A", "B"}, Value: a.selectValue, Placeholder: "Select", OnChange: func(v string) {
			a.Context().Update(func() { a.selectValue = v })
			a.status.Set("Selected: " + v)
		}})),
		catalogSection("Combobox", shadcn.Combobox(shadcn.ComboboxProps{Options: []shadcn.ComboboxOption{{Value: "a", Label: "Apple"}}, Value: a.comboboxValue, Placeholder: "Search", OnChange: func(v string) {
			a.Context().Update(func() { a.comboboxValue = v })
			a.status.Set("Combobox selection: " + v)
		}})),
		catalogSection("Table", shadcn.Table(shadcn.TableRow(shadcn.TableHead("Name"), shadcn.TableHead("Value")), shadcn.TableRow(shadcn.TableCell(ui.Text("A")), shadcn.TableCell(ui.Text("1"))))),
		catalogSection("Accordion", shadcn.Accordion([]shadcn.AccordionItemData{{Title: "Section", Content: []*ui.Node{ui.Text("Content")}}})),
		catalogSection("Toaster", shadcn.Toaster()),
		catalogSection("Sheet", ui.VStack(8,
			shadcn.Button(shadcn.ButtonProps{OnClick: func() {
				a.Context().Update(func() { a.sheet = true })
			}}, ui.Text("Open sheet")),
			shadcn.Sheet(shadcn.SheetProps{Open: a.sheet, OnClose: func() {
				a.Context().Update(func() { a.sheet = false })
			}}, shadcn.SheetTitle("Sheet"), ui.Text("Sheet content")),
		)),
		catalogSection("Command", ui.VStack(8,
			shadcn.Button(shadcn.ButtonProps{OnClick: func() {
				a.Context().Update(func() { a.command = true })
			}}, ui.Text("Open command")),
			shadcn.Command(shadcn.CommandProps{Open: a.command, OnClose: func() {
				a.Context().Update(func() { a.command = false })
			}, Items: []shadcn.CommandItem{{Label: "Run command", OnSelect: func() { a.status.Set("Command executed") }}}}),
		)),
		catalogSection("Calendar", shadcn.Calendar(shadcn.CalendarProps{Value: a.date, OnChange: func(v time.Time) {
			a.Context().Update(func() { a.date = v })
			a.status.Set("Calendar selection: " + v.Format("2006-01-02"))
		}})),
		catalogSection("NavigationMenu", shadcn.NavigationMenu([]shadcn.NavItem{{Label: "Home", OnSelect: func() { a.status.Set("Navigation: Home") }}})),
		catalogSection("Menubar", shadcn.Menubar([]shadcn.MenubarMenu{{Label: "File", Items: []shadcn.MenuItem{{Label: "New", OnSelect: func() { a.status.Set("Menu: New") }}}}})),
		catalogSection("Breadcrumb", shadcn.Breadcrumb(
			[]string{"Home", "Components"},
			func(index int) { a.status.Set(fmt.Sprintf("Breadcrumb: %d", index)) },
		)),
		catalogSection("Pagination", shadcn.Pagination(shadcn.PaginationProps{Page: a.page, Total: 3, OnChange: func(v int) {
			a.Context().Update(func() { a.page = v })
			a.status.Set("Page changed")
		}})),
		catalogSection("DatePicker", shadcn.DatePicker(shadcn.DatePickerProps{Value: a.date, Placeholder: "Pick a date", OnChange: func(v time.Time) {
			a.Context().Update(func() { a.date = v })
			a.status.Set("Date selected: " + v.Format("2006-01-02"))
		}})),
		catalogSection("Collapsible", shadcn.Collapsible(a.collapsible, func() {
			a.Context().Update(func() { a.collapsible = !a.collapsible })
		}, ui.Text("Toggle"), ui.Text("Content"))),
		catalogSection("ToggleGroup", shadcn.ToggleGroup(shadcn.ToggleGroupProps{Value: a.toggleGroup, Options: []string{"A", "B"}, OnChange: func(v string) {
			a.Context().Update(func() { a.toggleGroup = v })
			a.status.Set("Toggle group: " + v)
		}})),
		catalogSection("AspectRatio", shadcn.AspectRatio(160, 1.5, ui.Text("16:9 content"))),
		catalogSection("ScrollArea", shadcn.ScrollArea(100, ui.Text("Scrollable content"))),
		catalogSection("HoverCard", shadcn.HoverCard(ui.Text("Hover card"), ui.Text("Details"))),
		catalogSection("Carousel", shadcn.Carousel(shadcn.CarouselProps{Slides: []*ui.Node{ui.Text("First"), ui.Text("Second")}, Width: 200, Height: 100})),
		catalogSection("Resizable", shadcn.Resizable(shadcn.ResizableProps{Width: 300, Height: 100, Left: ui.Text("Left"), Right: ui.Text("Right")})),
		catalogSection("BarChart", shadcn.BarChart(shadcn.BarChartProps{Data: []float32{1, 2, 3}, Labels: []string{"A", "B", "C"}, Width: 240, Height: 120})),
		catalogSection("LineChart", shadcn.LineChart(shadcn.LineChartProps{Data: []float32{2, 5, 3, 8, 6}, Width: 320, Height: 140, Area: true})),
		catalogSection("PieChart", shadcn.PieChart(shadcn.PieChartProps{Size: 160, Slices: []shadcn.PieSlice{
			{Value: 5, Color: ui.Hex("#6366f1"), Label: "Go"},
			{Value: 3, Color: ui.Hex("#14b8a6"), Label: "UI"},
			{Value: 2, Color: ui.Hex("#f59e0b"), Label: "3D"},
		}})),
		catalogSection("DataTable", shadcn.DataTable(shadcn.DataTableProps{
			Columns: []shadcn.DataColumn{{Key: "name", Header: "Name", Sortable: true}, {Key: "kind", Header: "Kind", Sortable: true}},
			Rows:    []map[string]string{{"name": "Button", "kind": "Form"}, {"name": "Dialog", "kind": "Overlay"}}, Search: true, PageSize: 5,
		})),
		catalogSection("ButtonGroup", shadcn.ButtonGroup([]shadcn.ButtonGroupItem{{Label: "Day", Active: true}, {Label: "Week"}, {Label: "Month"}})),
		catalogSection("InputGroup", shadcn.InputGroup(shadcn.InputGroupProps{Leading: icons.Icon("search", 16), Trailing: shadcn.Kbd("Ctrl+K"), Placeholder: "Search components"})),
		catalogSection("InputOTP", shadcn.InputOTP(shadcn.InputOTPProps{Length: 6, Value: a.otp.Get(), OnChange: a.otp.Set})),
		catalogSection("Field", shadcn.Field(shadcn.FieldProps{Label: "Display name", Description: "Shown on your public profile."}, shadcn.Input(shadcn.InputProps{Bind: a.text}))),
		catalogSection("Form", shadcn.Form(shadcn.FormProps{Fields: []shadcn.FormField{{
			Name: "email", Label: "Email", Description: "Required before submitting.",
			Validate: func(value string) string {
				if value == "" {
					return "Email is required"
				}
				return ""
			},
			Control: func(value string, onChange func(string)) *ui.Node {
				return shadcn.Input(shadcn.InputProps{Value: value, OnChange: onChange, Placeholder: "you@example.com"})
			},
		}}, OnSubmit: func(values map[string]string) { a.status.Set("Form submitted: " + values["email"]) }})),
		catalogSection("Item", shadcn.Item(shadcn.ItemProps{Media: icons.Icon("settings", 20), Title: "Appearance", Description: "Customize the interface theme", Trailing: icons.Icon("chevron-right", 16), OnClick: func() { a.status.Set("Item selected") }})),
		catalogSection("Empty", shadcn.Empty(shadcn.EmptyProps{Icon: icons.Icon("inbox", 28), Title: "No messages", Description: "New messages will appear here."})),
		catalogSection("Typography", ui.VStack(8, shadcn.H3("Typography"), shadcn.Lead("Composable text styles for application pages."), shadcn.P("Body text with readable sizing and color."), shadcn.Blockquote("Design tokens keep every component consistent."), shadcn.InlineCode("ui.Text(\"Tenon\")"))),
		catalogSection("Kbd", catalogInline(shadcn.KbdGroup("Ctrl", "K"), shadcn.Kbd("Esc"))),
		catalogSection("Sidebar", ui.Div(ui.Style(ui.Height(220), ui.Clip), shadcn.Sidebar(shadcn.SidebarProps{
			Width: 240, Header: ui.Text("Tenon", ui.Semibold), Groups: []shadcn.SidebarGroup{{Label: "Library", Items: []shadcn.SidebarItem{
				{Label: "Components", Icon: icons.Icon("layout-grid", 16), Active: true},
				{Label: "Icons", Icon: icons.Icon("shapes", 16)},
			}}}, Footer: ui.Text("v0.1"),
		}))),
		catalogSection("Spinner", catalogInline(shadcn.Spinner(shadcn.SpinnerProps{Size: 24}), ui.Text("Loading components…"))),
		catalogSection("AlertDialog", ui.VStack(8,
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Destructive, OnClick: func() { a.Context().Update(func() { a.alertDialog = true }) }}, ui.Text("Delete project")),
			shadcn.AlertDialog(shadcn.AlertDialogProps{Open: a.alertDialog, Title: "Delete project?", Description: "This action requires confirmation.", Destructive: true,
				OnCancel: func() { a.Context().Update(func() { a.alertDialog = false }) },
				OnAction: func() { a.Context().Update(func() { a.alertDialog = false }); a.status.Set("Delete confirmed") }}),
		)),
		catalogSection("Drawer", ui.VStack(8,
			shadcn.Button(shadcn.ButtonProps{OnClick: func() { a.Context().Update(func() { a.drawer = true }) }}, ui.Text("Open drawer")),
			shadcn.Drawer(shadcn.DrawerProps{Open: a.drawer, OnClose: func() { a.Context().Update(func() { a.drawer = false }) }}, shadcn.SheetTitle("Drawer"), ui.Text("Bottom drawer content")),
		)),
		catalogSection("Lucide icons", catalogInline(
			icons.Icon("house", 24), icons.Icon("heart", 24), icons.Icon("rocket", 24),
			icons.Icon("palette", 24), icons.Icon("box", 24), icons.Icon("sparkles", 24),
			ui.Text(fmt.Sprintf("%d icons", icons.Count())),
		)),
	}
	return ui.ScrollView(ui.Style(ui.Fill, ui.ItemsCenter), ui.VStack(16, sections...).Width(760).Padding(24))
}

func main() {
	ui.WindowTitle("Tenon — component catalog")
	ui.WindowSize(1000, 800)
	ui.Run(ui.Render(&catalogApp{}))
}

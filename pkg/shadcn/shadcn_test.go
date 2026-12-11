package shadcn

import (
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func componentFixtures() map[string]*ui.Node {
	nodes := map[string]*ui.Node{
		"Button":       Button(ButtonProps{Variant: Outline, OnClick: func() {}}, ui.Text("x")),
		"Badge":        Badge(BadgeProps{Variant: BadgeDestructive}, ui.Text("x")),
		"Card":         Card(CardHeader(CardTitle("t")), CardContent(CardDescription("d"))),
		"Input":        Input(InputProps{Placeholder: "p"}),
		"Label":        Label("l"),
		"Checkbox":     Checkbox(CheckboxProps{Checked: true}),
		"Switch":       Switch(SwitchProps{Checked: true}),
		"RadioGroup":   RadioGroup(RadioGroupProps{Value: "A", Options: []string{"A", "B"}}),
		"Slider":       Slider(SliderProps{Value: 5, Min: 0, Max: 10}),
		"Progress":     Progress(0.5),
		"Separator":    Separator(SeparatorProps{}),
		"Skeleton":     Skeleton(100, 16),
		"Avatar":       Avatar("AB", 40),
		"Alert":        Alert(AlertProps{Variant: AlertDestructive}, AlertTitle("t"), AlertDescription("d")),
		"Tabs":         Tabs(TabsProps{Tabs: []string{"a", "b"}, Active: 0}),
		"Toggle":       Toggle(ToggleProps{Pressed: true}, ui.Text("B")),
		"Dialog":       Dialog(DialogProps{Open: true}, DialogTitle("t")),
		"Textarea":     Textarea(TextareaProps{Placeholder: "p"}),
		"Popover":      Popover(ui.Text("open"), ui.Text("content")),
		"Tooltip":      Tooltip("hi", ui.Text("hover")),
		"DropdownMenu": DropdownMenu(ui.Text("menu"), []MenuItem{{Label: "A", OnSelect: func() {}}}),
		"Select":       Select(SelectProps{Options: []string{"A", "B"}, Placeholder: "pick"}),
		"Table":        Table(TableRow(TableHead("a"), TableHead("b")), TableRow(TableCell(ui.Text("1")), TableCell(ui.Text("2")))),
		"Accordion":    Accordion([]AccordionItemData{{Title: "t", Content: []*ui.Node{ui.Text("c")}}}),
		"Toaster":      Toaster(),
		"Sheet":        Sheet(SheetProps{Open: true}, ui.Text("x")),
		"Command":      Command(CommandProps{Open: true, Items: []CommandItem{{Label: "a"}}}),
		"Calendar":     Calendar(CalendarProps{}),
		"NavMenu":      NavigationMenu([]NavItem{{Label: "a", Items: []MenuItem{{Label: "b"}}}}),
		"Breadcrumb":   Breadcrumb([]string{"a", "b"}, func(int) {}),
		"Pagination":   Pagination(PaginationProps{Page: 1, Total: 3}),
		"AspectRatio":  AspectRatio(160, 1.5, ui.Text("x")),
		"ScrollArea":   ScrollArea(120, ui.Text("x")),
		"Collapsible":  Collapsible(true, func() {}, ui.Text("t"), ui.Text("c")),
		"ToggleGroup":  ToggleGroup(ToggleGroupProps{Value: "a", Options: []string{"a", "b"}}),
		"HoverCard":    HoverCard(ui.Text("t"), ui.Text("c")),
		"Carousel":     Carousel(CarouselProps{Slides: []*ui.Node{ui.Text("1"), ui.Text("2")}, Width: 200, Height: 100}),
		"Resizable":    Resizable(ResizableProps{Width: 300, Height: 100, Left: ui.Text("L"), Right: ui.Text("R")}),
		"BarChart":     BarChart(BarChartProps{Data: []float32{1, 2, 3}, Labels: []string{"a", "b", "c"}, Width: 200, Height: 120}),
		"Combobox":     Combobox(ComboboxProps{Options: []ComboboxOption{{Value: "a", Label: "Apple"}}}),
		"DatePicker":   DatePicker(DatePickerProps{}),
		"Menubar":      Menubar([]MenubarMenu{{Label: "File", Items: []MenuItem{{Label: "New"}}}}),
		"ContextMenu":  ContextMenu(ui.Text("trigger"), []MenuItem{{Label: "A"}}),
		"AlertDialog":  AlertDialog(AlertDialogProps{Open: true, Title: "Confirm"}),
		"Drawer":       Drawer(DrawerProps{Open: true}, ui.Text("content")),
		"ButtonGroup":  ButtonGroup([]ButtonGroupItem{{Label: "A", Active: true}, {Label: "B"}}),
		"InputGroup":   InputGroup(InputGroupProps{Leading: ui.Icon(ui.IconSearch, 16), Trailing: Kbd("Ctrl+K")}),
		"InputOTP":     InputOTP(InputOTPProps{Length: 4, Value: "12"}),
		"Field":        Field(FieldProps{Label: "Name", Description: "Public name"}, Input(InputProps{})),
		"Form": Form(FormProps{Fields: []FormField{{Name: "name", Label: "Name", Control: func(value string, onChange func(string)) *ui.Node {
			return Input(InputProps{Value: value, OnChange: onChange})
		}}}}),
		"Item":       Item(ItemProps{Title: "Item", Description: "Description", Media: Avatar("I", 32)}),
		"Empty":      Empty(EmptyProps{Icon: ui.Icon(ui.IconSearch, 24), Title: "Empty"}),
		"Kbd":        KbdGroup("Ctrl", "K"),
		"Typography": ui.VStack(4, H1("Title"), P("Paragraph"), InlineCode("code"), Blockquote("Quote")),
		"Sidebar":    Sidebar(SidebarProps{Header: ui.Text("Tenon"), Groups: []SidebarGroup{{Label: "Main", Items: []SidebarItem{{Label: "Home", Active: true}}}}}),
		"Spinner":    Spinner(SpinnerProps{Size: 20}),
		"LineChart":  LineChart(LineChartProps{Data: []float32{1, 3, 2}, Area: true}),
		"PieChart":   PieChart(PieChartProps{Slices: []PieSlice{{Value: 2, Color: ui.Blue}, {Value: 1, Color: ui.Green}}}),
		"DataTable":  DataTable(DataTableProps{Columns: []DataColumn{{Key: "name", Header: "Name", Sortable: true}}, Rows: []map[string]string{{"name": "Tenon"}}, Search: true, PageSize: 10}),
	}
	return nodes
}

func TestConstruct(t *testing.T) {
	for name, n := range componentFixtures() {
		if n == nil {
			t.Fatalf("%s returned nil", name)
		}
	}
}

func TestAllComponentsMountAndClose(t *testing.T) {
	for name, node := range componentFixtures() {
		t.Run(name, func(t *testing.T) {
			h := ui.MountDefault(node)
			if name != "Toaster" && !h.Root().Exists() {
				t.Fatalf("%s did not produce a mounted render tree", name)
			}
			h.Close()
		})
	}
}

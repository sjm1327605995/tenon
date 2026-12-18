window.TENON_COMPONENTS = (() => {
  const items = [];
  const add = (category, name, description, code) => items.push({category, name, description, code});
  add("Form", "Button", "六种变体、四种尺寸，支持悬停、按压、禁用和键盘激活。", `shadcn.Button(shadcn.ButtonProps{
    Variant: shadcn.Default,
    Size: shadcn.SizeDefault,
    OnClick: func() { fmt.Println("clicked") },
}, ui.Text("Continue"))`);
  add("Form", "ButtonGroup", "相连的分段按钮组，适用于周期和视图切换。", `shadcn.ButtonGroup([]shadcn.ButtonGroupItem{
    {Label: "Day", Active: true},
    {Label: "Week"}, {Label: "Month"},
})`);
  add("Form", "Input", "受控单行输入，支持占位、IME、选区、剪贴板与禁用。", `shadcn.Input(shadcn.InputProps{
    Value: email,
    Placeholder: "you@example.com",
    OnChange: setEmail,
})`);
  add("Form", "Textarea", "自动折行的受控多行输入，支持行数配置。", `shadcn.Textarea(shadcn.TextareaProps{
    Value: bio, OnChange: setBio,
    Placeholder: "About you", Rows: 4,
})`);
  add("Form", "InputGroup", "带前后图标、文本或快捷键的输入组合。", `shadcn.InputGroup(shadcn.InputGroupProps{
    Leading: icons.Icon("search", 16),
    Trailing: shadcn.Kbd("Ctrl+K"),
    Placeholder: "Search…",
})`);
  add("Form", "InputOTP", "分段数字验证码输入，自动限制长度与字符，支持禁用。", `shadcn.InputOTP(shadcn.InputOTPProps{
    Length: 6, Value: code, OnChange: setCode,
})`);
  add("Form", "Label", "表单标签，支持静态字符串和响应式文本。", `shadcn.Label("Email")`);
  add("Form", "Field", "组合标签、控件、辅助说明和校验错误。", `shadcn.Field(shadcn.FieldProps{
    Label: "Display name",
    Description: "Shown on your public profile.",
}, shadcn.Input(shadcn.InputProps{Bind: name}))`);
  add("Form", "Form", "声明字段与校验规则，统一收集提交值。", `shadcn.Form(shadcn.FormProps{
    Fields: []shadcn.FormField{{
        Name: "email", Label: "Email",
        Validate: validateEmail,
        Control: func(v string, set func(string)) *ui.Node {
            return shadcn.Input(shadcn.InputProps{Value: v, OnChange: set})
        },
    }},
    OnSubmit: func(values map[string]string) { save(values) },
})`);
  add("Form", "Checkbox", "受控复选框，包含选择语义和禁用行为。", `shadcn.Checkbox(shadcn.CheckboxProps{
    Checked: accepted, OnChange: setAccepted,
})`);
  add("Form", "Switch", "受控开关，立即反馈选中状态。", `shadcn.Switch(shadcn.SwitchProps{
    Checked: enabled, OnChange: setEnabled,
})`);
  add("Form", "RadioGroup", "基于字符串选项的受控单选组。", `shadcn.RadioGroup(shadcn.RadioGroupProps{
    Options: []string{"Light", "Dark"},
    Value: mode, OnChange: setMode,
})`);
  add("Form", "Slider", "支持拖动、轨道点击、方向键和可选步长。", `shadcn.Slider(shadcn.SliderProps{
    Min: 0, Max: 100, Value: volume, OnChange: setVolume,
})`);
  add("Form", "Select", "受控下拉选择，长列表滚动并自动保持在视口内。", `shadcn.Select(shadcn.SelectProps{
    Options: []string{"Go", "Rust", "TypeScript"},
    Value: language, OnChange: setLanguage,
})`);
  add("Form", "Combobox", "可搜索选项与受控选择的组合。", `shadcn.Combobox(shadcn.ComboboxProps{
    Options: options, Value: selected,
    Placeholder: "Search…", OnChange: setSelected,
})`);
  add("Form", "Toggle", "带选中状态的按压切换按钮。", `shadcn.Toggle(shadcn.ToggleProps{
    Pressed: bold, OnChange: setBold,
}, icons.Icon("bold", 16))`);
  add("Form", "ToggleGroup", "单选分段切换组，带选择语义。", `shadcn.ToggleGroup(shadcn.ToggleGroupProps{
    Options: []string{"Left", "Center", "Right"},
    Value: align, OnChange: setAlign,
})`);
  add("Form", "Calendar", "月份切换与日期选择网格。", `shadcn.Calendar(shadcn.CalendarProps{
    Value: date, OnChange: setDate,
})`);
  add("Form", "DatePicker", "输入触发器与日历浮层组合。", `shadcn.DatePicker(shadcn.DatePickerProps{
    Value: date, Placeholder: "Pick a date", OnChange: setDate,
})`);
  add("Layout", "Card", "Header、Title、Description、Content 和 Footer 的组合容器。", `shadcn.Card(
    shadcn.CardHeader(shadcn.CardTitle("Profile")),
    shadcn.CardContent(ui.Text("Content")),
    shadcn.CardFooter(shadcn.TextButton("Save", save)),
)`);
  add("Layout", "AspectRatio", "保持固定宽高比的内容容器。", `shadcn.AspectRatio(640, 16.0/9.0, content)`);
  add("Layout", "ScrollArea", "固定高度滚动区域，复用键盘可见性与滚轮行为。", `shadcn.ScrollArea(320, ui.VStack(12, rows...))`);
  add("Layout", "Resizable", "双面板和可拖动分隔条。", `shadcn.Resizable(shadcn.ResizableProps{
    Width: 720, Height: 360, Left: navigation, Right: content,
})`);
  add("Layout", "Separator", "水平或垂直分隔线。", `shadcn.Separator(shadcn.SeparatorProps{})`);
  add("Layout", "Sidebar", "带分组、图标、选中项与折叠状态的应用侧栏。", `shadcn.Sidebar(shadcn.SidebarProps{
    Header: ui.Text("Tenon"), Groups: groups, Collapsed: collapsed,
})`);
  add("Layout", "Item", "媒体、标题、描述和尾部操作组成的列表项基元。", `shadcn.Item(shadcn.ItemProps{
    Media: icons.Icon("settings", 20),
    Title: "Appearance", Description: "Customize the theme",
    OnClick: openSettings,
})`);
  add("Display", "Badge", "四种语义变体的紧凑状态标签。", `shadcn.Badge(shadcn.BadgeProps{Variant: shadcn.BadgeSecondary}, ui.Text("New"))`);
  add("Display", "Avatar", "文本首字母头像与固定尺寸。", `shadcn.Avatar("TN", 44)`);
  add("Display", "Skeleton", "用于异步内容占位的脉冲骨架。", `shadcn.Skeleton(240, 18)`);
  add("Display", "Typography", "H1–H4、正文、Lead、Muted、引用和行内代码。", `ui.VStack(8,
    shadcn.H2("Typography"),
    shadcn.Lead("A clear visual hierarchy."),
    shadcn.P("Readable body text."),
    shadcn.Blockquote("Consistent by default."),
)`);
  add("Display", "Kbd", "单个快捷键与组合键展示。", `shadcn.KbdGroup("Ctrl", "K")`);
  add("Display", "Table", "基础表格、行、表头和单元格组合。", `shadcn.Table(
    shadcn.TableRow(shadcn.TableHead("Name"), shadcn.TableHead("Value")),
    shadcn.TableRow(shadcn.TableCell(ui.Text("Backend")), shadcn.TableCell(ui.Text("Gio"))),
)`);
  add("Display", "DataTable", "内置全局搜索、列排序和分页的数据表格。", `shadcn.DataTable(shadcn.DataTableProps{
    Columns: columns, Rows: rows, Search: true, PageSize: 20,
})`);
  add("Display", "Empty", "空状态图标、说明与可选操作。", `shadcn.Empty(shadcn.EmptyProps{
    Icon: icons.Icon("inbox", 28),
    Title: "No messages", Description: "New messages appear here.",
})`);
  add("Display", "BarChart", "轻量柱状图，复用主题颜色。", `shadcn.BarChart(shadcn.BarChartProps{
    Data: values, Labels: labels, Width: 480, Height: 240,
})`);
  add("Display", "LineChart", "折线图和可选面积填充。", `shadcn.LineChart(shadcn.LineChartProps{
    Data: values, Width: 480, Height: 240, Area: true,
})`);
  add("Display", "PieChart", "按数据比例绘制多色饼图。", `shadcn.PieChart(shadcn.PieChartProps{
    Slices: slices, Size: 240,
})`);
  add("Display", "Carousel", "带前后按钮和指示点的滑动内容。", `shadcn.Carousel(shadcn.CarouselProps{
    Slides: slides, Width: 640, Height: 320,
})`);
  add("Feedback", "Alert", "默认与危险语义的消息提醒。", `shadcn.Alert(shadcn.AlertProps{},
    shadcn.AlertTitle("Ready"),
    shadcn.AlertDescription("Your project is ready."),
)`);
  add("Feedback", "AlertDialog", "带取消与确认操作的模态确认框。", `shadcn.AlertDialog(shadcn.AlertDialogProps{
    Open: confirmOpen, Title: "Delete project?",
    OnCancel: close, OnAction: remove,
})`);
  add("Feedback", "Dialog", "带焦点约束、Esc 关闭和进出场动画的模态框。", `shadcn.Dialog(shadcn.DialogProps{Open: open, OnClose: close},
    shadcn.DialogTitle("Edit profile"),
    shadcn.DialogDescription("Update your public details."),
)`);
  add("Feedback", "Drawer", "从底部滑入的抽屉，带抓手与焦点约束。", `shadcn.Drawer(shadcn.DrawerProps{Open: open, OnClose: close}, content)`);
  add("Feedback", "Sheet", "从左右边缘滑入的面板。", `shadcn.Sheet(shadcn.SheetProps{Open: open, OnClose: close},
    shadcn.SheetTitle("Settings"), content,
)`);
  add("Feedback", "Toast", "全局通知与自动消退的 Toaster。", `// 在根节点挂载一次 shadcn.Toaster()
shadcn.Toast("Saved", "Your changes are now live.")
shadcn.ToastError("Failed", "Please try again.")`);
  add("Feedback", "Progress", "0 到 1 的确定进度条。", `shadcn.Progress(0.65)`);
  add("Feedback", "Spinner", "持续旋转的加载指示器。", `shadcn.Spinner(shadcn.SpinnerProps{Size: 24})`);
  add("Navigation", "Tabs", "分段标签页，支持方向键切换。", `shadcn.Tabs(shadcn.TabsProps{
    Tabs: []string{"Preview", "Code"}, Active: tab, OnChange: setTab,
})`);
  add("Navigation", "Accordion", "单展开折叠面板与高度动画。", `shadcn.Accordion([]shadcn.AccordionItemData{
    {Title: "Is it accessible?", Content: []*ui.Node{ui.Text("Basic semantics are available.")}},
})`);
  add("Navigation", "Collapsible", "独立内容区域的展开与收起。", `shadcn.Collapsible(open, toggle, ui.Text("Show details"), content)`);
  add("Navigation", "Breadcrumb", "层级路径与索引选择回调。", `shadcn.Breadcrumb([]string{"Home", "Library", "Components"}, navigate)`);
  add("Navigation", "Pagination", "页码、前后翻页与边界处理。", `shadcn.Pagination(shadcn.PaginationProps{
    Page: page, Total: 20, OnChange: setPage,
})`);
  add("Navigation", "NavigationMenu", "水平导航及下拉子菜单。", `shadcn.NavigationMenu([]shadcn.NavItem{
    {Label: "Documentation", OnSelect: openDocs},
})`);
  add("Navigation", "Menubar", "应用内多菜单栏，不是原生系统菜单。", `shadcn.Menubar([]shadcn.MenubarMenu{
    {Label: "File", Items: fileItems},
})`);
  add("Navigation", "ContextMenu", "右键触发的应用内上下文菜单。", `shadcn.ContextMenu(trigger, []shadcn.MenuItem{
    {Label: "Copy", OnSelect: copy},
})`);
  add("Navigation", "DropdownMenu", "锚定菜单、方向键与视口约束。", `shadcn.DropdownMenu(trigger, []shadcn.MenuItem{
    {Label: "Settings", OnSelect: openSettings},
})`);
  add("Navigation", "Command", "可搜索的命令面板与选项回调。", `shadcn.Command(shadcn.CommandProps{
    Open: open, OnClose: close, Items: commands,
})`);
  add("Overlay", "Popover", "锚定浮层、外部点击关闭和视口翻转。", `shadcn.Popover(ui.Text("Open"), ui.Text("Popover content"))`);
  add("Overlay", "Tooltip", "悬停提示，自动换行并避开视口边缘。", `shadcn.Tooltip("Helpful hint", icons.Icon("info", 18))`);
  add("Overlay", "HoverCard", "允许指针进入卡片的悬停详情。", `shadcn.HoverCard(ui.Text("@tenon"), ui.Text("Declarative Go UI"))`);
  return items;
})();

package main

import (
	"strings"

	"github.com/sjm1327605995/tenon/pkg/icons"
	"github.com/sjm1327605995/tenon/pkg/shadcn"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
	"github.com/sjm1327605995/tenon/yoga"
)

type docsApp struct {
	ui.Component
	page, selected string
	query, copied  string
	dark           bool
	previewText    string
	previewChecked bool
	previewValue   float32
	playDirection  string
	playJustify    string
	playAlign      string
	playContent    string
	playSelf       string
	playBox        string
	playGap        float32
	playPadding    float32
	playWrap       bool
	playRTL        bool
	playReady      bool
}

func (a *docsApp) update(fn func()) { a.Context().Update(fn) }

func (a *docsApp) navigate(page string) {
	a.update(func() {
		a.page, a.query = page, ""
	})
}

func (a *docsApp) theme() ui.Theme {
	theme := ui.LightTheme
	if a.dark {
		theme = ui.DarkTheme
	}
	theme.Primary = ui.Hex("#6657e8")
	theme.PrimaryForeground = ui.White
	theme.Ring = ui.Hex("#998cff")
	theme.Accent = ui.Hex("#efedff")
	theme.AccentForeground = ui.Hex("#5545d7")
	if a.dark {
		theme.Accent = ui.Hex("#27233f")
		theme.AccentForeground = ui.Hex("#c6bfff")
	}
	return theme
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
	return ui.ThemeProvider(theme, root, shadcn.Toaster())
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
	return ui.VStack(8,
		ui.Text(kicker, ui.FontSize(11), ui.Bold, ui.TextColor(ui.Hex("#6657e8"))),
		ui.Text(title, ui.FontSize(32), ui.Bold),
		ui.Text(description, ui.FontSize(15), ui.TextColor(ui.Hex("#71717a"))),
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
	switch component {
	case "Button", "ButtonGroup":
		return shadcn.Button(shadcn.ButtonProps{OnClick: func() { shadcn.Toast("Button", "Tenon 原生点击事件") }}, ui.Text("Continue"))
	case "Input", "InputGroup", "InputOTP", "Textarea", "Field", "Form":
		return shadcn.Input(shadcn.InputProps{Value: a.previewText, Placeholder: "在 Tenon 中输入…", OnChange: func(value string) { a.update(func() { a.previewText = value }) }})
	case "Checkbox", "Switch", "Toggle", "ToggleGroup":
		return shadcn.Switch(shadcn.SwitchProps{Checked: a.previewChecked, OnChange: func(value bool) { a.update(func() { a.previewChecked = value }) }})
	case "Slider":
		return shadcn.Slider(shadcn.SliderProps{Min: 0, Max: 100, Value: a.previewValue, OnChange: func(value float32) { a.update(func() { a.previewValue = value }) }})
	case "Progress":
		return shadcn.Progress(0.65)
	case "Spinner", "Skeleton":
		return shadcn.Spinner(shadcn.SpinnerProps{Size: 28})
	case "Badge":
		return shadcn.Badge(shadcn.BadgeProps{}, ui.Text("New"))
	case "Alert":
		return shadcn.Alert(shadcn.AlertProps{}, shadcn.AlertTitle("Ready"), shadcn.AlertDescription("Tenon 文档应用正在运行"))
	case "BarChart":
		return shadcn.BarChart(shadcn.BarChartProps{Data: []float32{2, 5, 3, 8}, Labels: []string{"A", "B", "C", "D"}, Width: 360, Height: 160})
	case "LineChart":
		return shadcn.LineChart(shadcn.LineChartProps{Data: []float32{2, 5, 3, 8}, Width: 360, Height: 160, Area: true})
	case "PieChart":
		return shadcn.PieChart(shadcn.PieChartProps{Size: 160, Slices: []shadcn.PieSlice{{Value: 5, Color: ui.Hex("#6657e8")}, {Value: 3, Color: ui.Hex("#14b8a6")}, {Value: 2, Color: ui.Hex("#f59e0b")}}})
	default:
		return ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(14)),
			icons.Icon("component", 30, ui.TextColor(ui.Hex("#6657e8"))),
			ui.Text(component+" 使用同一组件生命周期", ui.FontSize(15)),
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

func main() {
	ui.WindowTitle("Tenon — Documentation")
	ui.WindowSize(1280, 900)
	ui.WindowMinSize(1000, 700)
	ui.Run(ui.Render(&docsApp{}))
}

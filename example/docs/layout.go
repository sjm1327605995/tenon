package main

import (
	"fmt"

	"github.com/sjm1327605995/tenon/pkg/shadcn"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
	"github.com/sjm1327605995/tenon/yoga"
)

var yogaProperties = [][3]string{
	{"direction", "Direction(yoga.Direction…)", "Inherit / LTR / RTL"},
	{"flex-direction", "FlexDirection(…) / Row / Column", "四种主轴方向"},
	{"justify-content", "JustifyContent(yoga.Justify…)", "Start / Center / End / Between / Around / Evenly"},
	{"align-content", "AlignContent(yoga.Align…)", "多行交叉轴分布"},
	{"align-items", "AlignItems(yoga.Align…)", "含 Stretch / Baseline"},
	{"align-self", "AlignSelf(yoga.Align…)", "覆盖单个子元素对齐"},
	{"position", "PositionType(…) / Absolute / Relative / Static", "Static / Relative / Absolute"},
	{"flex-wrap", "FlexWrap(…) / Wrap / NoWrap", "NoWrap / Wrap / WrapReverse"},
	{"overflow", "Overflow(yoga.Overflow…)", "Visible / Hidden / Scroll"},
	{"display", "Display(yoga.Display…)", "Flex / None / Contents"},
	{"box-sizing", "BoxSizing(yoga.BoxSizing…)", "BorderBox / ContentBox"},
	{"flex", "Flex(number)", "Yoga flex 简写"},
	{"flex-grow / flex-shrink", "Grow(number) / Shrink(number)", "NaN 恢复未设置"},
	{"flex-basis", "FlexBasisValue(Px/Pct/Auto/Unset)", "Point / Percent / Auto"},
	{"width / height", "Dimension(axis, value)", "WidthValue / HeightValue 等简写"},
	{"min / max dimensions", "MinDimension / MaxDimension", "Point / Percent / Unset"},
	{"margin", "MarginAt(edge, value)", "九种 Edge；Point / Percent / Auto"},
	{"padding", "PaddingAt(edge, value)", "九种 Edge；Point / Percent"},
	{"border-width", "BorderAt(edge, Px(value))", "九种 Edge；Point"},
	{"inset", "Inset(edge, value)", "物理、逻辑和简写边"},
	{"gap", "GapAt(gutter, value)", "All / Row / Column；Point / Percent"},
	{"aspect-ratio", "AspectRatio(number)", "宽 / 高"},
}

func playgroundSelect(value string, options []string, onChange func(string)) *ui.Node {
	return shadcn.Select(shadcn.SelectProps{
		Value: value, Options: options, Style: []ui.StyleOpt{ui.Width(200)}, OnChange: onChange,
	})
}

func playgroundControl(label string, control *ui.Node) *ui.Node {
	return ui.VStack(4, shadcn.TextMuted(label, 11), control)
}

func playgroundRow(children ...*ui.Node) *ui.Node {
	return ui.Div(append([]*ui.Node{ui.Style(ui.Row, ui.Wrap, ui.ItemsEnd, ui.Gap(12))}, children...)...)
}

func (a *docsApp) layoutPage() *ui.Node {
	if a.page != "layout" {
		return nil
	}
	theme := a.theme()
	code := `ui.Div(ui.Style(
    ui.Row,
    ui.Direction(yoga.DirectionRTL),
    ui.BoxSizing(yoga.BoxSizingContentBox),
    ui.WidthValue(ui.Pct(80)),
    ui.MinDimension(yoga.DimensionWidth, ui.Px(320)),
    ui.PaddingAt(yoga.EdgeHorizontal, ui.Px(24)),
    ui.ColumnGap(12),
    ui.AlignItems(yoga.AlignBaseline),
    ui.FlexWrap(yoga.WrapWrap),
))`
	rows := make([]*ui.Node, 0, len(yogaProperties))
	for _, property := range yogaProperties {
		rows = append(rows, ui.Div(ui.Style(ui.Row, ui.Gap(12), ui.WidthPct(100), ui.PaddingXY(12, 9), ui.Border(1, theme.Border)),
			ui.Text(property[0], ui.FontSize(12), ui.Semibold).Style(ui.Width(190)),
			ui.Text(property[1], ui.FontSize(12), ui.TextColor(theme.Primary)).Style(ui.Width(390)),
			ui.Text(property[2], ui.FontSize(12), ui.TextColor(theme.MutedForeground)).Style(ui.Grow(1)),
		))
	}
	boxes := []*ui.Node{ui.Style(a.playgroundStyle()...)}
	for i, size := range []float32{64, 94, 64, 84, 64} {
		width := float32(74)
		if i == 3 {
			width = 110
		}
		itemStyle := []ui.StyleOpt{
			ui.Width(width), ui.Radius(10),
			ui.Bg(theme.Card), ui.Border(1, theme.Border),
			ui.Shadow(ui.Color{A: 18}, 0, 1, 3, 0),
			ui.ItemsCenter, ui.JustifyCenter,
		}
		if i != 1 || a.playSelf != "stretch" {
			itemStyle = append(itemStyle, ui.Height(size))
		}
		if i == 1 {
			switch a.playSelf {
			case "flex-start":
				itemStyle = append(itemStyle, ui.AlignSelf(yoga.AlignFlexStart))
			case "center":
				itemStyle = append(itemStyle, ui.AlignSelf(yoga.AlignCenter))
			case "flex-end":
				itemStyle = append(itemStyle, ui.AlignSelf(yoga.AlignFlexEnd))
			case "baseline":
				itemStyle = append(itemStyle, ui.AlignSelf(yoga.AlignBaseline))
			case "stretch":
				itemStyle = append(itemStyle, ui.AlignSelf(yoga.AlignStretch))
			}
		}
		boxes = append(boxes, ui.Div(ui.Style(itemStyle...),
			ui.Text(fmt.Sprintf("%02d", i+1), ui.FontSize([]float32{16, 22, 14, 18, 16}[i]), ui.Bold, ui.TextColor(theme.Primary))))
	}
	alignmentOptions := []string{"stretch", "flex-start", "center", "flex-end", "baseline"}
	contentOptions := []string{"flex-start", "center", "flex-end", "space-between", "space-around", "space-evenly", "stretch"}
	selfOptions := []string{"auto", "flex-start", "center", "flex-end", "baseline", "stretch"}
	return docScroll(docColumn(
		docSectionTitle("YOGA 3.2.1", "完整的 Flexbox 布局入口。", "Point、Percent、Auto 和 Unset 使用统一 Length；所有属性通过同一同步路径进入 Yoga。"),
		docCode(code),
		docSectionTitle("TENON LIVE LAYOUT", "真实 Yoga playground", "组合主轴、对齐、方向、盒模型和间距，观察同一棵 Tenon/Yoga 树的真实结果。"),
		playgroundRow(
			playgroundControl("direction", playgroundSelect(a.playDirection, []string{"row", "column", "row-reverse", "column-reverse"}, func(value string) { a.update(func() { a.playDirection = value }) })),
			playgroundControl("justify-content", playgroundSelect(a.playJustify, []string{"flex-start", "center", "flex-end", "space-between", "space-around", "space-evenly"}, func(value string) { a.update(func() { a.playJustify = value }) })),
			playgroundControl(fmt.Sprintf("gap %.0f", a.playGap), shadcn.Slider(shadcn.SliderProps{Min: 0, Max: 32, Value: a.playGap, OnChange: func(value float32) { a.update(func() { a.playGap = value }) }})),
			playgroundControl("wrap", shadcn.Switch(shadcn.SwitchProps{Checked: a.playWrap, OnChange: func(value bool) { a.update(func() { a.playWrap = value }) }})),
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, Size: shadcn.SizeSm, OnClick: func() { a.update(a.resetPlayground) }}, ui.Text("重置")),
		),
		playgroundRow(
			playgroundControl("align-items", playgroundSelect(a.playAlign, alignmentOptions, func(value string) { a.update(func() { a.playAlign = value }) })),
			playgroundControl("align-content", playgroundSelect(a.playContent, contentOptions, func(value string) { a.update(func() { a.playContent = value }) })),
			playgroundControl("02 · align-self", playgroundSelect(a.playSelf, selfOptions, func(value string) { a.update(func() { a.playSelf = value }) })),
			playgroundControl("box-sizing", playgroundSelect(a.playBox, []string{"border-box", "content-box"}, func(value string) { a.update(func() { a.playBox = value }) })),
			playgroundControl(fmt.Sprintf("padding %.0f", a.playPadding), shadcn.Slider(shadcn.SliderProps{Min: 0, Max: 32, Value: a.playPadding, OnChange: func(value float32) { a.update(func() { a.playPadding = value }) }})),
			playgroundControl("RTL", shadcn.Switch(shadcn.SwitchProps{Checked: a.playRTL, OnChange: func(value bool) { a.update(func() { a.playRTL = value }) }})),
		),
		ui.Div(boxes...),
		docSectionTitle("REFERENCE", "属性与 API 对照", "通用 Length 与具名简写共用同一实现。"),
		ui.VStack(0, rows...),
		ui.Text("边缘样式按 All → Horizontal / Vertical → Start / End → 物理边应用。OverflowScroll 设置 overflow 与裁剪；滚轮、键盘曝光和滚动条使用 ScrollView。", ui.TextColor(theme.MutedForeground)),
	))
}

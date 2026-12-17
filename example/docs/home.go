package main

import (
	"fmt"

	"github.com/sjm1327605995/tenon/pkg/icons"
	"github.com/sjm1327605995/tenon/pkg/shadcn"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func (a *docsApp) homePage() *ui.Node {
	if a.page != "home" {
		return nil
	}
	narrow := ui.Viewport().W < 700
	heroDirection := ui.Row
	featureDirection := ui.Row
	metricDirection := []ui.StyleOpt{ui.Row, ui.WidthPct(100), ui.Radius(14), ui.Border(1, a.theme().Border), ui.Clip}
	if narrow {
		heroDirection = ui.Column
		featureDirection = ui.Column
		metricDirection = append(metricDirection, ui.Wrap)
	}
	heroCode := `func Profile() *ui.Node {
  name, setName := ui.UseState("Tenon")
  return ui.VStack(12,
    ui.Text("Profile").FontSize(22),
    shadcn.TextField(name, setName),
    shadcn.TextButton("Clear", func() { setName("") }),
  ).Width(360).Padding(24)
}`
	metrics := [][2]string{{"3.2.1", "Yoga 布局基线"}, {"60+", "组件与组合基元"}, {fmt.Sprint(icons.Count()), "Lucide 图标名称"}, {"2", "统一生命周期渲染端"}}
	metricNodes := make([]*ui.Node, 0, len(metrics))
	for _, metric := range metrics {
		style := []ui.StyleOpt{ui.Grow(1), ui.Padding(22), ui.Bg(a.theme().Card)}
		if narrow {
			style = []ui.StyleOpt{ui.WidthPct(50), ui.Shrink(1), ui.Padding(22), ui.Bg(a.theme().Card)}
		}
		metricNodes = append(metricNodes, ui.Div(ui.Style(style...),
			ui.Text(metric[0], ui.FontSize(25), ui.Bold), ui.Text(metric[1], ui.FontSize(12), ui.TextColor(a.theme().MutedForeground))))
	}
	features := [][4]string{
		{"⌘", "完整 Yoga 样式入口", "完整 Flexbox、逻辑边缘、百分比、Auto 与 RTL，统一映射至 Yoga 3.2.1。", "layout"},
		{"◇", "组件不是黑盒", "组件返回普通 Node，与布局、主题、Hooks 和自定义组件自由组合。", "components"},
		{"✦", "完整 Lucide 图标集", fmt.Sprintf("%d 个名称（含别名）经过几何转换与解析测试。", icons.Count()), "icons"},
		{"⬡", "一个 UI，两种渲染端", "Gio 面向桌面 UI，独立 G3N 模块面向原生 3D 场景。", "home"},
	}
	featureNodes := make([]*ui.Node, 0, len(features))
	for _, feature := range features {
		page := feature[3]
		featureNodes = append(featureNodes, ui.Div(ui.Style(ui.Column, ui.Gap(10), ui.Grow(1), ui.Padding(22), ui.Radius(14), ui.Border(1, a.theme().Border), ui.Bg(a.theme().Card)),
			icons.Icon("box", 26, ui.TextColor(a.theme().Primary)), ui.Text(feature[1], ui.FontSize(17), ui.Semibold),
			ui.Text(feature[2], ui.FontSize(13), ui.TextColor(a.theme().MutedForeground)),
			shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Ghost, OnClick: func() { a.navigate(page) }}, ui.Text("了解更多 →", ui.TextColor(a.theme().Primary)))))
	}
	return docScroll(docColumn(
		ui.Div(ui.Style(heroDirection, ui.ItemsCenter, ui.Gap(42), ui.WidthPct(100), ui.PaddingXY(0, 38)),
			ui.VStack(18,
				ui.Text("GO-NATIVE DECLARATIVE UI", ui.FontSize(11), ui.Bold, ui.TextColor(a.theme().Primary)),
				ui.Text("用 Go 构建界面，", ui.FontSize(42), ui.Bold),
				ui.Text("让布局与渲染各就其位。", ui.FontSize(36), ui.Bold, ui.TextColor(a.theme().Primary)),
				ui.Text("Yoga Flexbox、组件与 Hooks、响应式数据绑定，以及统一的 Gio / G3N 生命周期。业务代码始终是普通 Go。", ui.FontSize(16), ui.TextColor(a.theme().MutedForeground)),
				ui.Div(ui.Style(ui.Row, ui.Gap(12)),
					shadcn.Button(shadcn.ButtonProps{OnClick: func() { a.navigate("components") }}, ui.Text("快速开始 →")),
					shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, OnClick: func() { a.navigate("components") }}, ui.Text("浏览组件"))),
			).Style(ui.Grow(1), ui.Shrink(1), ui.MinWidth(0)),
			ui.Div(ui.Style(ui.Width(450), ui.Shrink(1), ui.MinWidth(0)), docCode(heroCode)),
		),
		ui.Div(append([]*ui.Node{ui.Style(metricDirection...)}, metricNodes...)...),
		docSectionTitle("REAL RENDERING", "不是静态展示，是正在运行的 Tenon。", "这个文档应用自身就使用 Tenon 组件、布局、事件和主题。以下控件可以直接操作。"),
		shadcn.Card(shadcn.CardHeader(shadcn.CardTitle("Tenon component showcase")), shadcn.CardContent(
			ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(16)),
				shadcn.Button(shadcn.ButtonProps{OnClick: func() { shadcn.Toast("Hello Tenon", "文档首页也是 Tenon 应用") }}, ui.Text("Continue")),
				shadcn.Badge(shadcn.BadgeProps{Variant: shadcn.BadgeSecondary}, ui.Text("Native UI")),
				shadcn.Switch(shadcn.SwitchProps{Checked: a.previewChecked, OnChange: func(value bool) { a.update(func() { a.previewChecked = value }) }}),
				shadcn.Progress(0.65),
			),
		)),
		ui.Div(append([]*ui.Node{ui.Style(featureDirection, ui.Gap(16), ui.WidthPct(100))}, featureNodes[:2]...)...),
		ui.Div(append([]*ui.Node{ui.Style(featureDirection, ui.Gap(16), ui.WidthPct(100))}, featureNodes[2:]...)...),
		docSectionTitle("QUICK START", "从一个窗口开始。", "克隆项目即可运行同一文档应用和完整组件目录。"),
		ui.Div(ui.Style(ui.Row, ui.Gap(12)), docCode("git clone https://github.com/sjm1327605995/tenon.git\ncd tenon\ngo run ./example/docs\n\ngo run ./example/catalog"), docCopyButton("git clone https://github.com/sjm1327605995/tenon.git\ncd tenon\ngo run ./example/docs")),
	))
}

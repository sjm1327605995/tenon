package main

import (
	"fmt"

	"github.com/sjm1327605995/tenon/pkg/icons"
	"github.com/sjm1327605995/tenon/pkg/shadcn"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func (a *docsApp) componentsPage() *ui.Node {
	if a.page != "components" {
		return nil
	}
	theme := a.theme()
	category := ""
	items := make([]*ui.Node, 0, len(docComponents)+8)
	for _, component := range filteredComponents(a.query) {
		if component.Category != category {
			category = component.Category
			items = append(items, ui.Text(category, ui.FontSize(11), ui.Bold, ui.TextColor(theme.MutedForeground)))
		}
		current := component
		items = append(items, shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Ghost, Size: shadcn.SizeSm, OnClick: func() {
			a.update(func() { a.selected = current.Name })
		}}, ui.Text(current.Name, ui.StyleIf(a.selected == current.Name, ui.TextColor(theme.Primary), ui.Bold))).Key(current.Name))
	}
	if len(items) == 0 {
		items = append(items, ui.Text("没有匹配组件", ui.TextColor(theme.MutedForeground)))
	}
	selected := a.componentByName(a.selected)
	detail := ui.VStack(18,
		ui.Text("文档 / 组件 / "+selected.Name, ui.FontSize(12), ui.TextColor(theme.MutedForeground)),
		docSectionTitle(selected.Category, selected.Name, selected.Description),
		shadcn.Card(shadcn.CardHeader(shadcn.CardTitle("实时预览")), shadcn.CardContent(ui.Div(ui.Style(ui.Row, ui.ItemsCenter), a.preview(selected.Name)))),
		ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(12)), ui.Text("示例", ui.FontSize(22), ui.Semibold), docCopyButton(selected.Code)),
		docCode(selected.Code),
		ui.Text("组件返回普通 *ui.Node，可以使用 Style、Key 和事件修饰。每个目录项都在 pkg/shadcn 的生命周期 fixture 中挂载和关闭。", ui.TextColor(theme.MutedForeground)),
	)
	return ui.Div(ui.Style(ui.Row, ui.WidthPct(100), ui.HeightPct(100)),
		ui.Div(ui.Style(ui.Column, ui.Gap(8), ui.Width(250), ui.HeightPct(100), ui.Padding(16), ui.Border(1, theme.Border)),
			shadcn.Input(shadcn.InputProps{Value: a.query, Placeholder: "搜索组件…", OnChange: func(value string) { a.update(func() { a.query = value }) }}),
			ui.ScrollView(ui.Style(ui.Grow(1), ui.MinHeight(0)), ui.VStack(6, items...)),
			ui.Text("go run ./example/catalog", ui.FontSize(11), ui.TextColor(theme.Primary)),
		),
		ui.ScrollView(ui.Style(ui.Grow(1), ui.MinHeight(0), ui.ItemsCenter), detail.Style(ui.WidthPct(100), ui.MaxWidth(850), ui.Padding(32))),
	)
}

func (a *docsApp) iconsPage() *ui.Node {
	if a.page != "icons" {
		return nil
	}
	theme := a.theme()
	matches := filteredIcons(a.query)
	cards := make([]*ui.Node, 0, len(matches))
	for _, name := range matches {
		current := name
		cards = append(cards, ui.Div(ui.Style(ui.Column, ui.ItemsCenter, ui.JustifyCenter, ui.Gap(8), ui.Width(104), ui.Height(100), ui.Radius(10), ui.Border(1, theme.Border), ui.Bg(theme.Card)),
			ui.OnClick(func() {
				ui.SetClipboardText(fmt.Sprintf("icons.Icon(%q, 20)", current))
				a.update(func() { a.copied = current })
				shadcn.Toast("图标代码已复制", current)
			}),
			icons.Icon(current, 26), ui.Text(current, ui.FontSize(10), ui.TextColor(theme.MutedForeground)),
		).Key(current))
	}
	return docScroll(docColumn(
		docSectionTitle("VECTOR ICONS", fmt.Sprintf("%d 个图标，直接用于 Go。", icons.Count()), "官方 Lucide SVG 已转换为 Tenon 路径数据。名称包含上游别名，全部通过几何解析测试。"),
		ui.Div(ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(16)),
			shadcn.Input(shadcn.InputProps{Value: a.query, Placeholder: "搜索 house、arrow、chart…", OnChange: func(value string) { a.update(func() { a.query = value }) }}).Style(ui.Grow(1)),
			docCopyButton(`icons.Icon("house", 20)`),
		),
		ui.Text(fmt.Sprintf("显示前 %d 个匹配项 · 点击图标复制 Go 代码", len(matches)), ui.FontSize(12), ui.TextColor(theme.MutedForeground)),
		ui.Div(append([]*ui.Node{ui.Style(ui.Row, ui.Wrap, ui.Gap(10), ui.ContentStart, ui.WidthPct(100))}, cards...)...),
		ui.If(a.copied != "", ui.Text("最近复制："+a.copied, ui.TextColor(theme.Primary))),
		ui.Text("固定 Lucide 提交 c7977adf07596b573bb01ff83e9c29501d1e341b。ISC / Feather MIT 许可证保留在 pkg/icons/LICENSE。", ui.FontSize(12), ui.TextColor(theme.MutedForeground)),
	))
}

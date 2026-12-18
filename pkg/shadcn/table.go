package shadcn

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// Table 是简单表格容器（等宽列：单元格用 Grow 平分）。
// 用法：Table(TableRow(TableHead("名称"), TableHead("邮箱")), TableRow(TableCell(...), TableCell(...)))
func Table(children ...*ui.Node) *ui.Node { return ui.Use(table, nodesProps{children}) }

func table(p nodesProps) *ui.Node {
	// shadcn v4: w-full text-sm，无强制外圆角硬框，由行间 border-b 分隔。
	base := ui.Style(ui.Column, ui.WidthPct(100))
	return ui.Div(append([]*ui.Node{base}, p.children...)...)
}

// TableRow 是一行，带 hover:bg-muted/50 与底部 border-b 分隔线。
func TableRow(children ...*ui.Node) *ui.Node { return ui.Use(tableRow, nodesProps{children}) }

func tableRow(p nodesProps) *ui.Node {
	th := ui.UseTheme()
	hovered, _, ia := ui.UseInteraction()
	rowSt := []ui.StyleOpt{ui.Row, ui.ItemsCenter}
	if hovered {
		rowSt = append(rowSt, ui.Bg(over(th.Muted, th.Background, 0.5)))
	}
	inner := ui.Div(append([]*ui.Node{ui.Style(rowSt...), ia}, p.children...)...)
	return ui.Div(ui.Style(ui.Column),
		inner,
		ui.Div(ui.Style(ui.Height(1), ui.Bg(th.Border))),
	)
}

// TableHead 是表头单元格（shadcn v4: h-10 px-2 font-medium text-foreground）。
func TableHead(text string) *ui.Node { return ui.Use(tableHead, text) }

func tableHead(text string) *ui.Node {
	th := ui.UseTheme()
	return ui.Div(ui.Style(ui.Grow(1), ui.Height(40), ui.PaddingXY(12, 0), ui.ItemsCenter),
		ui.Text(text, ui.FontSize(14), ui.Medium, ui.TextColor(th.Foreground)))
}

// TableCell 是数据单元格（shadcn v4: p-2 align-middle）。
func TableCell(children ...*ui.Node) *ui.Node {
	base := ui.Style(ui.Grow(1), ui.PaddingXY(12, 10), ui.FontSize(14))
	return ui.Div(append([]*ui.Node{base}, children...)...)
}

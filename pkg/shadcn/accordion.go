package shadcn

import (
	"github.com/sjm1327605995/tenon/pkg/primitives"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

// ---- React-style Compound Accordion (built on pkg/primitives) ----

// AccordionMode selects single-open or multi-open behavior for AccordionRoot.
type AccordionMode = primitives.AccordionMode

const (
	AccordionSingle   = primitives.AccordionSingle
	AccordionMultiple = primitives.AccordionMultiple
)

// AccordionRootProps configures a compound shadcn/ui Accordion:
//
//	shadcn.AccordionRoot(shadcn.AccordionRootProps{Collapsible: true, DefaultValue: "item-1"},
//	    shadcn.AccordionItem("item-1",
//	        shadcn.AccordionTrigger(ui.Text("Is it accessible?")),
//	        shadcn.AccordionContent(ui.Text("Yes. It adheres to the WAI-ARIA design pattern.")),
//	    ),
//	)
type AccordionRootProps struct {
	Mode         AccordionMode
	Value        string
	DefaultValue string
	Collapsible  bool
	OnChange     func(string)
}

// AccordionRoot provides accordion state and vertical arrow navigation to AccordionItem children.
func AccordionRoot(p AccordionRootProps, children ...*ui.Node) *ui.Node {
	return primitives.AccordionRoot(primitives.AccordionRootProps{
		Mode:         p.Mode,
		Value:        p.Value,
		DefaultValue: p.DefaultValue,
		Collapsible:  p.Collapsible,
		OnChange:     p.OnChange,
		Style:        []ui.StyleOpt{ui.Column},
	}, children...)
}

type accordionItemStyledProps struct {
	value    string
	children []*ui.Node
}

// AccordionItem scopes a single item value and renders the shadcn v4 bottom divider.
func AccordionItem(value string, children ...*ui.Node) *ui.Node {
	return ui.Use(accordionItemStyled, accordionItemStyledProps{value: value, children: children})
}

func accordionItemStyled(p accordionItemStyledProps) *ui.Node {
	th := ui.UseTheme()
	return primitives.AccordionItem(p.value,
		ui.Div(ui.Style(ui.Column),
			ui.Div(append([]*ui.Node{ui.Style(ui.Column)}, p.children...)...),
			ui.Div(ui.Style(ui.Height(1), ui.Bg(th.Border))),
		),
	)
}

// AccordionTrigger renders the clickable shadcn v4 accordion header with rotating chevron.
func AccordionTrigger(children ...*ui.Node) *ui.Node {
	return ui.Use(accordionTriggerStyled, nodesProps{children: children})
}

func accordionTriggerStyled(p nodesProps) *ui.Node {
	th := ui.UseTheme()
	it := primitives.UseAccordionItem()
	hovered, _, ia := ui.UseInteraction()
	rot := float32(0)
	if it.Open {
		rot = 180
	}
	chevRot := ui.UseTween(rot, 200, ui.EaseOut)
	titleColor := th.Foreground
	if hovered {
		titleColor = over(th.Foreground, th.MutedForeground, 0.4)
	}
	label := ui.Div(append([]*ui.Node{ui.Style(ui.Row, ui.ItemsCenter, ui.Gap(8),
		ui.FontSize(14), ui.Medium, ui.TextColor(titleColor))}, p.children...)...)
	return ui.Div(
		ui.Style(ui.Row, ui.ItemsCenter, ui.JustifyBetween, ui.PaddingXY(0, 16)),
		ui.Focusable(true),
		ui.AccessibilityRoleOf(ui.AccessibilityButton),
		ui.AccessibilitySelected(it.Open),
		ui.OnClick(func() {
			if it.Toggle != nil {
				it.Toggle()
			}
		}), ia,
		label,
		ui.Div(ui.Style(ui.Rotate(chevRot)),
			ui.Icon(ui.IconChevronDown, 16, ui.TextColor(th.MutedForeground))),
	)
}

// AccordionContent animates height smoothly when its enclosing AccordionItem opens or closes.
func AccordionContent(children ...*ui.Node) *ui.Node {
	return ui.Use(accordionContentStyled, nodesProps{children: children})
}

func accordionContentStyled(p nodesProps) *ui.Node {
	th := ui.UseTheme()
	it := primitives.UseAccordionItem()
	cref, crect := ui.UseMeasure()
	target := float32(0)
	if it.Open {
		target = crect.H
	}
	h := ui.UseTween(target, 200, ui.EaseOut)
	if !it.Open && h <= 0.5 {
		return nil
	}
	return ui.Div(
		ui.Style(ui.Height(h), ui.Clip),
		ui.Div(cref, ui.Style(ui.Absolute, ui.Left(0), ui.Top(0), ui.WidthPct(100), ui.Column),
			ui.Div(append([]*ui.Node{ui.Style(ui.Column, ui.Gap(6),
				ui.FontSize(14), ui.TextColor(th.Foreground))}, p.children...)...),
			ui.Div(ui.Style(ui.Height(16))),
		),
	)
}

// ---- Accordion shorthand ----

type AccordionItemData struct {
	Title   string
	Content []*ui.Node
}

type accordionProps struct{ items []AccordionItemData }

// Accordion 是可折叠面板组（shadcn 单开模式）：同一时刻至多展开一项，默认首项展开，
// 展开/收起带高度滑动动画、chevron 旋转，与 shadcn/ui 一致。
func Accordion(items []AccordionItemData) *ui.Node {
	return ui.Use(accordion, accordionProps{items: items})
}

func accordion(p accordionProps) *ui.Node {
	openIdx, setOpen := ui.UseState(0) // 默认首项展开
	n := len(p.items)
	cur := openIdx
	if n == 0 {
		cur = -1
	} else if cur >= n {
		cur = n - 1
	}
	ui.UseEffect(func() ui.Cleanup {
		if cur != openIdx {
			setOpen(cur)
		}
		return nil
	}, n)

	kids := []*ui.Node{ui.Style(ui.Column), ui.ArrowNav(ui.NavVertical)}
	for i, it := range p.items {
		idx := i
		kids = append(kids, ui.Use(accordionItem, accordionItemProps{
			title: it.Title, content: it.Content, open: cur == idx, last: i == n-1,
			onToggle: func() {
				if cur == idx {
					setOpen(-1)
				} else {
					setOpen(idx)
				}
			},
		}))
	}
	return ui.Div(kids...)
}

type accordionItemProps struct {
	title    string
	content  []*ui.Node
	open     bool
	last     bool
	onToggle func()
}

func accordionItem(p accordionItemProps) *ui.Node {
	th := ui.UseTheme()
	hovered, _, ia := ui.UseInteraction()
	cref, crect := ui.UseMeasure() // 测量内容自然高度

	target := float32(0)
	if p.open {
		target = crect.H
	}
	h := ui.UseTween(target, 200, ui.EaseOut) // 高度滑动，ease-out 与 shadcn 一致
	rot := float32(0)
	if p.open {
		rot = 180
	}
	chevRot := ui.UseTween(rot, 200, ui.EaseOut) // chevron 旋转动画

	titleColor := th.Foreground
	if hovered {
		titleColor = over(th.Foreground, th.MutedForeground, 0.4) // 悬停轻微变化（替代 text-decoration:underline）
	}

	// 触发头：justify-between，medium 14px，py-4，右侧旋转 chevron
	header := ui.Div(
		ui.Style(ui.Row, ui.ItemsCenter, ui.JustifyBetween, ui.PaddingXY(0, 16)),
		ui.Focusable(true),
		ui.OnClick(p.onToggle), ia,
		ui.Text(p.title, ui.FontSize(14), ui.Medium, ui.TextColor(titleColor)),
		ui.Div(ui.Style(ui.Rotate(chevRot)),
			ui.Icon(ui.IconChevronDown, 16, ui.TextColor(th.MutedForeground))),
	)

	// 外层裁剪到动画高度；内层绝对定位，按自然高度布局并被测量（不被动画高度挤压）。
	body := ui.Div(
		ui.Style(ui.Height(h), ui.Clip),
		ui.Div(cref, ui.Style(ui.Absolute, ui.Left(0), ui.Top(0), ui.WidthPct(100), ui.Column),
			ui.Div(append([]*ui.Node{ui.Style(ui.Column, ui.Gap(6),
				ui.FontSize(14), ui.TextColor(th.Foreground))}, p.content...)...),
			ui.Div(ui.Style(ui.Height(16))), // pb-4
		),
	)

	item := ui.Div(ui.Style(ui.Column), header, body)
	if !p.last { // 项间下边框（border-b）
		return ui.Div(ui.Style(ui.Column), item, ui.Div(ui.Style(ui.Height(1), ui.Bg(th.Border))))
	}
	return item
}

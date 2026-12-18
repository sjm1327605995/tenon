package shadcn

import (
	"github.com/sjm1327605995/tenon/pkg/primitives"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

// ---- React-style Compound Select (built on pkg/primitives) ----

// SelectRootProps configures a compound shadcn/ui Select:
//
//	shadcn.SelectRoot(shadcn.SelectRootProps{DefaultValue: "apple"},
//	    shadcn.SelectTrigger(shadcn.SelectValue("Select a fruit")),
//	    shadcn.SelectContent(
//	        shadcn.SelectItem("apple", "Apple"),
//	        shadcn.SelectItem("banana", "Banana"),
//	    ),
//	)
type SelectRootProps struct {
	Value         string
	DefaultValue  string
	OnValueChange func(string)
	Open          *bool
	DefaultOpen   bool
	OnOpenChange  func(bool)
}

// SelectRoot manages selected value, open state, anchor bounds and focus handoff.
func SelectRoot(p SelectRootProps, children ...*ui.Node) *ui.Node {
	return primitives.SelectRoot(primitives.SelectRootProps{
		Value:         p.Value,
		DefaultValue:  p.DefaultValue,
		OnValueChange: p.OnValueChange,
		Open:          p.Open,
		DefaultOpen:   p.DefaultOpen,
		OnOpenChange:  p.OnOpenChange,
	}, children...)
}

// SelectTrigger renders the shadcn v4 select trigger (h-9 rounded-md border-input shadow-xs).
func SelectTrigger(children ...*ui.Node) *ui.Node {
	return ui.Use(selectTriggerStyled, nodesProps{children: children})
}

func selectTriggerStyled(p nodesProps) *ui.Node {
	th := ui.UseTheme()
	return primitives.SelectTrigger(primitives.SelectTriggerProps{
		Render: func(ctx primitives.SelectContextValue, hovered, _ bool) *ui.Node {
			border := th.Input
			triggerBg := surfaceInput(th)
			if hovered {
				border = over(th.Ring, th.Input, 0.55)
				triggerBg = surfaceInputHover(th)
			}
			st := []ui.StyleOpt{
				ui.Row, ui.ItemsCenter, ui.JustifyBetween, ui.Gap(8), ui.Height(36),
				ui.PaddingXY(12, 0), ui.Radius(radiusMd(th)), ui.Border(1, border),
				ui.Bg(triggerBg), shadowXs(), ui.MinWidth(180),
			}
			kids := append([]*ui.Node{ui.Style(st...)}, p.children...)
			kids = append(kids, ui.Icon(ui.IconChevronDown, 16, ui.TextColor(th.MutedForeground)))
			return ui.Div(kids...)
		},
	})
}

// SelectValue displays the selected item's label or placeholder when empty.
func SelectValue(placeholder string) *ui.Node {
	return ui.Use(selectValueStyled, placeholder)
}

func selectValueStyled(placeholder string) *ui.Node {
	th := ui.UseTheme()
	ctx := primitives.UseSelect()
	label := ctx.Label
	col := th.Foreground
	if label == "" {
		label, col = placeholder, th.MutedForeground
	}
	return ui.Text(label, ui.FontSize(14), ui.TextColor(col))
}

// SelectContent renders the anchored dropdown list inside a Portal.
func SelectContent(children ...*ui.Node) *ui.Node {
	return ui.Use(selectContentStyled, nodesProps{children: children})
}

func selectContentStyled(p nodesProps) *ui.Node {
	th := ui.UseTheme()
	return primitives.SelectPortal(func(ctx primitives.SelectContextValue) *ui.Node {
		onClose := func() {
			if ctx.SetOpen != nil {
				ctx.SetOpen(false)
			}
		}
		content := append([]*ui.Node{ui.ArrowNav(ui.NavVertical)}, p.children...)
		return floatPanelBody(th, ctx.Anchor, onClose, max(ctx.Anchor.W, 180),
			[]ui.StyleOpt{ui.Column, ui.Padding(4)}, content...)
	})
}

type selectItemStyledProps struct {
	value string
	label string
}

// SelectItem renders a selectable shadcn v4 option row inside SelectContent.
func SelectItem(value, label string) *ui.Node {
	return ui.Use(selectItemStyled, selectItemStyledProps{value: value, label: label}).Key(value)
}

func selectItemStyled(p selectItemStyledProps) *ui.Node {
	ctx := primitives.UseSelect()
	selected := ctx.Value == p.value
	var attrs []*ui.Node
	if selected && ctx.OptionFocusRef != nil {
		attrs = append(attrs, ctx.OptionFocusRef)
	}
	return selectRow(p.label, selected, func() {
		if ctx.Select != nil {
			ctx.Select(p.value, p.label)
		}
	}, attrs...)
}

// ---- Select shorthand ----

type SelectOption struct {
	Label string
	Value string
}

type SelectProps struct {
	Value       string
	Options     []string
	Items       []SelectOption
	OnChange    func(string)
	Placeholder string
	Style       []ui.StyleOpt
}

type selectValueState struct {
	current, prop string
}

// Select 是下拉选择框：点击展开选项，选中后回填；支持自动聚焦选项、方向键上下切换、Enter/Space 选择及关闭后归还焦点。
func Select(p SelectProps) *ui.Node { return ui.Use(selectC, p) }

func selectC(p SelectProps) *ui.Node {
	th := ui.UseTheme()
	open, setOpen := ui.UseState(false)
	state := ui.UseRef(selectValueState{current: p.Value, prop: p.Value})
	if state.prop != p.Value {
		state.current, state.prop = p.Value, p.Value
	}
	value := state.current
	ref, rect := ui.UseMeasure()
	triggerFocusRef, focusTrigger := ui.UseFocus()
	optionFocusRef, focusOption := ui.UseFocus()
	wasOpen := ui.UseRef(false)
	ui.UseEscape(open, func() { setOpen(false) })
	ui.UseEffect(func() ui.Cleanup {
		if open {
			*wasOpen = true
			focusOption()
		} else if *wasOpen {
			*wasOpen = false
			focusTrigger()
		}
		return nil
	}, open)

	items := append([]SelectOption(nil), p.Items...)
	if len(items) == 0 {
		for _, option := range p.Options {
			items = append(items, SelectOption{Label: option, Value: option})
		}
	}
	label := value
	selectedIdx := 0
	for i, option := range items {
		if option.Value == value {
			label = option.Label
			selectedIdx = i
			break
		}
	}
	labelColor := th.Foreground
	if label == "" {
		label, labelColor = p.Placeholder, th.MutedForeground
	}

	hovered, _, ia := ui.UseInteraction()
	border := th.Input
	triggerBg := surfaceInput(th)
	if hovered {
		border = over(th.Ring, th.Input, 0.55)
		triggerBg = surfaceInputHover(th)
	}
	// shadcn v4: h-9 rounded-md border border-input bg-transparent dark:bg-input/30 px-3 text-sm shadow-xs。
	style := []ui.StyleOpt{ui.Row, ui.ItemsCenter, ui.JustifyBetween, ui.Gap(8), ui.Height(36),
		ui.PaddingXY(12, 0), ui.Radius(radiusMd(th)), ui.Border(1, border),
		ui.Bg(triggerBg), shadowXs(), ui.MinWidth(180)}
	style = append(style, p.Style...)
	trigger := ui.Div(ref, triggerFocusRef, ia,
		ui.Style(style...),
		ui.OnClick(func() { setOpen(!open) }),
		ui.Text(label, ui.FontSize(14), ui.TextColor(labelColor)),
		ui.Icon(ui.IconChevronDown, 16, ui.TextColor(th.MutedForeground)),
	)

	rows := make([]*ui.Node, 0, len(items))
	for i, option := range items {
		option := option
		var rowAttrs []*ui.Node
		if i == selectedIdx {
			rowAttrs = append(rowAttrs, optionFocusRef)
		}
		rows = append(rows, selectRow(option.Label, option.Value == value, func() {
			state.current = option.Value
			if p.OnChange != nil {
				p.OnChange(option.Value)
			}
			setOpen(false)
		}, rowAttrs...))
	}
	// 上下方向键在选项间移动焦点（ArrowNav 属性会落到浮层面板的 ScrollView 上）
	content := append([]*ui.Node{ui.ArrowNav(ui.NavVertical)}, rows...)

	return ui.Fragment(
		trigger,
		ui.If(open, floatPanel(th, rect, func() { setOpen(false) },
			rect.W, []ui.StyleOpt{ui.Column, ui.Padding(4)}, content...)),
	)
}

// selectRow 对应 shadcn v4 SelectItem：左侧文本 + 右侧勾选图标，悬停 bg-accent。
func selectRow(label string, selected bool, onClick func(), attrs ...*ui.Node) *ui.Node {
	return ui.Use(selectRowImpl, comboRowProps{label: label, selected: selected, onClick: onClick, attrs: attrs})
}

func selectRowImpl(p comboRowProps) *ui.Node {
	th := ui.UseTheme()
	hovered, _, ia := ui.UseInteraction()
	st := []ui.StyleOpt{ui.Row, ui.ItemsCenter, ui.JustifyBetween, ui.Gap(8), ui.PaddingXY(8, 6), ui.Radius(radiusSm(th))}
	if hovered {
		st = append(st, ui.Bg(th.Accent), ui.TextColor(th.AccentForeground))
	}
	nodes := append([]*ui.Node{ui.Style(st...), ui.OnClick(p.onClick), ia}, p.attrs...)
	nodes = append(nodes,
		ui.Text(p.label, ui.FontSize(14)),
		ui.Div(ui.Style(ui.Width(16), ui.ItemsCenter, ui.JustifyCenter),
			ui.If(p.selected, ui.Icon(ui.IconCheck, 14))),
	)
	return ui.Div(nodes...)
}

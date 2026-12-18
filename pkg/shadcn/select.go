package shadcn

import ui "github.com/sjm1327605995/tenon/pkg/ui"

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

	style := []ui.StyleOpt{ui.Row, ui.ItemsCenter, ui.JustifyBetween, ui.Gap(8), ui.Height(38),
		ui.PaddingXY(12, 0), ui.Radius(th.Radius), ui.Border(1, th.Input),
		ui.Bg(th.Background), ui.MinWidth(180)}
	style = append(style, p.Style...)
	trigger := ui.Div(ref, triggerFocusRef,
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
		rows = append(rows, comboRow(option.Label, option.Value == value, func() {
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

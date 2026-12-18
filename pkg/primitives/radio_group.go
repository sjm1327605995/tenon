package primitives

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// RadioOrientation controls arrow-key navigation direction inside RadioGroupRoot.
type RadioOrientation int

const (
	RadioVertical RadioOrientation = iota
	RadioHorizontal
)

// RadioGroupContextValue is shared between RadioGroupRoot and RadioGroupItem.
type RadioGroupContextValue struct {
	Value    string
	SetValue func(string)
	Disabled bool
}

var radioGroupContext = ui.CreateContext(RadioGroupContextValue{})

// UseRadioGroup reads the enclosing RadioGroupRoot state.
func UseRadioGroup() RadioGroupContextValue { return ui.UseContext(radioGroupContext) }

// RadioGroupRootProps configures a headless RadioGroup.
type RadioGroupRootProps struct {
	Value         string // non-empty => controlled
	DefaultValue  string
	OnValueChange func(string)
	Disabled      bool
	Orientation   RadioOrientation
	Style         []ui.StyleOpt
	children      []*ui.Node
}

// RadioGroupRoot manages selected value and arrow-key navigation across radio items.
func RadioGroupRoot(p RadioGroupRootProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(radioGroupRoot, p)
}

func radioGroupRoot(p RadioGroupRootProps) *ui.Node {
	val, setVal := UseControllableString(p.Value, p.DefaultValue, p.OnValueChange)
	dir := ui.NavVertical
	if p.Orientation == RadioHorizontal {
		dir = ui.NavHorizontal
	}
	nodes := make([]*ui.Node, 0, len(p.children)+2)
	if len(p.Style) > 0 {
		nodes = append(nodes, ui.Style(p.Style...))
	} else {
		nodes = append(nodes, ui.Style(ui.Column, ui.Gap(10)))
	}
	nodes = append(nodes, ui.ArrowNav(dir))
	nodes = append(nodes, p.children...)
	return radioGroupContext.Provider(RadioGroupContextValue{
		Value:    val,
		SetValue: setVal,
		Disabled: p.Disabled,
	}, ui.Div(nodes...))
}

// RadioGroupItemProps configures a headless radio item.
type RadioGroupItemProps struct {
	Value    string
	Disabled bool
	Render   func(selected, hovered, pressed bool) *ui.Node
}

// RadioGroupItem binds selection state, ARIA semantics and click selection to a radio item.
func RadioGroupItem(p RadioGroupItemProps) *ui.Node {
	return ui.Use(radioGroupItem, p)
}

func radioGroupItem(p RadioGroupItemProps) *ui.Node {
	ctx := UseRadioGroup()
	hovered, pressed, ia := ui.UseInteraction()
	disabled := ctx.Disabled || p.Disabled
	selected := ctx.Value == p.Value

	nodes := []*ui.Node{
		ui.Disabled(disabled),
		ui.Focusable(!disabled),
		ui.AccessibilityRoleOf(ui.AccessibilityRadioButton),
		ui.AccessibilitySelected(selected),
	}
	if !disabled {
		nodes = append(nodes, ui.OnClick(func() {
			if ctx.SetValue != nil {
				ctx.SetValue(p.Value)
			}
		}), ia)
	}
	if p.Render != nil {
		if body := p.Render(selected, hovered && !disabled, pressed && !disabled); body != nil {
			nodes = append(nodes, body)
		}
	}
	return ui.Div(nodes...)
}

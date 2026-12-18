package primitives

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// SelectContextValue is shared across SelectRoot, SelectTrigger, SelectPortal,
// and SelectItem.
type SelectContextValue struct {
	Value           string
	Label           string
	Open            bool
	Disabled        bool
	SetOpen         func(bool)
	Select          func(value, label string)
	RegisterLabel   func(value, label string)
	Anchor          ui.Rect
	AnchorRef       *ui.Node
	TriggerFocusRef *ui.Node
	OptionFocusRef  *ui.Node
}

var selectContext = ui.CreateContext(SelectContextValue{})

// UseSelect reads the enclosing SelectRoot state.
func UseSelect() SelectContextValue { return ui.UseContext(selectContext) }

// SelectRootProps configures a headless compound Select.
type SelectRootProps struct {
	Value         string // non-empty => controlled
	DefaultValue  string
	OnValueChange func(string)
	Open          *bool // nil => uncontrolled
	DefaultOpen   bool
	OnOpenChange  func(bool)
	Disabled      bool
	children      []*ui.Node
}

// SelectRoot manages selection state, dropdown open state, anchor measurement,
// Escape dismissal, and trigger/option focus management.
func SelectRoot(p SelectRootProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(selectRoot, p)
}

func selectRoot(p SelectRootProps) *ui.Node {
	value, setValue := UseControllableString(p.Value, p.DefaultValue, p.OnValueChange)
	open, setOpen := UseControllableBool(p.Open, p.DefaultOpen, p.OnOpenChange)
	labels := ui.UseRef(map[string]string{})
	anchorRef, anchorRect := ui.UseMeasure()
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

	label := value
	if mapped, ok := (*labels)[value]; ok && mapped != "" {
		label = mapped
	}

	ctx := SelectContextValue{
		Value:    value,
		Label:    label,
		Open:     open,
		Disabled: p.Disabled,
		SetOpen:  setOpen,
		Select: func(v, lbl string) {
			if lbl != "" {
				(*labels)[v] = lbl
			}
			setValue(v)
			setOpen(false)
		},
		RegisterLabel: func(v, lbl string) {
			if v != "" && lbl != "" {
				(*labels)[v] = lbl
			}
		},
		Anchor:          anchorRect,
		AnchorRef:       anchorRef,
		TriggerFocusRef: triggerFocusRef,
		OptionFocusRef:  optionFocusRef,
	}
	return selectContext.Provider(ctx, ui.Fragment(p.children...))
}

// SelectTriggerProps configures a headless Select trigger.
type SelectTriggerProps struct {
	Disabled bool
	Render   func(ctx SelectContextValue, hovered, pressed bool) *ui.Node
}

// SelectTrigger measures the trigger anchor, wires focus/click toggling, and
// delegates visual rendering to Render.
func SelectTrigger(p SelectTriggerProps) *ui.Node {
	return ui.Use(selectTrigger, p)
}

func selectTrigger(p SelectTriggerProps) *ui.Node {
	ctx := UseSelect()
	hovered, pressed, ia := ui.UseInteraction()
	disabled := ctx.Disabled || p.Disabled

	nodes := []*ui.Node{
		ui.Disabled(disabled),
		ui.Focusable(!disabled),
	}
	if ctx.AnchorRef != nil {
		nodes = append(nodes, ctx.AnchorRef)
	}
	if ctx.TriggerFocusRef != nil {
		nodes = append(nodes, ctx.TriggerFocusRef)
	}
	if !disabled {
		nodes = append(nodes, ui.OnClick(func() {
			if ctx.SetOpen != nil {
				ctx.SetOpen(!ctx.Open)
			}
		}), ia)
	}
	if p.Render != nil {
		if body := p.Render(ctx, hovered && !disabled, pressed && !disabled); body != nil {
			nodes = append(nodes, body)
		}
	}
	return ui.Div(nodes...)
}

type selectPortalProps struct {
	render func(SelectContextValue) *ui.Node
}

// SelectPortal mounts the dropdown overlay inside a Portal while open.
func SelectPortal(render func(ctx SelectContextValue) *ui.Node) *ui.Node {
	return ui.Use(selectPortal, selectPortalProps{render: render})
}

func selectPortal(p selectPortalProps) *ui.Node {
	ctx := UseSelect()
	if !ctx.Open || p.render == nil {
		return nil
	}
	body := p.render(ctx)
	if body == nil {
		return nil
	}
	return ui.Portal(body)
}

// SelectItemProps configures a headless Select option item.
type SelectItemProps struct {
	Value    string
	Label    string
	Disabled bool
	Render   func(selected, hovered, pressed bool) *ui.Node
}

// SelectItem binds selection state, option focus ref, and click selection for
// an option inside SelectPortal.
func SelectItem(p SelectItemProps) *ui.Node {
	return ui.Use(selectItem, p)
}

func selectItem(p SelectItemProps) *ui.Node {
	ctx := UseSelect()
	hovered, pressed, ia := ui.UseInteraction()
	if ctx.RegisterLabel != nil && p.Label != "" {
		ctx.RegisterLabel(p.Value, p.Label)
	}
	selected := ctx.Value == p.Value

	nodes := []*ui.Node{
		ui.Disabled(p.Disabled),
		ui.AccessibilityRoleOf(ui.AccessibilityRadioButton),
		ui.AccessibilitySelected(selected),
	}
	if selected && ctx.OptionFocusRef != nil {
		nodes = append(nodes, ctx.OptionFocusRef)
	}
	if !p.Disabled {
		nodes = append(nodes, ui.OnClick(func() {
			if ctx.Select != nil {
				ctx.Select(p.Value, p.Label)
			}
		}), ia)
	}
	if p.Render != nil {
		if body := p.Render(selected, hovered && !p.Disabled, pressed && !p.Disabled); body != nil {
			nodes = append(nodes, body)
		}
	}
	return ui.Div(nodes...)
}

package shadcn

import (
	"github.com/sjm1327605995/tenon/pkg/primitives"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

// ---- Checkbox ----

type CheckboxProps struct {
	Checked  bool
	OnChange func(bool)
	Disabled bool
}

func Checkbox(p CheckboxProps) *ui.Node { return ui.Use(checkbox, p) }

func checkbox(p CheckboxProps) *ui.Node {
	th := ui.UseTheme()
	hovered, _, ia := ui.UseInteraction()
	// shadcn v4: size-4 rounded-[4px] border border-input dark:bg-input/30 shadow-xs；checked bg/border-primary + vector check。
	border := th.Input
	bg := surfaceInput(th)
	if hovered && !p.Disabled && !p.Checked {
		border = over(th.Ring, th.Input, 0.55)
	}
	st := []ui.StyleOpt{ui.Width(16), ui.Height(16), ui.Radius(4), ui.ItemsCenter,
		ui.JustifyCenter, ui.Bg(bg), ui.Border(1, border), shadowXs()}
	if p.Checked {
		checkedBg := th.Primary
		if hovered && !p.Disabled {
			checkedBg = over(th.Primary, th.Background, 0.9)
		}
		st = append(st, ui.Bg(checkedBg), ui.Border(1, checkedBg))
	}
	if p.Disabled {
		st = append(st, ui.Opacity(0.5))
	}
	kids := []*ui.Node{
		ui.Style(st...), ui.Disabled(p.Disabled),
		ui.AccessibilityRoleOf(ui.AccessibilityCheckbox), ui.AccessibilitySelected(p.Checked),
	}
	if !p.Disabled {
		kids = append(kids, ui.OnClick(func() {
			if p.OnChange != nil {
				p.OnChange(!p.Checked)
			}
		}), ia)
	}
	if p.Checked {
		kids = append(kids, ui.Icon(ui.IconCheck, 12, ui.TextColor(th.PrimaryForeground)))
	}
	return ui.Div(kids...)
}

// ---- Switch ----

type SwitchProps struct {
	Checked  bool
	OnChange func(bool)
	Disabled bool
}

func Switch(p SwitchProps) *ui.Node { return ui.Use(switchC, p) }

func switchC(p SwitchProps) *ui.Node {
	th := ui.UseTheme()
	target := float32(0)
	if p.Checked {
		target = 1
	}
	// shadcn v4: track w-8 h-[1.15rem] rounded-full shadow-xs；thumb size-4 shadow-sm；unchecked bg-input / checked bg-primary。
	x := target
	offTrack := th.Input
	if isDark(th) {
		offTrack = over(th.Input, th.Foreground, 0.14)
	}
	st := []ui.StyleOpt{ui.Width(32), ui.Height(18), ui.Radius(radiusFull), ui.JustifyStart,
		ui.ItemsCenter, ui.Bg(ui.Mix(offTrack, th.Primary, x)), shadowXs()}
	if p.Disabled {
		st = append(st, ui.Opacity(0.5))
	}
	attrs := []*ui.Node{
		ui.Style(st...), ui.Disabled(p.Disabled),
		ui.AccessibilityRoleOf(ui.AccessibilitySwitch), ui.AccessibilitySelected(p.Checked),
	}
	if !p.Disabled {
		attrs = append(attrs, ui.OnClick(func() {
			if p.OnChange != nil {
				p.OnChange(!p.Checked)
			}
		}))
	}
	thumbBg := th.Background
	if isDark(th) && !p.Checked {
		thumbBg = th.Foreground
	}
	thumb := ui.Div(ui.Style(ui.Width(14), ui.Height(14), ui.Radius(radiusFull), ui.Bg(thumbBg),
		shadowSm(), ui.Absolute, ui.Top(2), ui.Left(2+x*14)))
	return ui.Div(append(attrs, thumb)...)
}

// ---- React-style Compound RadioGroup (built on pkg/primitives) ----

// RadioGroupRootProps configures a compound shadcn/ui RadioGroup (controlled or uncontrolled).
type RadioGroupRootProps struct {
	Value         string
	DefaultValue  string
	OnValueChange func(string)
	Disabled      bool
}

// RadioGroupRoot manages selection state and vertical arrow navigation for RadioGroupItem children.
func RadioGroupRoot(p RadioGroupRootProps, children ...*ui.Node) *ui.Node {
	return primitives.RadioGroupRoot(primitives.RadioGroupRootProps{
		Value:         p.Value,
		DefaultValue:  p.DefaultValue,
		OnValueChange: p.OnValueChange,
		Disabled:      p.Disabled,
		Style:         []ui.StyleOpt{ui.Column, ui.Gap(10)},
	}, children...)
}

type radioGroupItemStyledProps struct {
	value    string
	label    string
	disabled bool
}

// RadioGroupItem renders a single shadcn v4 radio button with optional label inside RadioGroupRoot.
func RadioGroupItem(value, label string) *ui.Node {
	return ui.Use(radioGroupItemStyled, radioGroupItemStyledProps{value: value, label: label}).Key(value)
}

func radioGroupItemStyled(p radioGroupItemStyledProps) *ui.Node {
	th := ui.UseTheme()
	return primitives.RadioGroupItem(primitives.RadioGroupItemProps{
		Value:    p.value,
		Disabled: p.disabled,
		Render: func(selected, hovered, _ bool) *ui.Node {
			border := th.Input
			var dot *ui.Node
			if selected {
				border = th.Primary
				dot = ui.Div(ui.Style(ui.Width(8), ui.Height(8), ui.Radius(radiusFull), ui.Bg(th.Primary)))
			} else if hovered {
				border = over(th.Ring, th.Input, 0.55)
			}
			kids := []*ui.Node{
				ui.Style(ui.Row, ui.Gap(8), ui.ItemsCenter),
				ui.Div(ui.Style(ui.Width(16), ui.Height(16), ui.Radius(radiusFull), ui.Bg(surfaceInput(th)),
					ui.Border(1, border), shadowXs(), ui.ItemsCenter, ui.JustifyCenter), dot),
			}
			if p.label != "" {
				kids = append(kids, ui.Text(p.label, ui.FontSize(14), ui.Medium, ui.TextColor(th.Foreground)))
			}
			return ui.Div(kids...)
		},
	})
}

// ---- RadioGroup shorthand ----

type RadioGroupProps struct {
	Value    string
	Options  []string
	OnChange func(string)
}

func RadioGroup(p RadioGroupProps) *ui.Node { return ui.Use(radioGroup, p) }

func radioGroup(p RadioGroupProps) *ui.Node {
	th := ui.UseTheme()
	kids := []*ui.Node{ui.Style(ui.Column, ui.Gap(10))}
	for _, opt := range p.Options {
		o := opt
		selected := opt == p.Value
		// shadcn v4: size-4 rounded-full border-input shadow-xs；selected border-primary + 内点 size-2 primary。
		border := th.Input
		var dot *ui.Node
		if selected {
			border = th.Primary
			dot = ui.Div(ui.Style(ui.Width(8), ui.Height(8), ui.Radius(radiusFull), ui.Bg(th.Primary)))
		}
		kids = append(kids, ui.Div(
			ui.Style(ui.Row, ui.Gap(8), ui.ItemsCenter),
			ui.AccessibilityRoleOf(ui.AccessibilityRadioButton), ui.AccessibilitySelected(selected),
			ui.OnClick(func() {
				if p.OnChange != nil {
					p.OnChange(o)
				}
			}),
			ui.Div(ui.Style(ui.Width(16), ui.Height(16), ui.Radius(radiusFull), ui.Bg(surfaceInput(th)),
				ui.Border(1, border), shadowXs(), ui.ItemsCenter, ui.JustifyCenter), dot),
			ui.Text(opt, ui.FontSize(14), ui.Medium, ui.TextColor(th.Foreground)),
		))
	}
	return ui.Div(kids...)
}

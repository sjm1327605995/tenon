package primitives

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// ToggleControlProps configures a headless boolean toggle primitive (Checkbox
// or Switch). Visual libraries supply Style / Render and inherit unified
// controlled/uncontrolled state, disabled blocking and ARIA semantics.
type ToggleControlProps struct {
	Checked        *bool // nil => uncontrolled
	DefaultChecked bool
	Disabled       bool
	OnChange       func(bool)
	Role           ui.AccessibilityRole
	Render         func(checked, hovered, pressed bool) *ui.Node
}

// ToggleControl renders a headless accessible boolean control.
func ToggleControl(p ToggleControlProps) *ui.Node {
	return ui.Use(toggleControl, p)
}

func toggleControl(p ToggleControlProps) *ui.Node {
	checked, setChecked := UseControllableBool(p.Checked, p.DefaultChecked, p.OnChange)
	hovered, pressed, ia := ui.UseInteraction()
	role := p.Role
	if role == 0 {
		role = ui.AccessibilityCheckbox
	}
	attrs := []*ui.Node{
		ui.Disabled(p.Disabled),
		ui.AccessibilityRoleOf(role),
		ui.AccessibilitySelected(checked),
	}
	if !p.Disabled {
		attrs = append(attrs, ui.OnClick(func() { setChecked(!checked) }), ia)
	}
	if p.Render != nil {
		if body := p.Render(checked, hovered && !p.Disabled, pressed && !p.Disabled); body != nil {
			attrs = append(attrs, body)
		}
	}
	return ui.Div(attrs...)
}

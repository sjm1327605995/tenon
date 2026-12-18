package primitives

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// UseCheckbox encapsulates accessible checkbox state, role, and click toggling.
func UseCheckbox(checked *bool, defaultChecked, disabled bool, onChange func(bool)) (bool, *ui.Node) {
	val, setVal := UseControllableBool(checked, defaultChecked, onChange)
	nodes := []*ui.Node{
		ui.Disabled(disabled),
		ui.AccessibilityRoleOf(ui.AccessibilityCheckbox),
		ui.AccessibilitySelected(val),
	}
	if !disabled {
		nodes = append(nodes, ui.OnClick(func() { setVal(!val) }))
	}
	return val, ui.Attrs(nodes...)
}

// UseSwitch encapsulates accessible switch state, role, and click toggling.
func UseSwitch(checked *bool, defaultChecked, disabled bool, onChange func(bool)) (bool, *ui.Node) {
	val, setVal := UseControllableBool(checked, defaultChecked, onChange)
	nodes := []*ui.Node{
		ui.Disabled(disabled),
		ui.AccessibilityRoleOf(ui.AccessibilitySwitch),
		ui.AccessibilitySelected(val),
	}
	if !disabled {
		nodes = append(nodes, ui.OnClick(func() { setVal(!val) }))
	}
	return val, ui.Attrs(nodes...)
}

// UseToggle encapsulates accessible toggle-button state, role, and click toggling.
func UseToggle(pressed *bool, defaultPressed, disabled bool, onChange func(bool)) (bool, *ui.Node) {
	val, setVal := UseControllableBool(pressed, defaultPressed, onChange)
	nodes := []*ui.Node{
		ui.Disabled(disabled),
		ui.AccessibilityRoleOf(ui.AccessibilityCheckbox),
		ui.AccessibilitySelected(val),
	}
	if !disabled {
		nodes = append(nodes, ui.OnClick(func() { setVal(!val) }))
	}
	return val, ui.Attrs(nodes...)
}

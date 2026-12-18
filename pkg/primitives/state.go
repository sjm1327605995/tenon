// Package primitives provides headless, unstyled, accessible UI behavior
// primitives (inspired by Radix UI / React Aria) for Tenon.
//
// Design-system packages such as pkg/shadcn, or future Material / Ant Design /
// custom game UI kits, compose these primitives with their own visual tokens
// and styling without duplicating state, keyboard navigation, focus trapping,
// or ARIA semantics.
package primitives

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// UseControllable merges controlled and uncontrolled component state (React
// useControllableState pattern). When controlled is true, value is the source
// of truth and setter invokes onChange without mutating internal state; when
// controlled is false, internal state starts from defaultValue and updates on
// setter calls while also notifying onChange.
func UseControllable[T comparable](value T, controlled bool, defaultValue T, onChange func(T)) (T, func(T)) {
	internal, setInternal := ui.UseState(defaultValue)
	current := internal
	if controlled {
		current = value
	}
	setValue := func(next T) {
		if !controlled && next != internal {
			setInternal(next)
		}
		if onChange != nil && next != current {
			onChange(next)
		}
	}
	return current, setValue
}

// UseControllableBool is a convenience wrapper for *bool controlled props.
// Passing nil for value puts the primitive in uncontrolled mode starting at
// defaultValue.
func UseControllableBool(value *bool, defaultValue bool, onChange func(bool)) (bool, func(bool)) {
	if value != nil {
		return UseControllable(*value, true, defaultValue, onChange)
	}
	return UseControllable(false, false, defaultValue, onChange)
}

// UseControllableString is a convenience wrapper for string controlled props.
// Passing a non-empty value puts the primitive in controlled mode; pass
// controlled=true explicitly via UseControllable if empty string is a valid
// controlled value.
func UseControllableString(value, defaultValue string, onChange func(string)) (string, func(string)) {
	return UseControllable(value, value != "", defaultValue, onChange)
}

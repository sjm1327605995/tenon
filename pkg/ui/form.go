package ui

import "maps"

// FormState manages multi-field string form values, touched flags, and
// validation errors created by UseForm.
type FormState struct {
	initial    map[string]string
	values     map[string]string
	touched    map[string]bool
	errors     map[string]string
	validators map[string]func(string) string
	commit     func()
}

type formHookData struct {
	initial map[string]string
	values  map[string]string
	touched map[string]bool
	errors  map[string]string
}

// UseForm manages string form fields, touched state, and per-field validation
// with a single hook call. Validators return an error message string, or ""
// when the field is valid.
func UseForm(initial map[string]string, validators map[string]func(string) string) *FormState {
	rev, setRev := UseState(0)
	dataRef := UseRef((*formHookData)(nil))
	if *dataRef == nil {
		initCopy := make(map[string]string, len(initial))
		maps.Copy(initCopy, initial)
		valCopy := make(map[string]string, len(initial))
		maps.Copy(valCopy, initial)
		*dataRef = &formHookData{
			initial: initCopy,
			values:  valCopy,
			touched: make(map[string]bool),
			errors:  make(map[string]string),
		}
	}
	d := *dataRef
	return &FormState{
		initial:    d.initial,
		values:     d.values,
		touched:    d.touched,
		errors:     d.errors,
		validators: validators,
		commit:     func() { setRev(rev + 1) },
	}
}

// Value returns the current value of field name.
func (f *FormState) Value(name string) string { return f.values[name] }

// Set updates field name and re-validates it if it has already been touched.
func (f *FormState) Set(name, value string) {
	if f.values[name] == value && f.touched[name] {
		return
	}
	f.values[name] = value
	if f.touched[name] {
		f.validateField(name)
	}
	f.commit()
}

// Touch marks field name as touched and validates it.
func (f *FormState) Touch(name string) {
	f.touched[name] = true
	f.validateField(name)
	f.commit()
}

// Touched reports whether field name has been blurred or validated.
func (f *FormState) Touched(name string) bool { return f.touched[name] }

// Error returns the current validation error message for field name.
func (f *FormState) Error(name string) string { return f.errors[name] }

// Dirty reports whether any field value differs from its initial value.
func (f *FormState) Dirty() bool {
	if len(f.values) != len(f.initial) {
		for k, v := range f.values {
			if f.initial[k] != v {
				return true
			}
		}
	}
	for k, v := range f.initial {
		if f.values[k] != v {
			return true
		}
	}
	return false
}

// Valid checks all validators against current values without mutating touched/errors.
func (f *FormState) Valid() bool {
	for name, fn := range f.validators {
		if fn != nil && fn(f.values[name]) != "" {
			return false
		}
	}
	return true
}

// Validate runs all validators, marks validated fields as touched, and reports
// whether all fields passed.
func (f *FormState) Validate() bool {
	ok := true
	for name := range f.validators {
		f.touched[name] = true
		if f.validateField(name) != "" {
			ok = false
		}
	}
	f.commit()
	return ok
}

// Submit validates all fields and, if valid, invokes fn with a snapshot of the values.
func (f *FormState) Submit(fn func(values map[string]string)) bool {
	if !f.Validate() {
		return false
	}
	if fn != nil {
		snap := make(map[string]string, len(f.values))
		maps.Copy(snap, f.values)
		fn(snap)
	}
	return true
}

// Reset restores initial values and clears all touched flags and errors.
func (f *FormState) Reset() {
	clear(f.values)
	maps.Copy(f.values, f.initial)
	clear(f.touched)
	clear(f.errors)
	f.commit()
}

// OnChange returns a field change callback suitable for InputProps.OnChange.
func (f *FormState) OnChange(name string) func(string) {
	return func(v string) { f.Set(name, v) }
}

// OnBlur returns a field blur callback suitable for InputProps.OnBlur.
func (f *FormState) OnBlur(name string) func() {
	return func() { f.Touch(name) }
}

func (f *FormState) validateField(name string) string {
	fn := f.validators[name]
	if fn == nil {
		delete(f.errors, name)
		return ""
	}
	msg := fn(f.values[name])
	if msg == "" {
		delete(f.errors, name)
	} else {
		f.errors[name] = msg
	}
	return msg
}

package ui

import (
	"testing"

	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
)

type keyboardCommandRecorder struct {
	commands []gioinput.Command
}

func (r *keyboardCommandRecorder) Execute(command gioinput.Command) {
	r.commands = append(r.commands, command)
}

func TestGioIMEActivatesBrowserTextInputOnFocus(t *testing.T) {
	state := &gioIMEState{}
	recorder := &keyboardCommandRecorder{}
	state.syncKeyboard(recorder, true)
	state.syncKeyboard(recorder, true)
	state.syncKeyboard(recorder, false)
	state.syncKeyboard(recorder, false)
	if len(recorder.commands) != 2 {
		t.Fatalf("keyboard command count=%d, want 2", len(recorder.commands))
	}
	if show := recorder.commands[0].(key.SoftKeyboardCmd).Show; !show {
		t.Fatal("focusing an input did not activate platform text input")
	}
	if show := recorder.commands[1].(key.SoftKeyboardCmd).Show; show {
		t.Fatal("clearing input focus did not deactivate platform text input")
	}
}

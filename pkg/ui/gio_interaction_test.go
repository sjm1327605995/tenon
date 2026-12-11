package ui

import (
	"testing"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
)

type scriptedInputSource struct {
	events []event.Event
}

func (s *scriptedInputSource) Event(...event.Filter) (event.Event, bool) {
	if len(s.events) == 0 {
		return nil, false
	}
	e := s.events[0]
	s.events = s.events[1:]
	return e, true
}

func TestGioPurePointerMoveDoesNotInvalidateStaticFrame(t *testing.T) {
	tag := new(int)
	input := &gioInput{tag: tag, clip: &gioClipboardState{tag: tag}}
	runtime := NewBackendRuntime(Button(Style(Width(100), Height(40)), Text("Static")), windowConfig{w: 100, h: 40}, input)
	defer runtime.Close()
	runtime.Frame(0)
	version := runtime.g.visualVersion
	input.resetFrame()
	visual := input.process(&scriptedInputSource{events: []event.Event{pointer.Event{
		Kind: pointer.Move, Position: f32.Pt(20, 20),
	}}})
	runtime.Frame(0)
	if visual || runtime.g.visualVersion != version {
		t.Fatal("pure pointer move invalidated a static frame")
	}

	input.resetFrame()
	visual = input.process(&scriptedInputSource{events: []event.Event{pointer.Event{
		Kind: pointer.Move, Position: f32.Pt(30, 20), Buttons: pointer.ButtonPrimary,
	}}})
	if !visual {
		t.Fatal("drag move was not treated as visual input")
	}
	input.resetFrame()
	if visual = input.process(&scriptedInputSource{events: []event.Event{pointer.Event{Kind: pointer.Cancel}}}); !visual {
		t.Fatal("pointer cancellation was not treated as visual input")
	}
}

func TestGioPureMoveStillRepaintsHoverChanges(t *testing.T) {
	comp := func(_ struct{}) *Node {
		hovered, setHovered := UseState(false)
		return Button(Style(Width(100), Height(40), StyleIf(hovered, Bg(Blue))), OnHover(setHovered), Text("Hover"))
	}
	tag := new(int)
	input := &gioInput{tag: tag, clip: &gioClipboardState{tag: tag}}
	runtime := NewBackendRuntime(Use(comp, struct{}{}), windowConfig{w: 100, h: 40}, input)
	defer runtime.Close()
	runtime.Frame(0)
	version := runtime.g.visualVersion
	input.resetFrame()
	if visual := input.process(&scriptedInputSource{events: []event.Event{pointer.Event{
		Kind: pointer.Move, Position: f32.Pt(20, 20),
	}}}); visual {
		t.Fatal("pure hover move was classified as a forced repaint")
	}
	runtime.Frame(0)
	if runtime.g.visualVersion <= version {
		t.Fatal("hover state change did not invalidate the frame")
	}
}

func TestGioPointerPressReachesRuntimeClick(t *testing.T) {
	clicked := false
	tag := new(int)
	input := &gioInput{tag: tag, clip: &gioClipboardState{tag: tag}}
	runtime := NewBackendRuntime(Button(Style(Width(100), Height(40)), OnClick(func() { clicked = true }), Text("Click")), windowConfig{w: 100, h: 40}, input)
	defer runtime.Close()
	runtime.Frame(0)
	input.resetFrame()
	source := &scriptedInputSource{events: []event.Event{pointer.Event{
		Kind: pointer.Press, Position: f32.Pt(20, 20), Buttons: pointer.ButtonPrimary,
	}}}
	input.process(source)
	runtime.Frame(0)
	if !clicked {
		t.Fatal("Gio pointer press did not reach the runtime click callback")
	}
}

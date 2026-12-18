package ui

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestUseAsyncLifecycleAndReload(t *testing.T) {
	var calls atomic.Int32
	var canceled atomic.Bool
	unblock := make(chan struct{})

	app := func(id int) *Node {
		res := UseAsync(func(ctx context.Context) (string, error) {
			n := calls.Add(1)
			if id == 99 {
				<-ctx.Done()
				canceled.Store(true)
				return "", ctx.Err()
			}
			if n == 1 {
				<-unblock
			}
			if id == 2 {
				return "", errors.New("boom")
			}
			return "ok-" + string(rune('0'+n)), nil
		}, id)
		status := res.Data
		if res.Loading {
			status = "loading"
		} else if res.Err != nil {
			status = "err:" + res.Err.Error()
		}
		return Div(Style(Column),
			Text(status),
			Button(OnClick(res.Reload), Text("Reload")),
		)
	}

	h := MountDefault(Use(app, 1))
	defer h.Close()

	if !h.Root().ByText("loading").Exists() {
		t.Fatal("expected initial loading state")
	}
	close(unblock)
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		h.Step(0)
		if h.Root().ByText("ok-1").Exists() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !h.Root().ByText("ok-1").Exists() {
		t.Fatalf("expected ok-1 after async completion, texts=%v", h.Root().Texts())
	}

	// Reload triggers a fresh execution.
	h.Root().ByText("Reload").Click()
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		h.Step(0)
		if h.Root().ByText("ok-2").Exists() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !h.Root().ByText("ok-2").Exists() {
		t.Fatalf("expected ok-2 after Reload, texts=%v", h.Root().Texts())
	}

	// Unmounting cancels in-flight context.
	hCancel := MountDefault(Use(app, 99))
	hCancel.Close()
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) && !canceled.Load() {
		time.Sleep(5 * time.Millisecond)
	}
	if !canceled.Load() {
		t.Fatal("expected UseAsync context to be canceled on unmount")
	}
}

func TestUseDebounceCoalescesUpdates(t *testing.T) {
	app := func(_ struct{}) *Node {
		q, setQ := UseState("a")
		deb := UseDebounce(q, 25*time.Millisecond)
		return Div(Style(Column),
			Text("deb:"+deb),
			Button(OnClick(func() { setQ(q + "x") }), Text("Add")),
		)
	}
	h := MountDefault(Use(app, struct{}{}))
	defer h.Close()

	if !h.Root().ByText("deb:a").Exists() {
		t.Fatal("expected initial debounced value deb:a")
	}
	h.Root().ByText("Add").Click()
	h.Root().ByText("Add").Click()
	// Immediately after rapid clicks, debounced value should still be "a".
	if !h.Root().ByText("deb:a").Exists() {
		t.Fatalf("debounced value updated too early: %v", h.Root().Texts())
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		h.Step(0)
		if h.Root().ByText("deb:axx").Exists() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !h.Root().ByText("deb:axx").Exists() {
		t.Fatalf("expected deb:axx after debounce delay, texts=%v", h.Root().Texts())
	}
}

func TestUseFormValidationSubmitAndReset(t *testing.T) {
	var submitted map[string]string
	app := func(_ struct{}) *Node {
		form := UseForm(
			map[string]string{"email": "", "name": "Tenon"},
			map[string]func(string) string{
				"email": func(v string) string {
					if !strings.Contains(v, "@") {
						return "invalid email"
					}
					return ""
				},
			},
		)
		return Div(Style(Column, Width(300), Height(200)),
			Input(Style(Width(200), Height(32)), Placeholder("Email"),
				Value(form.Value("email")), OnChange(form.OnChange("email")), OnBlur(form.OnBlur("email"))),
			If(form.Error("email") != "", Text("err:"+form.Error("email"))),
			If(form.Dirty(), Text("dirty")),
			Button(OnClick(func() { form.Submit(func(v map[string]string) { submitted = v }) }), Text("Submit")),
			Button(OnClick(form.Reset), Text("Reset")),
		)
	}
	h := Mount(Use(app, struct{}{}), 300, 200)
	defer h.Close()

	if h.Root().ByText("dirty").Exists() || h.Root().ByText("err:invalid email").Exists() {
		t.Fatal("form should start clean with no visible errors")
	}

	// Submitting invalid form shows error and blocks submit callback.
	h.Root().ByText("Submit").Click()
	if submitted != nil || !h.Root().ByText("err:invalid email").Exists() {
		t.Fatalf("expected validation failure on invalid submit, submitted=%v texts=%v", submitted, h.Root().Texts())
	}

	// Entering valid email clears error, marks dirty, and allows submit.
	h.Root().ByPlaceholder("Email").SetValue("dev@tenon.dev")
	if h.Root().ByText("err:invalid email").Exists() || !h.Root().ByText("dirty").Exists() {
		t.Fatalf("expected valid dirty state, texts=%v", h.Root().Texts())
	}
	h.Root().ByText("Submit").Click()
	if submitted == nil || submitted["email"] != "dev@tenon.dev" || submitted["name"] != "Tenon" {
		t.Fatalf("unexpected submitted values: %v", submitted)
	}

	// Reset restores initial state.
	h.Root().ByText("Reset").Click()
	if h.Root().ByText("dirty").Exists() || h.Root().ByPlaceholder("Email").Value() != "" {
		t.Fatalf("Reset did not restore initial values")
	}
}

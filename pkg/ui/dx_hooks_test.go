package ui

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestUseToggleFlipsAndSetsState(t *testing.T) {
	app := func(_ struct{}) *Node {
		open, toggle, setOpen := UseToggle(false)
		label := "closed"
		if open {
			label = "open"
		}
		return Div(Style(Column),
			Text(label),
			Button(OnClick(toggle), Text("Toggle")),
			Button(OnClick(func() { setOpen(false) }), Text("Close")),
		)
	}
	h := MountDefault(Use(app, struct{}{}))
	defer h.Close()

	if !h.Root().ByText("closed").Exists() {
		t.Fatal("expected initial closed state")
	}
	h.Root().ByText("Toggle").Click()
	if !h.Root().ByText("open").Exists() {
		t.Fatal("expected open after Toggle")
	}
	h.Root().ByText("Close").Click()
	if !h.Root().ByText("closed").Exists() {
		t.Fatal("expected closed after setOpen(false)")
	}
}

func TestUseAsyncLoadsReloadsAndCancelsOnUnmount(t *testing.T) {
	var runs atomic.Int32
	canceled := make(chan struct{}, 1)
	gate := make(chan struct{})

	app := func(block bool) *Node {
		res := UseAsync(func(ctx context.Context) (string, error) {
			n := runs.Add(1)
			if block {
				select {
				case <-ctx.Done():
					canceled <- struct{}{}
					return "", ctx.Err()
				case <-gate:
					return "done", nil
				}
			}
			if n == 2 {
				return "", errors.New("boom")
			}
			return "loaded", nil
		}, block)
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

	h := MountDefault(Use(app, false))
	defer h.Close()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		h.Step(16)
		if h.Root().ByText("loaded").Exists() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !h.Root().ByText("loaded").Exists() {
		t.Fatalf("expected loaded state, got texts=%v", h.Root().Texts())
	}

	// Reload triggers second run which returns an error.
	h.Root().ByText("Reload").Click()
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		h.Step(16)
		if h.Root().ByText("err:boom").Exists() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !h.Root().ByText("err:boom").Exists() {
		t.Fatalf("expected error state after reload, got texts=%v", h.Root().Texts())
	}

	// Unmounting cancels an in-flight async task.
	h2 := MountDefault(Use(app, true))
	time.Sleep(15 * time.Millisecond)
	h2.Close()
	select {
	case <-canceled:
	case <-time.After(time.Second):
		close(gate)
		t.Fatal("expected UseAsync context to be canceled on unmount")
	}
}

func TestUseDebounceDelaysAndSkipsIntermediateValues(t *testing.T) {
	app := func(_ struct{}) *Node {
		q, setQ := UseState("")
		debounced := UseDebounce(q, 35*time.Millisecond)
		return Div(Style(Column),
			Input(Style(Width(160), Height(32)), Value(q), OnChange(setQ)),
			Text("debounced:"+debounced),
		)
	}
	h := MountDefault(Use(app, struct{}{}))
	defer h.Close()

	in := h.Root().ByKind("input")
	in.SetValue("a")
	in.SetValue("ab")
	if !h.Root().ByText("debounced:").Exists() {
		t.Fatalf("debounced updated too early: texts=%v", h.Root().Texts())
	}

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		h.Step(16)
		if h.Root().ByText("debounced:ab").Exists() {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !h.Root().ByText("debounced:ab").Exists() {
		t.Fatalf("expected debounced:ab after delay, got texts=%v", h.Root().Texts())
	}
}

func TestUseFormValidationDirtyResetAndSubmit(t *testing.T) {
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
		dirtyText := "clean"
		if form.Dirty() {
			dirtyText = "dirty"
		}
		return Div(Style(Column),
			Input(Style(Width(180), Height(32)), Placeholder("email"), Value(form.Value("email")), OnChange(form.OnChange("email")), OnBlur(form.OnBlur("email"))),
			Text("err:"+form.Error("email")),
			Text("state:"+dirtyText),
			Button(OnClick(func() { form.Submit(func(v map[string]string) { submitted = v }) }), Text("Submit")),
			Button(OnClick(form.Reset), Text("Reset")),
		)
	}
	h := MountDefault(Use(app, struct{}{}))
	defer h.Close()

	// Submit with invalid email fails validation and shows error.
	h.Root().ByText("Submit").Click()
	if submitted != nil || !h.Root().ByText("err:invalid email").Exists() {
		t.Fatalf("expected validation failure, submitted=%v texts=%v", submitted, h.Root().Texts())
	}

	// Updating email clears error, marks dirty, and allows submit.
	h.Root().ByPlaceholder("email").SetValue("dev@tenon.dev")
	if !h.Root().ByText("err:").Exists() || !h.Root().ByText("state:dirty").Exists() {
		t.Fatalf("expected cleared error and dirty state, texts=%v", h.Root().Texts())
	}
	h.Root().ByText("Submit").Click()
	if submitted == nil || submitted["email"] != "dev@tenon.dev" || submitted["name"] != "Tenon" {
		t.Fatalf("unexpected submitted payload: %+v", submitted)
	}

	// Reset restores initial state and clean flag.
	h.Root().ByText("Reset").Click()
	if !h.Root().ByText("state:clean").Exists() || h.Root().ByPlaceholder("email").Value() != "" {
		t.Fatalf("reset did not restore initial values, texts=%v", h.Root().Texts())
	}
}

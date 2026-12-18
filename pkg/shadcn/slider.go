package shadcn

import (
	"math"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

// ---- Slider ----

type SliderProps struct {
	Value, Min, Max float32
	Step            float32
	OnChange        func(float32)
}

func Slider(p SliderProps) *ui.Node { return ui.Use(slider, p) }

func sliderStep(step, span float32) float32 {
	if step > 0 {
		return step
	}
	if span >= 1 {
		return 1
	}
	return span / 100
}

func snapSliderValue(v, lo, hi, step float32) float32 {
	v = clampf(v, lo, hi)
	if step > 0 {
		steps := float32(math.Round(float64((v - lo) / step)))
		v = clampf(lo+steps*step, lo, hi)
	}
	return v
}

func slider(p SliderProps) *ui.Node {
	th := ui.UseTheme()
	w := float32(220)
	span := p.Max - p.Min
	if span <= 0 {
		span = 1
	}
	step := sliderStep(p.Step, span)
	fill := clampf((p.Value-p.Min)/span, 0, 1) * w
	emit := func(next float32) {
		if p.OnChange == nil {
			return
		}
		snapped := snapSliderValue(next, p.Min, p.Max, step)
		if snapped != p.Value {
			p.OnChange(snapped)
		}
	}
	return ui.Div(
		ui.Style(ui.Width(w), ui.Height(20), ui.JustifyStart, ui.ItemsCenter),
		ui.Focusable(true),
		ui.OnPointerDown(func(x, _ float32) {
			emit(p.Min + clampf(x/w, 0, 1)*span)
		}),
		ui.OnKeyDown(func(k ui.InputKey) bool {
			switch k {
			case ui.KeyLeft, ui.KeyDown:
				emit(p.Value - step)
				return true
			case ui.KeyRight, ui.KeyUp:
				emit(p.Value + step)
				return true
			case ui.KeyHome:
				emit(p.Min)
				return true
			case ui.KeyEnd:
				emit(p.Max)
				return true
			default:
				return false
			}
		}),
		ui.Div(ui.Style(ui.Width(w), ui.Height(6), ui.Radius(3), ui.Bg(th.Muted), ui.Absolute, ui.Top(7))),
		ui.Div(ui.Style(ui.Width(fill), ui.Height(6), ui.Radius(3), ui.Bg(th.Primary), ui.Absolute, ui.Top(7))),
		ui.Div(
			ui.Style(ui.Width(18), ui.Height(18), ui.Radius(9), ui.Bg(th.Background),
				ui.Border(1.5, th.Primary), shadowSm(), ui.Absolute, ui.Top(1), ui.Left(fill-9)),
			ui.OnDrag(func(dx, _ float32) {
				if p.OnChange != nil {
					p.OnChange(clampf(p.Value+dx/w*span, p.Min, p.Max))
				}
			}),
		),
	)
}

// ---- Progress ----

func Progress(value float32) *ui.Node { return ui.Use(progress, value) }

func progress(value float32) *ui.Node {
	th := ui.UseTheme()
	value = clampf(value, 0, 1)
	w := float32(240)
	// shadcn v4: h-2 rounded-full bg-primary/20 + bg-primary indicator。
	return ui.Div(
		ui.Style(ui.Width(w), ui.Height(8), ui.Radius(radiusFull), ui.Bg(over(th.Primary, th.Background, 0.2)), ui.Clip),
		ui.Div(ui.Style(ui.Width(w*value), ui.Height(8), ui.Radius(radiusFull), ui.Bg(th.Primary))),
	)
}

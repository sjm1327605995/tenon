package shadcn

import ui "github.com/sjm1327605995/tenon/pkg/ui"

type InputOTPProps struct {
	Length   int // 位数（默认 6）
	Value    string
	Disabled bool
	OnChange func(string)
}

// InputOTP 是分段一次性验证码输入：N 个格子显示数字，透明输入层捕获键入，
// 当前格高亮。仅接受数字，超长截断。
func InputOTP(p InputOTPProps) *ui.Node { return ui.Use(inputOTP, p) }

func inputOTP(p InputOTPProps) *ui.Node {
	th := ui.UseTheme()
	n := p.Length
	if n <= 0 {
		n = 6
	}
	val := digitsOnly(p.Value)
	if len(val) > n {
		val = val[:n]
	}
	active := len(val) // 下一个待输入的格

	const slotW, slotH, slotGap = float32(40), float32(46), float32(6)
	rowW := float32(n)*slotW + float32(n-1)*slotGap

	rowStyle := []ui.StyleOpt{ui.Row, ui.Gap(slotGap), ui.Width(rowW), ui.Height(slotH)}
	if p.Disabled {
		rowStyle = append(rowStyle, ui.Opacity(0.5))
	}
	slots := []*ui.Node{ui.Style(rowStyle...)}
	for i := 0; i < n; i++ {
		st := []ui.StyleOpt{ui.Width(slotW), ui.Height(slotH), ui.ItemsCenter, ui.JustifyCenter,
			ui.Radius(radiusMd(th)), ui.Bg(th.Background), ui.Border(1, th.Input)}
		isActive := !p.Disabled && i == active && active < n
		if isActive {
			st = append(st, ui.Border(2, th.Ring)) // 当前格高亮
		}
		var content *ui.Node
		if i < len(val) {
			content = ui.Text(string(val[i]), ui.FontSize(18), ui.Medium, ui.TextColor(th.Foreground))
		} else if isActive {
			content = ui.Div(ui.Style(ui.Width(1.5), ui.Height(20), ui.Bg(th.Foreground)))
		}
		if content != nil {
			slots = append(slots, ui.Div(ui.Style(st...), content))
		} else {
			slots = append(slots, ui.Div(ui.Style(st...)))
		}
	}

	// 透明输入覆盖层：与格子行同尺寸精确对齐，捕获键入、点击聚焦，文字/光标全透明（显示交给格子）
	overlay := ui.Input(
		ui.Style(ui.Absolute, ui.Left(0), ui.Top(0), ui.Width(rowW), ui.Height(slotH),
			ui.Bg(ui.Color{}), ui.TextColor(ui.Color{})),
		ui.Value(val),
		ui.Disabled(p.Disabled),
		ui.OnChange(func(v string) {
			if p.Disabled {
				return
			}
			out := digitsOnly(v)
			if len(out) > n {
				out = out[:n]
			}
			if p.OnChange != nil {
				p.OnChange(out)
			}
		}),
	)
	return ui.Div(append(slots, overlay)...)
}

func digitsOnly(s string) string {
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b = append(b, s[i])
		}
	}
	return string(b)
}

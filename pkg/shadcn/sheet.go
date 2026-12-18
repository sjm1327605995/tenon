package shadcn

import (
	"github.com/sjm1327605995/tenon/pkg/primitives"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

type SheetSide int

const (
	SheetRight SheetSide = iota
	SheetLeft
)

// ---- React-style Compound Sheet (built on pkg/primitives) ----

type sheetConfig struct {
	side  SheetSide
	width float32
}

var sheetConfigContext = ui.CreateContext(sheetConfig{side: SheetRight, width: 360})

// SheetRootProps configures a compound shadcn/ui Sheet (controlled or uncontrolled).
type SheetRootProps struct {
	Open         *bool
	DefaultOpen  bool
	OnOpenChange func(bool)
	Side         SheetSide
	Width        float32
}

// SheetRoot manages sheet open state, Escape dismissal and slide transition.
func SheetRoot(p SheetRootProps, children ...*ui.Node) *ui.Node {
	cfg := sheetConfig{side: p.Side, width: p.Width}
	return sheetConfigContext.Provider(cfg,
		primitives.DialogRoot(primitives.DialogRootProps{
			Open:         p.Open,
			DefaultOpen:  p.DefaultOpen,
			OnOpenChange: p.OnOpenChange,
			DurationMs:   220,
		}, children...),
	)
}

// SheetTrigger opens the enclosing SheetRoot when clicked.
func SheetTrigger(children ...*ui.Node) *ui.Node { return primitives.DialogTrigger(children...) }

// SheetClose closes the enclosing SheetRoot when clicked.
func SheetClose(children ...*ui.Node) *ui.Node { return primitives.DialogClose(children...) }

// SheetContent renders the sliding shadcn v4 sheet surface inside a focus-trapped Portal.
func SheetContent(children ...*ui.Node) *ui.Node {
	return ui.Use(sheetContentStyled, nodesProps{children: children})
}

func sheetContentStyled(p nodesProps) *ui.Node {
	th := ui.UseTheme()
	cfg := ui.UseContext(sheetConfigContext)
	return primitives.DialogPortal(func(ctx primitives.DialogContextValue) *ui.Node {
		onClose := func() {
			if ctx.SetOpen != nil {
				ctx.SetOpen(false)
			}
		}
		return sheetSurface(th, cfg.side, cfg.width, ctx.Progress, onClose, p.children...)
	})
}

// ---- Sheet shorthand ----

type SheetProps struct {
	Open     bool
	OnClose  func()
	Side     SheetSide
	Width    float32
	children []*ui.Node
}

// Sheet 是从屏幕边缘滑入的抽屉面板。
func Sheet(p SheetProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(sheet, p)
}

func sheet(p SheetProps) *ui.Node {
	th := ui.UseTheme()
	mounted, prog := ui.UseTransition(p.Open, 220)
	ui.UseEscape(p.Open, func() {
		if p.OnClose != nil {
			p.OnClose()
		}
	})
	if !mounted {
		return nil
	}
	return ui.Portal(
		ui.TrapFocus(), // 模态：键盘焦点限制在抽屉内
		sheetSurface(th, p.Side, p.Width, prog, p.OnClose, p.children...),
	)
}

func sheetSurface(th ui.Theme, side SheetSide, width, prog float32, onClose func(), children ...*ui.Node) *ui.Node {
	w := width
	if w <= 0 {
		w = 360
	}
	if vp := ui.Viewport(); vp.W > 0 && w > vp.W {
		w = vp.W
	}
	tx := (1 - prog) * w
	justify := ui.JustifyEnd
	if side == SheetLeft {
		justify = ui.JustifyStart
		tx = -tx
	}

	panel := []ui.StyleOpt{
		ui.Width(w), ui.Column, ui.Gap(16), ui.Padding(24), ui.TranslateXY(tx, 0),
		ui.Bg(th.Background), ui.TextColor(th.Foreground), ui.Border(1, th.Border), shadowLg(),
	}
	panelKids := append([]*ui.Node{ui.Style(panel...), ui.OnClick(func() {})}, children...)
	if onClose != nil {
		panelKids = append(panelKids, dialogCloseButton(th, onClose))
	}

	return ui.Div(
		ui.Style(ui.Grow(1), ui.Row, justify, ui.Bg(ui.Color{R: 0, G: 0, B: 0, A: uint8(128 * prog)})),
		ui.OnClick(func() {
			if onClose != nil {
				onClose()
			}
		}),
		ui.Div(panelKids...),
	)
}

// SheetHeader / SheetFooter 对应 shadcn v4 抽屉头尾。
func SheetHeader(children ...*ui.Node) *ui.Node {
	return ui.Div(append([]*ui.Node{ui.Style(ui.Column, ui.Gap(6))}, children...)...)
}

func SheetFooter(children ...*ui.Node) *ui.Node {
	return ui.Div(append([]*ui.Node{ui.Style(ui.Row, ui.JustifyEnd, ui.ItemsCenter, ui.Gap(8))}, children...)...)
}

// SheetTitle / SheetDescription 便捷文本。
func SheetTitle(text string) *ui.Node { return ui.Text(text, ui.FontSize(18), ui.Semibold) }

func SheetDescription(text string) *ui.Node { return ui.Use(mutedText, text) }

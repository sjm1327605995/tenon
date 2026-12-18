package shadcn

import (
	"github.com/sjm1327605995/tenon/pkg/primitives"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

// ---- React-style Compound Drawer (built on pkg/primitives) ----

var drawerHeightContext = ui.CreateContext(float32(320))

// DrawerRootProps configures a compound shadcn/ui Drawer (controlled or uncontrolled).
type DrawerRootProps struct {
	Open         *bool
	DefaultOpen  bool
	OnOpenChange func(bool)
	Height       float32
}

// DrawerRoot manages drawer open state, Escape dismissal and bottom-sheet transition.
func DrawerRoot(p DrawerRootProps, children ...*ui.Node) *ui.Node {
	return drawerHeightContext.Provider(p.Height,
		primitives.DialogRoot(primitives.DialogRootProps{
			Open:         p.Open,
			DefaultOpen:  p.DefaultOpen,
			OnOpenChange: p.OnOpenChange,
			DurationMs:   240,
		}, children...),
	)
}

// DrawerTrigger opens the enclosing DrawerRoot when clicked.
func DrawerTrigger(children ...*ui.Node) *ui.Node { return primitives.DialogTrigger(children...) }

// DrawerClose closes the enclosing DrawerRoot when clicked.
func DrawerClose(children ...*ui.Node) *ui.Node { return primitives.DialogClose(children...) }

// DrawerContent renders the bottom-sliding drawer surface inside a focus-trapped Portal.
func DrawerContent(children ...*ui.Node) *ui.Node {
	return ui.Use(drawerContentStyled, nodesProps{children: children})
}

func drawerContentStyled(p nodesProps) *ui.Node {
	th := ui.UseTheme()
	height := ui.UseContext(drawerHeightContext)
	return primitives.DialogPortal(func(ctx primitives.DialogContextValue) *ui.Node {
		onClose := func() {
			if ctx.SetOpen != nil {
				ctx.SetOpen(false)
			}
		}
		return drawerSurface(th, height, ctx.Progress, onClose, p.children...)
	})
}

// DrawerHeader / DrawerFooter / DrawerTitle / DrawerDescription 对应 shadcn/vaul 结构部件。
func DrawerHeader(children ...*ui.Node) *ui.Node {
	return ui.Div(append([]*ui.Node{ui.Style(ui.Column, ui.Gap(6))}, children...)...)
}

func DrawerFooter(children ...*ui.Node) *ui.Node {
	return ui.Div(append([]*ui.Node{ui.Style(ui.Row, ui.JustifyEnd, ui.ItemsCenter, ui.Gap(8))}, children...)...)
}

func DrawerTitle(text string) *ui.Node { return ui.Text(text, ui.FontSize(18), ui.Semibold) }

func DrawerDescription(text string) *ui.Node { return ui.Use(mutedText, text) }

// ---- Drawer shorthand ----

type DrawerProps struct {
	Open     bool
	OnClose  func()
	Height   float32 // 抽屉高度（默认 320）
	children []*ui.Node
}

// Drawer 是从底部滑入的抽屉（vaul 风格）：顶部有抓手，点遮罩/Esc 关闭。
func Drawer(p DrawerProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(drawer, p)
}

func drawer(p DrawerProps) *ui.Node {
	th := ui.UseTheme()
	mounted, prog := ui.UseTransition(p.Open, 240)
	ui.UseEscape(p.Open, func() {
		if p.OnClose != nil {
			p.OnClose()
		}
	})
	if !mounted {
		return nil
	}
	return ui.Portal(
		ui.TrapFocus(),
		drawerSurface(th, p.Height, prog, p.OnClose, p.children...),
	)
}

func drawerSurface(th ui.Theme, height, prog float32, onClose func(), children ...*ui.Node) *ui.Node {
	h := height
	if h <= 0 {
		h = 320
	}
	if vp := ui.Viewport(); vp.H > 0 && h > vp.H {
		h = vp.H
	}
	ty := (1 - prog) * h // 从底部滑上来

	// shadcn v4 / vaul: w-[100px] h-2 rounded-full bg-muted。
	handle := ui.Div(ui.Style(ui.Row, ui.JustifyCenter, ui.PaddingXY(0, 8)),
		ui.Div(ui.Style(ui.Width(100), ui.Height(8), ui.Radius(radiusFull), ui.Bg(th.Muted))))

	panel := []ui.StyleOpt{
		ui.WidthPct(100), ui.Height(h), ui.Column, ui.Gap(12), ui.PaddingXY(24, 12),
		ui.TranslateXY(0, ty), ui.Bg(th.Background), ui.TextColor(th.Foreground),
		ui.Border(1, th.Border), ui.Radius(radiusXl(th)), shadowLg(),
	}
	content := append([]*ui.Node{ui.Style(panel...), ui.OnClick(func() {}), handle}, children...)

	return ui.Div(
		ui.Style(ui.Grow(1), ui.Column, ui.JustifyEnd, ui.Bg(ui.Color{A: uint8(140 * prog)})),
		ui.OnClick(func() {
			if onClose != nil {
				onClose()
			}
		}),
		ui.Div(content...),
	)
}

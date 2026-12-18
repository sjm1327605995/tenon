package shadcn

import (
	"github.com/sjm1327605995/tenon/pkg/primitives"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

type DialogProps struct {
	Open     bool
	OnClose  func()
	children []*ui.Node
}

// Dialog 是模态对话框：Open 为真时通过 Portal 渲染，带进出场动画；点击遮罩或右上角 X 关闭。
func Dialog(p DialogProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(dialog, p)
}

func dialogCloseButton(th ui.Theme, onClose func()) *ui.Node {
	return ui.Use(dialogCloseBtnImpl, dialogCloseBtnProps{th: th, onClose: onClose})
}

type dialogCloseBtnProps struct {
	th      ui.Theme
	onClose func()
}

func dialogCloseBtnImpl(p dialogCloseBtnProps) *ui.Node {
	hovered, _, ia := ui.UseInteraction()
	fg := p.th.MutedForeground
	st := []ui.StyleOpt{
		ui.Absolute, ui.Top(14), ui.Right(14),
		ui.Width(28), ui.Height(28), ui.Radius(radiusSm(p.th)),
		ui.ItemsCenter, ui.JustifyCenter,
	}
	if hovered {
		st = append(st, ui.Bg(p.th.Accent))
		fg = p.th.Foreground
	}
	return ui.Button(
		ui.Style(st...),
		ui.AccessibilityLabel("Close"),
		ui.OnClick(func() {
			if p.onClose != nil {
				p.onClose()
			}
		}), ia,
		ui.Icon(ui.IconX, 16, ui.TextColor(fg)),
	)
}

func dialog(p DialogProps) *ui.Node {
	th := ui.UseTheme()
	mounted, prog := ui.UseTransition(p.Open, 180)
	ui.UseEscape(p.Open, func() {
		if p.OnClose != nil {
			p.OnClose()
		}
	})
	if !mounted {
		return nil
	}
	card := []*ui.Node{
		ui.Style(ui.Column, ui.Gap(16), ui.Padding(24), ui.MinWidth(380), ui.MaxWidth(512),
			ui.Bg(th.Background), ui.TextColor(th.Foreground), ui.Border(1, th.Border),
			ui.Radius(radiusLg(th)), shadowLg(), ui.Scale(0.95+0.05*prog)),
		ui.OnClick(func() {}), // 吞掉点击，避免冒泡关闭
	}
	card = append(card, p.children...)
	if p.OnClose != nil {
		card = append(card, dialogCloseButton(th, p.OnClose))
	}
	return ui.Portal(
		ui.TrapFocus(), // 模态：键盘焦点限制在对话框内
		ui.Div(
			ui.Style(ui.Grow(1), ui.ItemsCenter, ui.JustifyCenter,
				ui.Bg(ui.Color{R: 0, G: 0, B: 0, A: 128}), ui.Opacity(prog)),
			ui.OnClick(func() {
				if p.OnClose != nil {
					p.OnClose()
				}
			}),
			ui.Div(card...),
		),
	)
}

// DialogHeader / DialogFooter 对应 shadcn v4 标准对话框头尾布局。
func DialogHeader(children ...*ui.Node) *ui.Node {
	return ui.Div(append([]*ui.Node{ui.Style(ui.Column, ui.Gap(6))}, children...)...)
}

func DialogFooter(children ...*ui.Node) *ui.Node {
	return ui.Div(append([]*ui.Node{ui.Style(ui.Row, ui.JustifyEnd, ui.ItemsCenter, ui.Gap(8))}, children...)...)
}

// DialogTitle / DialogDescription 便捷文本。
func DialogTitle(text string) *ui.Node { return ui.Text(text, ui.FontSize(18), ui.Semibold) }

func DialogDescription(text string) *ui.Node { return ui.Use(mutedText, text) }

// ---- React-style Compound Dialog (powered by pkg/primitives) ----

// DialogRootProps configures a React-style compound Dialog.
type DialogRootProps struct {
	Open         *bool // nil => uncontrolled
	DefaultOpen  bool
	OnOpenChange func(bool)
}

// DialogRoot manages open/close state for DialogTrigger, DialogContent and DialogClose.
func DialogRoot(p DialogRootProps, children ...*ui.Node) *ui.Node {
	return primitives.DialogRoot(primitives.DialogRootProps{
		Open:         p.Open,
		DefaultOpen:  p.DefaultOpen,
		OnOpenChange: p.OnOpenChange,
	}, children...)
}

// DialogTrigger opens the enclosing DialogRoot when clicked.
func DialogTrigger(children ...*ui.Node) *ui.Node { return primitives.DialogTrigger(children...) }

// DialogClose closes the enclosing DialogRoot when clicked.
func DialogClose(children ...*ui.Node) *ui.Node { return primitives.DialogClose(children...) }

// DialogContent renders the shadcn-styled modal card inside a focus-trapped Portal.
func DialogContent(children ...*ui.Node) *ui.Node {
	return ui.Use(dialogContentC, nodesProps{children: children})
}

func dialogContentC(p nodesProps) *ui.Node {
	th := ui.UseTheme()
	return primitives.DialogPortal(func(ctx primitives.DialogContextValue) *ui.Node {
		closeFn := func() {
			if ctx.SetOpen != nil {
				ctx.SetOpen(false)
			}
		}
		card := []*ui.Node{
			ui.Style(ui.Column, ui.Gap(16), ui.Padding(24), ui.MinWidth(380), ui.MaxWidth(512),
				ui.Bg(th.Background), ui.TextColor(th.Foreground), ui.Border(1, th.Border),
				ui.Radius(radiusLg(th)), shadowLg(), ui.Scale(0.95+0.05*ctx.Progress)),
			ui.OnClick(func() {}),
		}
		card = append(card, p.children...)
		card = append(card, dialogCloseButton(th, closeFn))
		return ui.Div(
			ui.Style(ui.Grow(1), ui.ItemsCenter, ui.JustifyCenter,
				ui.Bg(ui.Color{R: 0, G: 0, B: 0, A: 128}), ui.Opacity(ctx.Progress)),
			ui.OnClick(closeFn),
			ui.Div(card...),
		)
	})
}

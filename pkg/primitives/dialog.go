package primitives

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// DialogContextValue is shared across DialogRoot, DialogTrigger, DialogPortal
// and DialogClose.
type DialogContextValue struct {
	Open     bool
	SetOpen  func(bool)
	Mounted  bool
	Progress float32
}

var dialogContext = ui.CreateContext(DialogContextValue{})

// UseDialog reads the enclosing DialogRoot state.
func UseDialog() DialogContextValue { return ui.UseContext(dialogContext) }

// DialogRootProps configures a headless modal dialog.
type DialogRootProps struct {
	Open         *bool // nil => uncontrolled
	DefaultOpen  bool
	OnOpenChange func(bool)
	DurationMs   float32 // enter/exit transition duration (default 180ms)
	children     []*ui.Node
}

// DialogRoot manages open state, Escape dismissal and mount transition.
func DialogRoot(p DialogRootProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(dialogRoot, p)
}

func dialogRoot(p DialogRootProps) *ui.Node {
	open, setOpen := UseControllableBool(p.Open, p.DefaultOpen, p.OnOpenChange)
	dur := p.DurationMs
	if dur <= 0 {
		dur = 180
	}
	mounted, progress := ui.UseTransition(open, dur)
	ui.UseEscape(open, func() { setOpen(false) })
	ctx := DialogContextValue{
		Open:     open,
		SetOpen:  setOpen,
		Mounted:  mounted,
		Progress: progress,
	}
	return dialogContext.Provider(ctx, ui.Fragment(p.children...))
}

// DialogTrigger wraps children so clicking them opens the enclosing dialog.
func DialogTrigger(children ...*ui.Node) *ui.Node {
	return ui.Use(dialogTrigger, dialogChildrenProps{children: children})
}

type dialogChildrenProps struct {
	children []*ui.Node
}

func dialogTrigger(p dialogChildrenProps) *ui.Node {
	ctx := UseDialog()
	nodes := append([]*ui.Node{
		ui.OnClick(func() {
			if ctx.SetOpen != nil {
				ctx.SetOpen(true)
			}
		}),
	}, p.children...)
	return ui.Div(nodes...)
}

// DialogClose wraps children so clicking them closes the enclosing dialog.
func DialogClose(children ...*ui.Node) *ui.Node {
	return ui.Use(dialogClose, dialogChildrenProps{children: children})
}

func dialogClose(p dialogChildrenProps) *ui.Node {
	ctx := UseDialog()
	nodes := append([]*ui.Node{
		ui.OnClick(func() {
			if ctx.SetOpen != nil {
				ctx.SetOpen(false)
			}
		}),
	}, p.children...)
	return ui.Div(nodes...)
}

// DialogPortal renders its children inside a focus-trapped Portal while the
// enclosing dialog is mounted.
func DialogPortal(render func(ctx DialogContextValue) *ui.Node) *ui.Node {
	return ui.Use(dialogPortal, dialogPortalProps{render: render})
}

type dialogPortalProps struct {
	render func(DialogContextValue) *ui.Node
}

func dialogPortal(p dialogPortalProps) *ui.Node {
	ctx := UseDialog()
	if !ctx.Mounted || p.render == nil {
		return nil
	}
	body := p.render(ctx)
	if body == nil {
		return nil
	}
	return ui.Portal(ui.TrapFocus(), body)
}

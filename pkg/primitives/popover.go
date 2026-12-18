package primitives

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// PopoverContextValue is shared across PopoverRoot, PopoverTrigger,
// PopoverPortal, and PopoverClose.
type PopoverContextValue struct {
	Open            bool
	SetOpen         func(bool)
	Anchor          ui.Rect
	AnchorRef       *ui.Node
	TriggerFocusRef *ui.Node
}

var popoverContext = ui.CreateContext(PopoverContextValue{})

// UsePopover reads the enclosing PopoverRoot state.
func UsePopover() PopoverContextValue { return ui.UseContext(popoverContext) }

// PopoverRootProps configures a headless anchored popover.
type PopoverRootProps struct {
	Open         *bool // nil => uncontrolled
	DefaultOpen  bool
	OnOpenChange func(bool)
	children     []*ui.Node
}

// PopoverRoot manages open state, anchor measurement, Escape dismissal, and
// trigger focus restoration when the popover closes.
func PopoverRoot(p PopoverRootProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(popoverRoot, p)
}

func popoverRoot(p PopoverRootProps) *ui.Node {
	open, setOpen := UseControllableBool(p.Open, p.DefaultOpen, p.OnOpenChange)
	anchorRef, anchorRect := ui.UseMeasure()
	triggerFocusRef, focusTrigger := ui.UseFocus()
	wasOpen := ui.UseRef(false)
	ui.UseEscape(open, func() { setOpen(false) })
	ui.UseEffect(func() ui.Cleanup {
		if open {
			*wasOpen = true
		} else if *wasOpen {
			*wasOpen = false
			focusTrigger()
		}
		return nil
	}, open)

	ctx := PopoverContextValue{
		Open:            open,
		SetOpen:         setOpen,
		Anchor:          anchorRect,
		AnchorRef:       anchorRef,
		TriggerFocusRef: triggerFocusRef,
	}
	return popoverContext.Provider(ctx, ui.Fragment(p.children...))
}

type popoverChildrenProps struct {
	children []*ui.Node
}

// PopoverTrigger wraps children as the measured anchor that toggles the popover.
func PopoverTrigger(children ...*ui.Node) *ui.Node {
	return ui.Use(popoverTrigger, popoverChildrenProps{children: children})
}

func popoverTrigger(p popoverChildrenProps) *ui.Node {
	ctx := UsePopover()
	nodes := []*ui.Node{
		ui.Focusable(true),
		ui.OnClick(func() {
			if ctx.SetOpen != nil {
				ctx.SetOpen(!ctx.Open)
			}
		}),
	}
	if ctx.AnchorRef != nil {
		nodes = append(nodes, ctx.AnchorRef)
	}
	if ctx.TriggerFocusRef != nil {
		nodes = append(nodes, ctx.TriggerFocusRef)
	}
	nodes = append(nodes, p.children...)
	return ui.Div(nodes...)
}

// PopoverClose wraps children so clicking them closes the enclosing popover.
func PopoverClose(children ...*ui.Node) *ui.Node {
	return ui.Use(popoverClose, popoverChildrenProps{children: children})
}

func popoverClose(p popoverChildrenProps) *ui.Node {
	ctx := UsePopover()
	nodes := append([]*ui.Node{
		ui.OnClick(func() {
			if ctx.SetOpen != nil {
				ctx.SetOpen(false)
			}
		}),
	}, p.children...)
	return ui.Div(nodes...)
}

type popoverPortalProps struct {
	render func(PopoverContextValue) *ui.Node
}

// PopoverPortal mounts the rendered overlay inside a Portal while the enclosing
// popover is open.
func PopoverPortal(render func(ctx PopoverContextValue) *ui.Node) *ui.Node {
	return ui.Use(popoverPortal, popoverPortalProps{render: render})
}

func popoverPortal(p popoverPortalProps) *ui.Node {
	ctx := UsePopover()
	if !ctx.Open || p.render == nil {
		return nil
	}
	body := p.render(ctx)
	if body == nil {
		return nil
	}
	return ui.Portal(body)
}

package ui

// focusNode 是键盘与程序化聚焦的共同入口，保持选区和滚动位置一致。
// clearFocus clears keyboard focus and transient input selection/IME state while
// bumping visualVersion so focus rings and carets repaint on idle frames.
func (g *game) clearFocus() {
	prev := g.focusedFiber
	if prev != nil && prev.rnode != nil {
		prev.rnode.composeLo, prev.rnode.composeHi = 0, 0
		prev.rnode.selAnchor = prev.rnode.caretPos
	}
	if prev != nil || g.focusVisible || g.inputSelecting || g.imeComposing {
		g.visualVersion++
	}
	g.focusedFiber = nil
	g.focusVisible = false
	g.inputSelecting, g.imeComposing = false, false
	if prev != nil && !prev.unmounted && prev.rnode != nil && prev.rnode.onBlur != nil {
		prev.rnode.onBlur()
	}
}

func (g *game) setFocus(n *renderNode, visible bool) {
	if n == nil || !n.focusable || n.isDisabled() {
		g.clearFocus()
		return
	}
	prev := g.focusedFiber
	nextVisible := visible || n.kind == rnInput
	if prev == n.owner {
		if g.focusVisible != nextVisible {
			g.focusVisible = nextVisible
			g.visualVersion++
		}
		g.revealFocus(n)
		return
	}
	if prev != nil && prev.rnode != nil {
		prev.rnode.composeLo, prev.rnode.composeHi = 0, 0
		prev.rnode.selAnchor = prev.rnode.caretPos
	}
	g.visualVersion++
	g.focusedFiber = n.owner
	g.focusVisible = nextVisible
	g.inputSelecting, g.imeComposing = false, false
	if n.kind == rnInput {
		n.caretPos, n.selAnchor = len(n.value), len(n.value)
	}
	g.revealFocus(n)
	if prev != nil && !prev.unmounted && prev.rnode != nil && prev.rnode.onBlur != nil {
		prev.rnode.onBlur()
	}
	if n.owner != nil && !n.owner.unmounted && n.onFocus != nil {
		n.onFocus()
	}
}

func (g *game) focusNode(n *renderNode) {
	g.setFocus(n, true)
}

// focusClicked 聚焦命中节点或最近的可聚焦祖先（例如按钮里的文字/图标）。
// 鼠标点击普通控件不展示焦点环（对齐 Web :focus-visible 交互），仅输入框保持焦点提示。
func (g *game) focusClicked(n *renderNode) {
	for c := n; c != nil; c = c.parent {
		if c.focusable {
			g.setFocus(c, false)
			return
		}
	}
	g.clearFocus()
}

// revealFocus 逐层滚动，确保 Tab/方向键移到的控件处于可视范围。
// 这里只改变滚动偏移和绝对 bounds，不使 Yoga 布局失效。
func (g *game) revealFocus(n *renderNode) {
	target := n.bounds
	for c := n.parent; c != nil; c = c.parent {
		if !c.scroll {
			continue
		}
		var delta float32
		if target.Y < c.bounds.Y || target.H > c.bounds.H {
			delta = target.Y - c.bounds.Y
		} else if bottom := target.Y + target.H; bottom > c.bounds.Y+c.bounds.H {
			delta = bottom - c.bounds.Y - c.bounds.H
		}
		next := min(max(c.scrollY+delta, 0), max(c.contentH-c.bounds.H, 0))
		if next == c.scrollY {
			continue
		}
		target.Y -= next - c.scrollY
		c.scrollY = next
		g.boundsDirty, g.needsLayout = true, true
	}
}

// clearDisabledInteractions 在控件或祖先被禁用时清理旧焦点与指针捕获。
func (g *game) clearDisabledInteractions() {
	if f := g.focusedFiber; f != nil && f.rnode != nil && f.rnode.isDisabled() {
		g.clearFocus()
	}
	if rn := g.pressedNode; rn != nil && rn.isDisabled() {
		g.pressedNode = nil
		if rn.onPress != nil {
			rn.onPress(false)
		}
	}
	if rn := g.dragging; rn != nil && rn.isDisabled() {
		g.dragging = nil
	}
	if g.rootRN != nil {
		for level := g.maxLevel; ; level-- {
			g.rootRN.clearDisabledHoverAtLevel(level)
			if level == 0 {
				break
			}
		}
	}
	for _, portal := range g.portals {
		if portal.overlayRoot != nil {
			for level := g.maxLevel; ; level-- {
				portal.overlayRoot.clearDisabledHoverAtLevel(level)
				if level == 0 {
					break
				}
			}
		}
	}
}

// FocusRef holds a handle to request keyboard focus on a mounted renderNode.
type FocusRef struct {
	node *renderNode
}

// Focus moves keyboard focus to the attached element if it is mounted and focusable.
func (r *FocusRef) Focus() {
	if r == nil || r.node == nil || r.node.owner == nil || r.node.owner.unmounted {
		return
	}
	if g := r.node.ownerGame(); g != nil {
		// 保持当前输入方式（如鼠标关闭 Select 归还焦点到按钮时不闪出焦点环；键盘操作则保留）。
		g.setFocus(r.node, g.focusVisible)
	}
}

// UseFocus returns an attribute to attach to a host element and a callback that
// moves keyboard focus to that element.
func UseFocus() (*Node, func()) {
	f := currentFiber
	_, raw := nextHook(f, func() any { return &FocusRef{} })
	ref := raw.(*FocusRef)
	attr := &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.focusRef = ref }}
	return attr, ref.Focus
}

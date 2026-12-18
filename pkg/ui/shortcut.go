package ui

// KeyMod is a bitmask of keyboard modifiers for UseShortcut.
type KeyMod uint8

const (
	ModNone     KeyMod = 0
	ModShortcut KeyMod = 1 << iota // Ctrl on Windows/Linux, Cmd on macOS
	ModShift
	ModAlt
)

type shortcutEntry struct {
	mod KeyMod
	key InputKey
	fn  *func()
}

// UseShortcut registers a global keyboard shortcut while active is true.
// When multiple handlers match the same key + modifier combination, the most
// recently mounted one wins (LIFO, matching UseEscape). Automatically
// unregisters when active becomes false or the component unmounts.
func UseShortcut(active bool, mod KeyMod, k InputKey, fn func()) {
	f := currentFiber
	ref := UseRef(fn)
	*ref = fn
	UseEffect(func() Cleanup {
		if !active || f.game == nil {
			return nil
		}
		g := f.game
		e := &shortcutEntry{mod: mod, key: k, fn: ref}
		g.shortcuts = append(g.shortcuts, e)
		return func() { g.removeShortcut(e) }
	}, active, mod, k)
}

func (g *game) removeShortcut(e *shortcutEntry) {
	for i, x := range g.shortcuts {
		if x == e {
			g.shortcuts = append(g.shortcuts[:i], g.shortcuts[i+1:]...)
			return
		}
	}
}

func currentKeyMod() KeyMod {
	var m KeyMod
	if input.KeyPressed(keyCtrl) || input.KeyPressed(keyMeta) {
		m |= ModShortcut
	}
	if input.KeyPressed(keyShift) {
		m |= ModShift
	}
	if input.KeyPressed(keyAlt) {
		m |= ModAlt
	}
	return m
}

// fireShortcuts invokes the topmost matching shortcut handler for the current frame.
func (g *game) fireShortcuts() bool {
	if len(g.shortcuts) == 0 || input == nil {
		return false
	}
	mod := currentKeyMod()
	for i := len(g.shortcuts) - 1; i >= 0; i-- {
		e := g.shortcuts[i]
		if e.mod == mod && input.KeyJustPressed(e.key) {
			if e.fn != nil && *e.fn != nil {
				(*e.fn)()
			}
			return true
		}
	}
	return false
}

package shadcn

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// Shared design tokens translating shadcn/ui (Tailwind v4, new-york) into Tenon
// styles. The Tailwind spacing scale is 1 unit = 4px (px-3 = 12, h-9 = 36, …);
// components below reference these helpers so spacing/radius/shadow stay in one
// place and track the theme.

// ---- Radius steps ----
// shadcn v4 derives radii from --radius (Theme.Radius, default 10px):
//   sm = base-4, md = base-2, lg = base, xl = base+4  (rounded-full ~= 9999).

func radiusSm(th ui.Theme) float32 { return maxf(th.Radius-4, 0) }
func radiusMd(th ui.Theme) float32 { return maxf(th.Radius-2, 0) }
func radiusLg(th ui.Theme) float32 { return th.Radius }
func radiusXl(th ui.Theme) float32 { return th.Radius + 4 }

// radiusFull is an effectively pill/circular radius (rounded-full).
const radiusFull float32 = 9999

func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// ---- Elevation (box-shadow) ----
// Alpha values approximate Tailwind's shadow opacities (0.05–0.12 black).

func shadowXs() ui.StyleOpt { return ui.Shadow(ui.Color{A: 13}, 0, 1, 2, 0) }
func shadowSm() ui.StyleOpt { return ui.Shadow(ui.Color{A: 25}, 0, 1, 3, 0) }
func shadowMd() ui.StyleOpt { return ui.Shadow(ui.Color{A: 30}, 0, 4, 8, -1) }
func shadowLg() ui.StyleOpt { return ui.Shadow(ui.Color{A: 36}, 0, 10, 18, -3) }

// ---- Color helpers ----

// over returns the solid color equivalent to fg painted at the given alpha over
// bg — the translation of Tailwind's "bg-primary/90" style opacity modifiers.
// e.g. over(th.Primary, th.Background, 0.9) == bg-primary/90.
func over(fg, bg ui.Color, alpha float32) ui.Color { return ui.Mix(bg, fg, alpha) }

// isDark reports whether the theme uses a dark background surface.
func isDark(th ui.Theme) bool {
	lum := 0.299*float32(th.Background.R) + 0.587*float32(th.Background.G) + 0.114*float32(th.Background.B)
	return lum < 128
}

// surfaceInput matches shadcn v4's "bg-transparent dark:bg-input/30" input/outline surface.
func surfaceInput(th ui.Theme) ui.Color {
	if isDark(th) {
		return over(th.Input, th.Background, 0.35)
	}
	return th.Background
}

// surfaceInputHover matches shadcn v4's "hover:bg-accent dark:hover:bg-input/50".
func surfaceInputHover(th ui.Theme) ui.Color {
	if isDark(th) {
		return over(th.Input, th.Background, 0.55)
	}
	return th.Accent
}

// ---- Official shadcn/ui Theme Presets ----

// ThemePreset returns a light/dark shadcn/ui theme by palette name:
// "zinc" (default), "neutral", "slate", "rose", "blue", "violet".
func ThemePreset(name string, dark bool) ui.Theme {
	th := ui.LightTheme
	if dark {
		th = ui.DarkTheme
	}
	switch name {
	case "slate":
		if dark {
			th.Background = ui.Hex("#020617")
			th.Card, th.Popover = ui.Hex("#0f172a"), ui.Hex("#0f172a")
			th.Secondary, th.Muted, th.Accent = ui.Hex("#1e293b"), ui.Hex("#1e293b"), ui.Hex("#1e293b")
			th.MutedForeground = ui.Hex("#94a3b8")
			th.Border, th.Input = ui.Hex("#1e293b"), ui.Hex("#1e293b")
		} else {
			th.Primary = ui.Hex("#0f172a")
			th.Secondary, th.Muted, th.Accent = ui.Hex("#f1f5f9"), ui.Hex("#f1f5f9"), ui.Hex("#f1f5f9")
			th.MutedForeground = ui.Hex("#64748b")
			th.Border, th.Input = ui.Hex("#e2e8f0"), ui.Hex("#e2e8f0")
		}
	case "rose":
		if dark {
			th.Primary, th.PrimaryForeground = ui.Hex("#e11d48"), ui.Hex("#fff1f2")
			th.Ring = ui.Hex("#e11d48")
		} else {
			th.Primary, th.PrimaryForeground = ui.Hex("#e11d48"), ui.Hex("#fff1f2")
			th.Ring = ui.Hex("#e11d48")
		}
	case "blue":
		if dark {
			th.Primary, th.PrimaryForeground = ui.Hex("#3b82f6"), ui.Hex("#0f172a")
			th.Ring = ui.Hex("#2563eb")
		} else {
			th.Primary, th.PrimaryForeground = ui.Hex("#2563eb"), ui.Hex("#f8fafc")
			th.Ring = ui.Hex("#2563eb")
		}
	case "violet":
		if dark {
			th.Primary, th.PrimaryForeground = ui.Hex("#6d28d9"), ui.Hex("#f5f3ff")
			th.Ring = ui.Hex("#7c3aed")
		} else {
			th.Primary, th.PrimaryForeground = ui.Hex("#7c3aed"), ui.Hex("#f5f3ff")
			th.Ring = ui.Hex("#7c3aed")
		}
	}
	return th
}

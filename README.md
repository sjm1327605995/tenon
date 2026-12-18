# Tenon

**Build `shadcn/ui`-grade native desktop apps in pure Go — no WebView, no Electron, no HTML/JS, and zero CGO on Windows & WebAssembly.**

[![Go](https://img.shields.io/badge/go-%3E%3D1.24-blue)](https://go.dev/)
[![Pure Go Layout](https://img.shields.io/badge/yoga-pure%20Go%203.2.1-0ea5e9)](yoga)
[![Components](https://img.shields.io/badge/shadcn%2Fui-59%20components-18181b)](pkg/shadcn)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

**English** | [简体中文](README.zh-CN.md)

[Live Demo (WASM)](https://sjm1327605995.github.io/tenon/) · [Quick Start](#quick-start) · [Why Tenon](#why-tenon) · [Examples](#examples) · [Documentation](#documentation)

| Light Theme (Zinc) | Dark Theme (Zinc) |
| :---: | :---: |
| ![Tenon Light Theme](docs/screenshots/docs-light.png) | ![Tenon Dark Theme](docs/screenshots/docs-dark.png) |

---

## Why Tenon

Go developers wanting modern desktop UI usually hit a trade-off: **Electron / Wails** pull in a browser engine and a JS/TS frontend stack, while traditional native Go toolkits require verbose layout boilerplate or lack a modern design system.

Tenon takes a different path: **React's component model + Pure-Go Yoga 3.2.1 Flexbox + Gio GPU vector rendering + 59 `shadcn/ui` components**, all in ordinary Go.

| | Tenon | Wails | Electron | Fyne | Raw Gio |
| --- | --- | --- | --- | --- | --- |
| **Language** | **100% Go** | Go + JS/TS/HTML | JS/TS/HTML | Go | Go |
| **WebView / Chromium** | **None (GPU native)** | OS WebView | Bundled Chromium | None | None |
| **Layout Engine** | **Pure-Go Yoga Flexbox** | Browser CSS | Browser CSS | Custom boxes | Immediate-mode |
| **Modern Design System** | **59 `shadcn/ui` + 2181 Lucide icons** | Bring your own | Bring your own | Material-like | Bring your own |
| **Windows / WASM CGO** | **Zero CGO (`CGO_ENABLED=0`)** | CGO / WebView2 | N/A | CGO required | Zero CGO |
| **Core Dependency Footprint** | **4 direct deps (no `yaegi`)** | Node + WebView | Node + Chromium | Heavy | Minimal |

---

## Key Features

- **One Idiomatic Way to Build UI** — write function components with familiar hooks (`UseState`, `UseEffect`, `UseMemo`, `UseContext`, `UseShortcut`) and compose layouts with Yoga Flexbox.
- **59 `shadcn/ui` Components + Headless Primitives** — clean 3-layer architecture (`pkg/primitives` → `pkg/ui` → `pkg/shadcn`) with React-style compound APIs (`DialogRoot`, `TabsRoot`, `SelectRoot`, `AccordionRoot`, `PopoverRoot`, `SheetRoot`, `DrawerRoot`, `DropdownMenuRoot`, `RadioGroupRoot`) and 5 built-in theme presets (`zinc`, `slate`, `rose`, `blue`, `violet`) in light & dark modes.
- **Zero-Overhead Core** — pure-Go Yoga 3.2.1 (no C++ bindings, `CGO_ENABLED=0` works out of the box on Windows & WASM) and no heavy interpreter in root `go.mod` (`pkg/hotreload` with `yaegi` is an isolated optional module).
- **Desktop-Grade Ergonomics** — `:focus-visible` inset focus rings, modal focus trapping, roving arrow-key navigation, global `UseShortcut` (`Ctrl/Cmd+K`), native input undo/redo (`Ctrl+Z` / `Ctrl+Shift+Z`), BiDi + CJK IME, virtualized 100k-row lists, and a headless `ui.Mount` test harness.
- **On-Demand GPU Rendering** — static frames drop to **0 layouts/s & 0 repaints/s** via Gio macro caching and incremental layout.

---

## Quick Start

### 1. Run the interactive showcase

```sh
git clone https://github.com/sjm1327605995/tenon.git
cd tenon
go run ./example/docs
```

### 2. Build your first app (25 lines of pure Go)

```sh
mkdir hello-tenon && cd hello-tenon
go mod init example.com/hello-tenon
go get github.com/sjm1327605995/tenon
```

Save as `main.go`:

```go
package main

import (
	"github.com/sjm1327605995/tenon/pkg/shadcn"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func App(_ struct{}) *ui.Node {
	name, setName := ui.UseState("Tenon")
	dark, setDark := ui.UseState(false)

	return ui.ThemeProvider(shadcn.ThemePreset("zinc", dark),
		ui.Div(ui.Style(ui.Fill, ui.ItemsCenter, ui.JustifyCenter, ui.Bg(shadcn.ThemePreset("zinc", dark).Background)),
			shadcn.Card(
				shadcn.CardHeader(
					shadcn.CardTitle("Welcome to Tenon"),
					shadcn.CardDescription("Pure Go native desktop UI with shadcn/ui."),
				),
				shadcn.CardContent(
					shadcn.Input(shadcn.InputProps{Value: name, Placeholder: "Your name", OnChange: setName}),
					ui.Text("Hello, "+name+"!"),
				),
				shadcn.CardFooter(
					shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, OnClick: func() { setDark(!dark) }}, ui.Text("Toggle Theme")),
					shadcn.Button(shadcn.ButtonProps{OnClick: func() { setName("") }}, ui.Text("Clear")),
				),
			).Style(ui.Width(380)),
		),
	)
}

func main() {
	ui.WindowTitle("Hello Tenon")
	ui.WindowSize(520, 360)
	ui.Run(ui.Use(App, struct{}{}))
}
```

Run it (on Windows, even with `CGO_ENABLED=0`):

```sh
go run .
```

---

## Architecture

Tenon is organized into three clean layers:

| Layer | Package | Responsibility |
| --- | --- | --- |
| **Headless Primitives** | [`pkg/primitives`](pkg/primitives) | Unstyled accessible state machines, focus trapping, roving keyboard nav (reusable across any design system) |
| **Core Engine** | [`pkg/ui`](pkg/ui/README.md) + [`yoga`](yoga) | Node → Fiber → renderNode runtime, Hooks, pure-Go Yoga 3.2.1 layout, Gio GPU painter, headless test harness |
| **Component Library** | [`pkg/shadcn`](pkg/shadcn/README.md) + [`pkg/icons`](pkg/icons/README.md) | 59 `shadcn/ui` components, light/dark design tokens, and 2,181 Lucide vector icons |

---

## Examples

Run any example from the repository root:

| Example | Command | Highlights |
| --- | --- | --- |
| **Documentation App** | `go run ./example/docs` | All 59 live component previews, 2,181 searchable icons, dark/light theme, Yoga playground |
| **Component Catalog** | `go run ./example/catalog` | Scrollable showcase of all major components with wired state |
| **Quick Start** | `go run ./example/quickstart` | Minimal profile app |
| **Router** | `go run ./example/router` | Stack navigation (`push`, `pop`, `replace`) |
| **Multi-Window** | `go run ./example/multiwindow` | Independent input, IME, clipboard, and window lifecycles |
| **BiDi & RichText** | `go run ./example/bidi` | Arabic, Hebrew, CJK, mixed-script caret & selection |
| **Gradients & 3D Cards** | `go run ./example/card3d` | Perspective projection, shadows, rounded clipping |

---

## Optional & Advanced Modules

Tenon keeps its core minimal. The following capabilities are optional and never forced on beginners:

<details>
<summary><strong>Alternative Component Styles (Object Components & Struct Declarations)</strong></summary>

- **Object components (`ui.Component`) + `pkg/value`**: For apps that prefer struct fields and reactive `Value[T]` / `Bind[T]` bindings instead of hooks. See [`example/component`](example/component) and [`pkg/value`](pkg/value/README.md).
- **Struct declarations (`pkg/decl`)**: Optional named-field declarative syntax sharing the same runtime. See [`pkg/decl`](pkg/decl/README.md).

</details>

<details>
<summary><strong>In-Process Hot Reload (<code>pkg/hotreload</code> — independent Go module)</strong></summary>

Live-reload UI files in-process via `yaegi` without rebuilding. Isolated in its own [`pkg/hotreload/go.mod`](pkg/hotreload/go.mod) so core Tenon apps **never** depend on `yaegi`.

</details>

<details>
<summary><strong>Native 3D Game UI Backend (<code>backend/g3n</code> — independent Go module)</strong></summary>

Overlay Tenon declarative UI on top of native G3N 3D scenes. Isolated in [`backend/g3n`](backend/g3n/README.md) with zero impact on the default Gio desktop backend.

</details>

---

## Documentation & Development

- [Documentation Index](docs/README.md) · [Architecture](ARCHITECTURE.md) · [Yoga CSS Guide](docs/YOGA_CSS.md) · [Platform Support](docs/PLATFORM_SUPPORT.md) · [Roadmap](ROADMAP.md) · [Contributing](CONTRIBUTING.md)

```sh
go build ./...
go vet ./...
go test ./... -count=1
```

## License

[MIT](LICENSE)

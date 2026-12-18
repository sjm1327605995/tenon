# Tenon

**用纯 Go 写出 `shadcn/ui` 级别的现代原生桌面应用 —— 无 WebView、无 Electron、无 HTML/JS，Windows 与 WebAssembly 零 CGO 依赖。**

[![Go](https://img.shields.io/badge/go-%3E%3D1.24-blue)](https://go.dev/)
[![Pure Go Layout](https://img.shields.io/badge/yoga-纯%20Go%203.2.1-0ea5e9)](yoga)
[![Components](https://img.shields.io/badge/shadcn%2Fui-59%20个组件-18181b)](pkg/shadcn)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

[English](README.md) | **简体中文**

[在线文档 (WASM)](https://sjm1327605995.github.io/tenon/) · [快速开始](#快速开始) · [为什么选 Tenon](#为什么选-tenon) · [示例](#示例) · [文档](#文档与本地开发)

| 浅色主题（Zinc） | 深色主题（Zinc） |
| :---: | :---: |
| ![Tenon 浅色主题](docs/screenshots/docs-light.png) | ![Tenon 深色主题](docs/screenshots/docs-dark.png) |

---

## 为什么选 Tenon

想用 Go 写现代桌面软件，通常要被迫二选一：**Electron / Wails** 需要塞进浏览器内核和一整套前端 JS/TS 工程；而传统 Go GUI 工具包要么布局写法繁琐，要么缺少现代设计系统。

Tenon 走的是第三条路：**类 React 组件与 Hooks + 纯 Go Yoga 3.2.1 Flexbox + Gio GPU 矢量渲染 + 59 个 `shadcn/ui` 组件**，从头到尾只写普通 Go。

| 维度 | Tenon | Wails | Electron | Fyne | 原生 Gio |
| --- | --- | --- | --- | --- | --- |
| **开发语言** | **100% 纯 Go** | Go + JS/TS/HTML | JS/TS/HTML | Go | Go |
| **WebView / 浏览器内核** | **无（GPU 原生绘制）** | 系统 WebView | 内置 Chromium | 无 | 无 |
| **布局引擎** | **纯 Go Yoga Flexbox** | 浏览器 CSS | 浏览器 CSS | 自研盒布局 | 即时模式手算 |
| **现代设计系统** | **59 个 `shadcn/ui` + 2181 图标** | 自行引入 | 自行引入 | 类 Material | 自行实现 |
| **Windows / WASM CGO** | **零 CGO（`CGO_ENABLED=0`）** | 需 CGO / WebView2 | N/A | 必须 CGO | 零 CGO |
| **核心依赖体积** | **仅 4 个直接依赖（不含 `yaegi`）** | Node + WebView | Node + Chromium | 较重 | 极简 |

---

## 核心特性

- **统一且直觉的主推范式**：用函数组件 + Hooks（`UseState`、`UseEffect`、`UseMemo`、`UseContext`、`UseShortcut`）组织逻辑，用 Yoga Flexbox 声明布局，零模板语法、零代码生成。
- **59 个 `shadcn/ui` 组件 + 无头原语底座**：清晰的三层架构（`pkg/primitives` → `pkg/ui` → `pkg/shadcn`），支持类 React 组合写法（`DialogRoot`、`TabsRoot`、`SelectRoot`、`AccordionRoot`、`PopoverRoot`、`SheetRoot`、`DrawerRoot`、`DropdownMenuRoot`、`RadioGroupRoot`），内置 5 套官方明暗色板（`zinc`、`slate`、`rose`、`blue`、`violet`）。
- **核心零重依赖、免 CGO**：Yoga 3.2.1 为 100% 纯 Go 实现（无 C++ 绑定），Windows 与 WebAssembly 支持 `CGO_ENABLED=0` 直接编译；基于 `yaegi` 的热重载已拆分为独立子模块，主模块 `go.mod` 完全不引入 `yaegi`。
- **桌面级交互细节**：`:focus-visible` 内缩焦点环、模态焦点陷阱、方向键导航、全局快捷键 `UseShortcut`（`Ctrl/Cmd+K`）、输入框原生撤销/重做（`Ctrl+Z` / `Ctrl+Shift+Z`）、中文 IME 与双向文本、10 万行虚拟滚动列表，以及无需窗口即可运行的无头测试套件 `ui.Mount`。
- **按需重绘与增量布局**：静态帧自动降至 **0 次布局/秒、0 次重绘/秒**。

---

## 快速开始

### 1. 运行交互式文档与组件预览

```sh
git clone https://github.com/sjm1327605995/tenon.git
cd tenon
go run ./example/docs
```

### 2. 25 行纯 Go 写出你的第一个应用

```sh
mkdir hello-tenon && cd hello-tenon
go mod init example.com/hello-tenon
go get github.com/sjm1327605995/tenon
```

保存为 `main.go`：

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
					shadcn.CardTitle("欢迎使用 Tenon"),
					shadcn.CardDescription("纯 Go 原生渲染的 shadcn/ui 桌面界面。"),
				),
				shadcn.CardContent(
					shadcn.Input(shadcn.InputProps{Value: name, Placeholder: "输入你的名字", OnChange: setName}),
					ui.Text("你好，"+name+"！"),
				),
				shadcn.CardFooter(
					shadcn.Button(shadcn.ButtonProps{Variant: shadcn.Outline, OnClick: func() { setDark(!dark) }}, ui.Text("切换明暗主题")),
					shadcn.Button(shadcn.ButtonProps{OnClick: func() { setName("") }}, ui.Text("清空")),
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

直接运行（Windows 下关闭 CGO 也可直接编译运行）：

```sh
go run .
```

---

## 三层架构

| 层级 | 包路径 | 职责 |
| --- | --- | --- |
| **无头交互原语** | [`pkg/primitives`](pkg/primitives) | 无样式状态机、焦点陷阱、方向键导航（可复用到任意设计系统） |
| **核心引擎** | [`pkg/ui`](pkg/ui/README.md) + [`yoga`](yoga) | Node → Fiber → renderNode 运行时、Hooks、纯 Go Yoga 3.2.1、Gio GPU 绘制、无头测试工具 |
| **组件与图标库** | [`pkg/shadcn`](pkg/shadcn/README.md) + [`pkg/icons`](pkg/icons/README.md) | 59 个 `shadcn/ui` 主题组件、设计令牌与 2181 个 Lucide 矢量图标 |

---

## 示例

在仓库根目录可直接运行：

| 示例 | 命令 | 展示内容 |
| --- | --- | --- |
| **交互文档站** | `go run ./example/docs` | 59 个组件真实预览、2181 图标搜索、明暗主题切换、实时 Yoga Playground |
| **组件目录** | `go run ./example/catalog` | 全部主要组件的可滚动交互演示 |
| **快速开始** | `go run ./example/quickstart` | 极简个人资料窗口 |
| **栈式路由** | `go run ./example/router` | `push`、`pop`、`replace` 页面导航 |
| **多窗口** | `go run ./example/multiwindow` | 独立输入、IME、剪贴板与窗口生命周期 |
| **双向文字与富文本** | `go run ./example/bidi` | 中文、阿拉伯文、希伯来文混排与选区 |
| **3D 透视卡片** | `go run ./example/card3d` | 透视投影、阴影与圆角裁剪 |

---

## 可选与进阶模块

Tenon 保持主模块极简，以下能力均按需启用，不增加核心体积与学习成本：

<details>
<summary><strong>其他可选组件写法（对象组件 <code>ui.Component</code> 与结构体声明 <code>pkg/decl</code>）</strong></summary>

- **对象组件 + 响应式绑定**：偏好结构体字段和 `Value[T]` / `Bind[T]` 的项目可使用内嵌 `ui.Component`，见 [`example/component`](example/component) 与 [`pkg/value`](pkg/value/README.md)。
- **结构体声明语法**：可选的具名字段布局语法，共用同一运行时，见 [`pkg/decl`](pkg/decl/README.md)。

</details>

<details>
<summary><strong>进程内热重载（<code>pkg/hotreload</code> —— 独立 Go 子模块）</strong></summary>

基于 `yaegi` 的实时预览模块已拆分为独立子模块 [`pkg/hotreload/go.mod`](pkg/hotreload/go.mod)，普通 Tenon 应用**完全不会**引入 `yaegi` 依赖。

</details>

<details>
<summary><strong>原生 3D 游戏 UI 后端（<code>backend/g3n</code> —— 独立 Go 子模块）</strong></summary>

在 G3N 原生 3D 场景之上叠加 Tenon 声明式 UI。独立于 [`backend/g3n`](backend/g3n/README.md)，不影响默认 Gio 桌面后端。

</details>

---

## 文档与本地开发

- [文档索引](docs/README.md) · [架构说明](ARCHITECTURE.md) · [Yoga CSS 指南](docs/YOGA_CSS.md) · [平台支持](docs/PLATFORM_SUPPORT.md) · [路线图](ROADMAP.md) · [参与贡献](CONTRIBUTING.md)

```sh
go build ./...
go vet ./...
go test ./... -count=1
```

## 许可证

[MIT](LICENSE)

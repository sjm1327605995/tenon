package ui

import (
	"fmt"
	"image"
	"reflect"
	"sync"

	values "github.com/sjm1327605995/tenon/pkg/value"
	"github.com/sjm1327605995/tenon/yoga"
)

type nodeType int

const (
	typeHost nodeType = iota
	typeText
	typeComponent
	typeAttr
	typeFragment
	typeProvider
	typePortal
	typeIcon
)

// Node 是不可变的 UI 描述（相当于 React Element / VNode）。
// host 元素、文本、组件、属性统一用 Node 表示，可在变参里自由穿插。
type Node struct {
	typ nodeType

	// host
	tag      string
	attrList []func(*hostProps)
	kids     []*Node
	key      string

	// text
	text      string
	textStyle StyleProps
	runs      []textRun     // 富文本：多段混排样式（RichText）
	binds     []textBinding // Signal 内容绑定（Bind），变化直写 renderNode

	// icon（SVG 图标）/ vector（原始像素坐标路径）
	iconPath   string
	iconSize   float32
	iconStroke float32 // >0 描边宽度，0 为填充
	iconRaw    bool    // true：路径为逻辑像素坐标（scale=1），尺寸用 iconW×iconH（Vector）
	iconW      float32
	iconH      float32

	// component
	fnPtr        uintptr
	props        any
	render       func(any) *Node
	propsEqual   func(a, b any) bool
	memo         bool
	instanceType reflect.Type

	// provider
	ctxID    int
	ctxValue any

	// attr
	applyAttr func(*hostProps)
	trap      bool // TrapFocus()：作为 Portal 属性时标记该浮层为焦点陷阱（模态）
}

// Build returns this node unchanged, allowing existing nodes to be mixed into
// declaration trees that accept interface{ Build() *Node }. A nil node stays nil.
func (n *Node) Build() *Node { return n }

// hostProps 是把某个 host 元素的所有属性归拢后的结果。
type hostProps struct {
	style                    StyleProps
	onClick                  func()
	class                    string
	id                       string
	key                      string
	disabled                 bool
	cursor                   CursorRole
	cursorSet                bool
	focusableSet             bool
	focusableValue           bool
	accessibilityLabel       string
	accessibilityRole        AccessibilityRole
	accessibilitySelected    bool
	accessibilitySelectedSet bool

	// input
	value         string
	hasValue      bool
	bindValue     valueBinding // BindInput：非 nil 时 value/onChange 由信号接管
	onChange      func(string)
	onSubmit      func(string)
	placeholder   string
	multiline     bool
	onHover       func(bool)
	onPress       func(bool)
	onDrag        func(dx, dy float32)
	onContextMenu func(x, y float32)  // 右键（逻辑坐标）
	onPointerDown func(x, y float32)  // 左键按下（节点局部逻辑坐标）
	onKeyDown     func(InputKey) bool // 聚焦时按键按下（返回 true 消费）
	onFocus       func()              // 获得焦点时回调
	onBlur        func()              // 失去焦点时回调
	measure       *measureHook
	scrollRef     *scrollHook // UseScroll：把该 ScrollView 的滚动状态写回
	focusRef      *FocusRef   // UseFocus：绑定该元素以支持程序化聚焦/恢复焦点

	// 方向键导航组（ArrowNav）：组内可聚焦项用方向键移动焦点
	navGroup  bool
	navOrient NavOrient

	// img
	src       string
	imgData   image.Image // SrcImage：已在内存里的图，非空则不走读盘/解码
	planeImg  image.Image // PlaneImage：作为 Scene3D 地板铺满场景平面的图
	objectFit ObjectFit
}

var hostPropsPool = sync.Pool{New: func() any { return new(hostProps) }}

func buildHostProps(n *Node) *hostProps {
	hp := hostPropsPool.Get().(*hostProps)
	hp.style = newStyleProps()
	if n.typ == typeText || n.typ == typeIcon {
		hp.style = n.textStyle
	}
	for _, ap := range n.attrList {
		ap(hp)
	}
	return hp
}

func releaseHostProps(hp *hostProps) {
	*hp = hostProps{}
	hostPropsPool.Put(hp)
}

// el 构造 host 元素：属性 Node 进 attrList，其余进 kids。
func el(tag string, args []*Node) *Node {
	n := &Node{typ: typeHost, tag: tag}
	for _, a := range args {
		if a == nil {
			continue
		}
		if a.typ == typeAttr {
			if a.applyAttr != nil {
				n.attrList = append(n.attrList, a.applyAttr)
			}
			if a.key != "" {
				n.key = a.key
			}
			continue
		}
		n.kids = append(n.kids, a)
	}
	return n
}

// ---- host 元素构造器（HTML 风格）----

func Div(args ...*Node) *Node    { return el("div", args) }
func Span(args ...*Node) *Node   { return el("span", args) }
func Button(args ...*Node) *Node { return el("button", args) }
func Input(args ...*Node) *Node  { return el("input", args) }
func Img(args ...*Node) *Node    { return el("img", args) }

// Disabled 禁用元素及其渲染子树：不接收焦点、编辑、点击或拖拽。
// 元素仍参与布局和命中，点击不会穿透或冒泡到外层控件；外层仍可显示悬停提示。
// 外观由调用方的 Style 决定。
func Disabled(disabled bool) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.disabled = disabled }}
}

// Focusable overrides keyboard focus participation without changing click behavior.
// It is useful for overlay wrappers that only intercept or dismiss pointer events.
func Focusable(focusable bool) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) {
		hp.focusableSet = true
		hp.focusableValue = focusable
	}}
}

// ScrollView 是可垂直滚动的容器（内容超出时裁剪 + 滚轮滚动 + 滚动条）。
func ScrollView(args ...*Node) *Node { return el("scroll", args) }

// Fragment 分组多个子节点而不产生 host 元素（相当于 React.Fragment）。
func Fragment(args ...*Node) *Node { return grouped(typeFragment, args) }

// Portal 把子树渲染到顶层浮层，脱离父级裁剪与层叠顺序（相当于 React 的 createPortal）。
// 子内容在全屏尺寸的独立布局根中排布，绘制/命中都在主树之上。
func Portal(args ...*Node) *Node { return grouped(typePortal, args) }

func grouped(t nodeType, args []*Node) *Node {
	n := &Node{typ: t}
	for _, a := range args {
		if a == nil {
			continue
		}
		if a.typ == typeAttr {
			if a.key != "" {
				n.key = a.key
			}
			if a.trap {
				n.trap = true
			}
			continue
		}
		n.kids = append(n.kids, a)
	}
	return n
}

// Text accepts a string or value.Value[string]. Live values update text directly
// without rerendering the component. args accepts styles and legacy ui.Bind
// formatter bindings, so existing Text(string, ...options) calls remain valid.
func Text(content any, args ...any) *Node {
	st := newStyleProps()
	var binds []textBinding
	var s string
	switch v := content.(type) {
	case string:
		s = v
	case values.Value[string]:
		binds = append(binds, Bind(v, func(text string) string { return text }))
	default:
		panic(fmt.Sprintf("ui.Text: expected string or value.Value[string], got %T", content))
	}
	for _, a := range args {
		switch v := a.(type) {
		case StyleOpt:
			v(&st)
		case func(*StyleProps):
			// 裸 func 字面量（未经 StyleOpt 类型转换）也要认，保持旧签名 ...StyleOpt 的隐式转换行为。
			v(&st)
		case textBinding:
			binds = append(binds, v)
		default:
			panic(fmt.Sprintf("ui.Text: 不支持的参数类型 %T（允许 StyleOpt 或 ui.Bind 产生的绑定）", a))
		}
	}
	return &Node{typ: typeText, text: s, textStyle: st, binds: binds}
}

// RichText 在单个文本节点内混排多段不同样式的文字（富文本 span）。
// 每个子节点用 Text(...) 描述一段，其文字与样式（颜色/字号/字重/斜体）被收集为一段 run；
// 整体作为一个段落统一折行、按基线对齐，未显式设置的样式继承自容器。
//
//	ui.RichText(
//	    ui.Text("Hello "),
//	    ui.Text("world", ui.Bold, ui.TextColor(ui.Hex("#ef4444"))),
//	    ui.Text(" 你好", ui.FontSize(20)),
//	)
func RichText(spans ...*Node) *Node {
	rt := &Node{typ: typeText, textStyle: newStyleProps()}
	for _, s := range spans {
		if s == nil || s.typ != typeText {
			continue
		}
		if len(s.runs) > 0 { // 允许嵌套 RichText：展平其 runs
			rt.runs = append(rt.runs, s.runs...)
			continue
		}
		rt.runs = append(rt.runs, textRun{text: s.text, style: s.textStyle})
	}
	return rt
}

// iconViewBox 是内置图标假定的 SVG viewBox 边长（lucide/heroicons 等均为 24）。
const iconViewBox = 24

// Icon 渲染一个线性（描边）SVG 图标：d 是 24×24 viewBox 下的 path data，size 是目标边长（逻辑 px）。
// 颜色继承自文本颜色（类似 SVG 的 currentColor），可用 TextColor 覆盖。匹配 lucide/feather 等图标集。
func Icon(d string, size float32, opts ...StyleOpt) *Node { return iconNode(d, size, 2, opts) }

// IconFill 渲染填充（实心）SVG 图标（Material/Heroicons-solid 等单一填充路径）。
func IconFill(d string, size float32, opts ...StyleOpt) *Node { return iconNode(d, size, 0, opts) }

func iconNode(d string, size, stroke float32, opts []StyleOpt) *Node {
	st := newStyleProps()
	AlignSelf(yoga.AlignCenter)(&st)
	for _, o := range opts {
		o(&st)
	}
	return &Node{typ: typeIcon, iconPath: d, iconSize: size, iconStroke: stroke, textStyle: st}
}

// Vector 绘制一条任意 SVG 路径，坐标即逻辑像素（无 viewBox 缩放），尺寸为 w×h。
// stroke>0 描边、=0 填充；颜色继承文本颜色。用于图表等自定义矢量图形。
func Vector(d string, w, h, stroke float32, opts ...StyleOpt) *Node {
	st := newStyleProps()
	AlignSelf(yoga.AlignCenter)(&st)
	for _, o := range opts {
		o(&st)
	}
	return &Node{typ: typeIcon, iconPath: d, iconRaw: true, iconW: w, iconH: h, iconStroke: stroke, textStyle: st}
}

// ---- 属性构造器 ----

func Class(v string) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.class = v }}
}
func Id(v string) *Node { return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.id = v }} }
func OnClick(fn func()) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onClick = fn }}
}

// OnPointerDown registers a left-press callback receiving node-local logical coordinates.
func OnPointerDown(fn func(x, y float32)) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onPointerDown = fn }}
}

// OnKeyDown registers a key-press callback invoked while the element is focused.
// Returning true consumes the key and prevents default arrow-key group navigation.
func OnKeyDown(fn func(InputKey) bool) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onKeyDown = fn }}
}

// OnFocus registers a callback invoked when this element receives focus.
func OnFocus(fn func()) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onFocus = fn }}
}

// OnBlur registers a callback invoked when this element loses focus.
func OnBlur(fn func()) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onBlur = fn }}
}
func Key(v string) *Node {
	return &Node{typ: typeAttr, key: v, applyAttr: func(hp *hostProps) { hp.key = v }}
}
func Style(opts ...StyleOpt) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) {
		for _, o := range opts {
			o(&hp.style)
		}
	}}
}

// Value 设置受控输入的当前值。
func Value(v string) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.value = v; hp.hasValue = true }}
}

// OnChange 在输入内容变化时回调（受控组件）。
func OnChange(fn func(string)) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onChange = fn }}
}

// OnSubmit 在单行 Input 上按下回车时回调，参数是当前值。语义对齐 HTML 表单的 submit：
// 聊天框、搜索框、地址栏这类输入，回车提交是肌肉记忆。
//
// 多行 Input（Multiline）不触发 —— 那里回车是换行。
// 别拿 OnClick 代替：可点击元素的回车激活会跳过输入框，而且点击聚焦时就会误触发。
func OnSubmit(fn func(value string)) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onSubmit = fn }}
}

// OnHover 在指针进入/离开元素时回调（true=进入，false=离开）。
func OnHover(fn func(bool)) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onHover = fn }}
}

// OnPress 在元素上按下/松开左键时回调（true=按下，false=松开），用于按压态样式。
func OnPress(fn func(bool)) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onPress = fn }}
}

// OnDrag 在元素上按住左键拖动时逐帧回调（dx,dy 为本帧屏幕位移）。
func OnDrag(fn func(dx, dy float32)) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onDrag = fn }}
}

// OnContextMenu 在元素上右键点击时回调，参数为光标的逻辑坐标（用于弹出上下文菜单）。
func OnContextMenu(fn func(x, y float32)) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.onContextMenu = fn }}
}

// Placeholder 设置输入占位符。
func Placeholder(v string) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.placeholder = v }}
}

// Multiline 让 Input 成为多行文本域：自动折行、按 Enter 换行、高度随内容增长。
func Multiline() *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.multiline = true }}
}

// Src 设置图片来源（文件路径或 http(s) URL）。图片在后台 goroutine 读取并解码。
func Src(v string) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.src = v }}
}

// SrcImage 用一张已在内存里的图片作为来源，跳过 Src 的读盘与解码。
// 给自己管图的调用方用：从压缩包里取出的、程序生成的、或解码后还要再加工（裁剪/缩放/
// 叠遮罩）的图 —— 这些都没有一个可供 Src 读取的路径。
//
// key 是缓存键，必须唯一标识 img 的内容：同一个 key 只建一次位图，之后即便传入不同的 img
// 也仍取缓存里那张。内容变了就换 key（把加工参数拼进去，如 "card:1234:thumb"）。
// 位图与 Src 的共用同一份按字节预算的 LRU（见 ImageCacheBudget），故内存有上限。淘汰只丢
// 缓存里的引用，正在显示的节点不受影响；之后再有节点用同一 key 时，用调用方传入的 img
// 重建即可，始终不读盘。
func SrcImage(key string, img image.Image) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.src, hp.imgData = key, img }}
}

// PlaneImage 把一张图当作 Scene3D 的地板，铺满整个场景平面。
//
// 与普通 Img 的区别在精度：Scene3D 用仿射画内容，偏差随元素尺寸增长，地板是场上最大的
// 元素、又是卡牌落位的参照系，仿射画出来是斜切的平行四边形（640x420 的桌面在 50° 下第四角
// 偏 211px），格线不朝灭点收敛、卡和格子对不上。PlaneImage 改用精确的单应把图 CPU 预变形
// 一次再正着贴，误差为 0，且变形所用的投影与卡牌同源，因此二者严丝合缝。
//
// key 是缓存键，须唯一标识 img 的内容（同 SrcImage）。预变形结果另按场景参数缓存，
// 倾角/尺寸/窗口缩放变化会触发重算 —— 一次约毫秒级，之后每帧零成本。
//
// 只对 Scene3D 的直接子元素有意义；不在场景里时退化为普通的内存图（等同 SrcImage）。
// 适用于静态图：逐帧变化的图（视频）每帧都要重新变形，会很贵。
func PlaneImage(key string, img image.Image) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) {
		hp.src, hp.imgData, hp.planeImg = key, img, img
	}}
}

// ObjectFit 决定图片如何适配其框：FitFill 拉伸（默认）/ FitContain 完整放入留白 / FitCover 填满并裁剪。
type ObjectFit int

const (
	FitFill    ObjectFit = iota // 拉伸填满（默认，可能变形）
	FitContain                  // 等比缩放完整放入，多余处留白
	FitCover                    // 等比缩放填满，超出部分裁掉
)

// Fit 设置 Img 的适配方式（object-fit）。
func Fit(mode ObjectFit) *Node {
	return &Node{typ: typeAttr, applyAttr: func(hp *hostProps) { hp.objectFit = mode }}
}

// Use 挂载一个带 typed props 的函数组件。
func Use[P any](fn func(P) *Node, props P) *Node {
	return component(fn, props, false)
}

// Memo 与 Use 相同，但当 props 相等时跳过重渲染。
// 非 nil 函数 prop 保守地视为已变化，避免复用捕获旧状态的闭包。
func Memo[P any](fn func(P) *Node, props P) *Node {
	return component(fn, props, true)
}

func component[P any](fn func(P) *Node, props P, memo bool) *Node {
	return componentSource(fn, props, memo)
}

func componentSource[P any, V NodeSource](fn func(P) V, props P, memo bool) *Node {
	return &Node{
		typ:        typeComponent,
		fnPtr:      reflect.ValueOf(fn).Pointer(),
		props:      props,
		memo:       memo,
		render:     func(p any) *Node { return nodeFromSource(fn(p.(P))) },
		propsEqual: shallowEqual,
	}
}

// If 条件渲染：cond 为真返回 n，否则返回 nil（nil 子节点会被忽略）。
func If(cond bool, n *Node) *Node {
	if cond {
		return n
	}
	return nil
}

// Keyed 给任意节点（含组件）打上 key，用于列表稳定身份。
func Keyed(k string, n *Node) *Node {
	return n.Key(k)
}

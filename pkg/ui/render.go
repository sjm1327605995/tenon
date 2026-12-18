package ui

import (
	"fmt"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"gioui.org/io/event"
	"github.com/sjm1327605995/tenon/yoga"
)

// Rect 是绝对坐标下的矩形。
type Rect struct{ X, Y, W, H float32 }

func (r Rect) contains(px, py float32) bool {
	return px >= r.X && px < r.X+r.W && py >= r.Y && py < r.Y+r.H
}

type rnKind int

const (
	rnBox rnKind = iota
	rnText
	rnInput
	rnImage
	rnScroll
	rnIcon
)

// renderNode = yoga.Node + 绘制数据。是唯一进入 yoga 树的节点类型。
type renderNode struct {
	yn       *yoga.Node
	kind     rnKind
	bounds   Rect
	owner    *Fiber
	parent   *renderNode
	children []*renderNode
	level    uint32
	index    uint32
	hover    hoverState

	// box / input
	bg          Color
	hasGradient bool
	gradRadial  bool
	gradFrom    Color
	gradTo      Color
	gradAngle   float32
	radialImg   bitmap
	radialW     int
	radialH     int
	radialFrom  Color
	radialTo    Color
	radius      float32
	borderW     float32
	borderColor Color
	onClick     func()

	// text / input
	text       string
	runs       []textRun // 富文本：非空时按多段混排绘制/测量
	runsRev    int       // 富文本解析版本（resolveRuns 改动字体时自增），用于排版缓存失效
	wc         wrapCache // 折行缓存（纯文本）
	rc         richCache // 排版缓存（富文本）
	bidiText   string
	bidiVisual string
	bidiValid  bool
	face       fontFace
	color      Color
	lineH      float64
	fauxBold   bool
	fauxItalic bool

	// 文本样式继承
	explicitColor  bool // 本节点显式设置了颜色
	ownColor       Color
	explicitSize   bool // 本节点显式设置了字号
	ownSize        float32
	explicitWeight bool
	ownWeight      int
	explicitItalic bool
	ownItalic      bool
	effSize        float32 // 生效字号（逻辑，含继承）
	effScale       float32 // 上次取字体所用的 uiScale
	effWeight      int
	effItalic      bool
	inhColor       Color // box 向下传递的颜色
	hasInhColor    bool
	inhSize        float32 // box 向下传递的字号
	hasInhSize     bool
	inhWeight      int
	hasInhWeight   bool
	inhItalic      bool
	hasInhItalic   bool

	// 子树继承解析缓存：上下文、DPI 均未变化且未标脏时可整棵跳过。
	inheritCtx      inhText
	inheritScale    float32
	inheritResolved bool

	// input
	value       string
	placeholder string
	multiline   bool
	onChange    func(string)
	onSubmit    func(string)
	caretPos    int
	selAnchor   int // 选区另一端；等于 caretPos 表示无选区
	undoStack   []inputSnapshot
	redoStack   []inputSnapshot

	// 输入法组字区间（字节偏移）。gio 的模型里组字文本已经写进 value，这里只标出范围
	// 用于画预编辑下划线；composeHi<=composeLo 表示当前没在组字。
	composeLo                int
	composeHi                int
	onHover                  func(bool)
	onPress                  func(bool)
	onDrag                   func(dx, dy float32)
	onContextMenu            func(x, y float32)
	onPointerDown            func(x, y float32)
	onKeyDown                func(InputKey) bool
	onFocus                  func()
	onBlur                   func()
	measure                  *measureHook
	scrollRef                *scrollHook // UseScroll：写回滚动状态
	focusable                bool
	disabled                 bool
	cursor                   CursorRole
	cursorSet                bool
	accessibilityLabel       string
	accessibilityRole        AccessibilityRole
	accessibilitySelected    bool
	accessibilitySelectedSet bool
	accessibilityTag         event.Tag
	navGroup                 bool // ArrowNav：本节点是方向键导航组
	navOrient                NavOrient

	// image
	imgSrc    string
	planeImg  image.Image // PlaneImage：非空则作为场景地板精确预变形（见 plane_image.go）
	img       bitmap
	objectFit ObjectFit
	imgBlur   float32
	imgGray   float32

	// icon（SVG）/ vector（原始像素路径）
	iconPath    string
	iconSize    float32
	iconStroke  float32 // >0 描边，0 填充
	iconRaw     bool    // Vector：路径为逻辑像素坐标
	iconW       float32
	iconH       float32
	iconCache   vecPath // 已按缩放解析好的路径（局部坐标，绘制时平移到 bounds）
	iconCacheK  string  // 缓存键：path
	iconCacheSz float32 // 缓存键：缩放比例

	// scroll / clip
	clip     bool
	scroll   bool
	scrollY  float32
	contentH float32

	opacity        float32
	scale, scaleY  float32
	scaleYSet      bool
	rotate         float32
	transX, transY float32

	// 伪 3D（仅绘制阶段，不入 yoga）
	rotateX, rotateY float32
	transZ           float32
	perspective      float32
	scene3D          bool
	zIndex           int

	// 投影（box-shadow）
	shadowColor              Color
	shadowX, shadowY         float32
	shadowBlur, shadowSpread float32
	hasShadow                bool

	// 布局动画（FLIP）：位置变化时的残余偏移，逐帧衰减到 0
	animatedLayout     bool
	hasPrevPos         bool
	prevPosX, prevPosY float32
	offX, offY         float32

	// 数据绑定（Signal 直写）：按信号身份去重的活跃订阅。
	// effect 闭包随每次 attach 刷新（见 sigSub），更新时同时退订已移除的源。
	sigSubs                           map[any]*sigSub // 文本内容绑定（Bind）
	inputSubs                         map[any]*sigSub // 输入框值绑定（BindInput）
	textBindCleanup, inputBindCleanup bool
}

func (rn *renderNode) effTransX() float32 { return rn.transX + rn.offX }
func (rn *renderNode) effTransY() float32 { return rn.transY + rn.offY }

func (rn *renderNode) effectiveScaleY() float32 {
	if !rn.scaleYSet {
		return rn.scale
	}
	return rn.scaleY
}

// has3D 表示本节点带伪 3D 变换（需要走投影绘制路径）。
func (rn *renderNode) has3D() bool {
	return rn.rotateX != 0 || rn.rotateY != 0 || rn.transZ != 0
}

func (rn *renderNode) hasTransform() bool {
	return rn.scale != 1 || (rn.scaleYSet && rn.scaleY != 1) || rn.rotate != 0 || rn.effTransX() != 0 || rn.effTransY() != 0 || rn.has3D()
}

func (rn *renderNode) needsLayer() bool {
	// Input 的背景、选区、正文与光标是一个视觉组，即使没有子节点也要统一合成透明度。
	return rn.hasTransform() || (rn.opacity < 1 && (len(rn.children) > 0 || rn.kind == rnInput))
}

func (rn *renderNode) container() bool { return rn.kind == rnBox || rn.kind == rnScroll }

func newHostRenderNode(tag string) *renderNode {
	switch tag {
	case "input":
		return newInputRenderNode()
	case "img":
		return newImageRenderNode()
	case "scroll":
		return &renderNode{yn: yoga.NewNode(), kind: rnScroll, clip: true, scroll: true, opacity: 1, scale: 1}
	default:
		return newBoxRenderNode()
	}
}

func newBoxRenderNode() *renderNode {
	return &renderNode{yn: yoga.NewNode(), kind: rnBox, opacity: 1, scale: 1}
}

func newTextRenderNode(s string, st StyleProps, runs []textRun) *renderNode {
	rn := &renderNode{yn: yoga.NewNode(), kind: rnText, text: s, runs: runs, opacity: 1, scale: 1}
	rn.applyTextStyle(st)
	rn.yn.SetMeasureFunc(func(_ *yoga.Node, w float32, wm yoga.MeasureMode, _ float32, _ yoga.MeasureMode) yoga.Size {
		avail := float32(0)
		if wm == yoga.MeasureModeExactly || wm == yoga.MeasureModeAtMost {
			avail = w
		}
		if len(rn.runs) > 0 {
			_, mw, h := rn.richLayout(avail)
			return yoga.Size{Width: mw, Height: h}
		}
		if rn.face == nil || rn.text == "" {
			return yoga.Size{}
		}
		lines, mw := rn.wrapped(avail)
		return yoga.Size{Width: mw, Height: float32(len(lines)) * float32(rn.lineH)}
	})
	return rn
}

func newInputRenderNode() *renderNode {
	rn := &renderNode{yn: yoga.NewNode(), kind: rnInput, opacity: 1, scale: 1}
	rn.applyTextStyle(newStyleProps())
	rn.yn.SetMeasureFunc(func(_ *yoga.Node, w float32, wm yoga.MeasureMode, _ float32, _ yoga.MeasureMode) yoga.Size {
		if rn.face == nil {
			return yoga.Size{Width: 40, Height: float32(rn.lineH)}
		}
		if rn.multiline {
			avail := float32(0)
			if wm == yoga.MeasureModeExactly || wm == yoga.MeasureModeAtMost {
				avail = w
			}
			s := rn.value
			if s == "" {
				s = " "
			}
			lines, mw := wrapForWidth(s, rn.face, rn.lineH, avail)
			cw := mw
			if avail > 0 {
				cw = avail
			}
			return yoga.Size{Width: cw, Height: float32(len(lines)) * float32(rn.lineH)}
		}
		wd := float32(40)
		s := rn.value
		if s == "" {
			s = rn.placeholder
		}
		if s != "" {
			wd = measureW(s, rn.face, rn.lineH) + 8
		}
		return yoga.Size{Width: wd, Height: float32(rn.lineH)}
	})
	return rn
}

func newImageRenderNode() *renderNode {
	rn := &renderNode{yn: yoga.NewNode(), kind: rnImage, opacity: 1, scale: 1}
	rn.yn.SetMeasureFunc(func(_ *yoga.Node, _ float32, _ yoga.MeasureMode, _ float32, _ yoga.MeasureMode) yoga.Size {
		if rn.img == nil {
			return yoga.Size{}
		}
		iw, ih := rn.img.Size()
		return yoga.Size{Width: float32(iw), Height: float32(ih)}
	})
	return rn
}

func newIconRenderNode(d string, size, stroke float32, raw bool, w, h float32, st StyleProps) *renderNode {
	rn := &renderNode{yn: yoga.NewNode(), kind: rnIcon, iconPath: d, iconSize: size, iconStroke: stroke,
		iconRaw: raw, iconW: w, iconH: h, opacity: 1, scale: 1}
	rn.applyTextStyle(st)                     // 复用文本颜色继承（currentColor）
	rn.yn.StyleSetAlignSelf(yoga.AlignCenter) // 固定尺寸（不随 align-items:stretch 拉伸），并在交叉轴居中
	rn.yn.SetMeasureFunc(func(_ *yoga.Node, _ float32, _ yoga.MeasureMode, _ float32, _ yoga.MeasureMode) yoga.Size {
		if rn.iconRaw {
			return yoga.Size{Width: rn.iconW * uiScale, Height: rn.iconH * uiScale}
		}
		s := rn.iconSize * uiScale
		return yoga.Size{Width: s, Height: s}
	})
	return rn
}

func (rn *renderNode) setIcon(d string, size, stroke float32, raw bool, w, h float32, st StyleProps) {
	if rn.iconPath != d || rn.iconSize != size || rn.iconStroke != stroke || rn.iconRaw != raw || rn.iconW != w || rn.iconH != h {
		rn.iconPath, rn.iconSize, rn.iconStroke = d, size, stroke
		rn.iconRaw, rn.iconW, rn.iconH = raw, w, h
		rn.iconCache = nil
		rn.yn.MarkDirty()
	}
	rn.applyTextStyle(st)
}

// iconScale 是路径坐标 -> 物理像素的缩放：Vector 原始像素用 uiScale；图标按 size/viewBox。
func (rn *renderNode) iconScale() float32 {
	if rn.iconRaw {
		return uiScale
	}
	return rn.iconSize * uiScale / iconViewBox
}

// scaledIconPath 返回按当前缩放解析好的路径（缓存，局部坐标，绘制时再平移）。
// 无可绘制路径时返回 nil（注意返回真正的 nil 接口，供调用方 != nil 判断）。
func (rn *renderNode) scaledIconPath() vecPath {
	sc := rn.iconScale()
	if rn.iconCache != nil && rn.iconCacheK == rn.iconPath && rn.iconCacheSz == sc {
		return rn.iconCache
	}
	ip := backendNewVecPath(rn.iconPath, sc)
	rn.iconCache, rn.iconCacheK, rn.iconCacheSz = ip, rn.iconPath, sc
	return ip
}

// markInheritedDirty 标脏本节点及祖先；兄弟子树的继承缓存仍可复用。
func (rn *renderNode) markInheritedDirty() {
	rn.inheritResolved = false
	for p := rn.parent; p != nil && p.inheritResolved; p = p.parent {
		p.inheritResolved = false
	}
}

// applyTextStyle 只记录本节点显式设置的文本样式；生效值由 resolveInherited 决定。
func (rn *renderNode) applyTextStyle(st StyleProps) {
	changed := rn.explicitColor != st.hasColor || rn.ownColor != st.color ||
		rn.explicitSize != st.hasFontSize || rn.ownSize != st.fontSize ||
		rn.explicitWeight != st.hasWeight || rn.ownWeight != st.weight ||
		rn.explicitItalic != st.hasItalic || rn.ownItalic != st.italic
	rn.explicitColor = st.hasColor
	rn.ownColor = st.color
	rn.explicitSize = st.hasFontSize
	rn.ownSize = st.fontSize
	rn.explicitWeight = st.hasWeight
	rn.ownWeight = st.weight
	rn.explicitItalic = st.hasItalic
	rn.ownItalic = st.italic
	if changed {
		rn.markInheritedDirty()
	}
	if rn.effSize == 0 { // 初始回退，保证在 resolve 前也有可用字体
		rn.setEffectiveText(Black, 16, 400, false)
	}
}

// setEffectiveText 应用最终生效的颜色/字号/字重/斜体（在物理像素下取字体，保证高分屏清晰）。
func (rn *renderNode) setEffectiveText(c Color, size float32, weight int, italic bool) {
	if size <= 0 {
		size = 16
	}
	if weight <= 0 {
		weight = 400
	}
	rn.color = c
	if rn.effSize != size || rn.effScale != uiScale || rn.effWeight != weight || rn.effItalic != italic || rn.face == nil {
		rn.effSize, rn.effScale, rn.effWeight, rn.effItalic = size, uiScale, weight, italic
		px := size * uiScale
		rn.lineH = float64(px) * 1.3
		if f := backendNewFont(px, weight, italic); f != nil {
			rn.face = f
			_, rn.fauxBold, rn.fauxItalic = f.Metrics()
		}
		rn.yn.MarkDirty()
	}
}

// inhText 是文本继承上下文（自顶向下传递）。
type inhText struct {
	color              Color
	size               float32
	weight             int
	hasColor, hasSize  bool
	hasWeight, hasItal bool
	italic             bool
}

// resolveInherited 自顶向下解析文本继承（颜色/字号/字重/斜体）；文本/输入节点未显式设置时采用继承值。
// 须在测量（CalculateLayout）之前调用。已解析子树只有在上下文、DPI 或样式变化时才重算。
func resolveInherited(rn *renderNode, ctx inhText) {
	if rn.inheritResolved && rn.inheritCtx == ctx && rn.inheritScale == uiScale {
		return
	}
	resolvedCtx := ctx
	switch rn.kind {
	case rnIcon:
		c := Black
		if rn.explicitColor {
			c = rn.ownColor
		} else if ctx.hasColor {
			c = ctx.color
		}
		rn.color = c
	case rnText, rnInput:
		if rn.kind == rnText && len(rn.runs) > 0 {
			rn.resolveRuns(ctx)
			break
		}
		c := Black
		if rn.explicitColor {
			c = rn.ownColor
		} else if ctx.hasColor {
			c = ctx.color
		}
		s := float32(16)
		if rn.explicitSize {
			s = rn.ownSize
		} else if ctx.hasSize {
			s = ctx.size
		}
		w := 400
		if rn.explicitWeight {
			w = rn.ownWeight
		} else if ctx.hasWeight {
			w = ctx.weight
		}
		it := false
		if rn.explicitItalic {
			it = rn.ownItalic
		} else if ctx.hasItal {
			it = ctx.italic
		}
		rn.setEffectiveText(c, s, w, it)
	default:
		if rn.hasInhColor {
			ctx.color, ctx.hasColor = rn.inhColor, true
		}
		if rn.hasInhSize {
			ctx.size, ctx.hasSize = rn.inhSize, true
		}
		if rn.hasInhWeight {
			ctx.weight, ctx.hasWeight = rn.inhWeight, true
		}
		if rn.hasInhItalic {
			ctx.italic, ctx.hasItal = rn.inhItalic, true
		}
		for _, ch := range rn.children {
			resolveInherited(ch, ctx)
		}
	}
	rn.inheritCtx, rn.inheritScale, rn.inheritResolved = resolvedCtx, uiScale, true
}

func (rn *renderNode) setText(s string, st StyleProps, runs []textRun) {
	changed := rn.text != s || !runsEqual(rn.runs, runs)
	rn.text = s
	if changed {
		rn.runs = runs // 未变化时保留旧 runs（含已解析的字体缓存）
		rn.markInheritedDirty()
	}
	rn.applyTextStyle(st)
	if changed {
		rn.yn.MarkDirty()
	}
}

// 图片缓存见 imgcache.go（按字节预算的 LRU）。
var (
	imgLoading = map[string]bool{}          // 正在后台加载的内容键
	imgWaiters = map[string][]*renderNode{} // 等待同一内容键完成的节点
)

// imgHTTPClient 带超时，避免后台加载 goroutine 因网络挂起而永久泄漏。
var imgHTTPClient = &http.Client{Timeout: 15 * time.Second}

// setImage 安装一张已解码的图片（SrcImage）。没有 IO 也没有解码，故不像 loadImage 那样
// 绕后台 goroutine 与 Post，直接同步建位图 —— 当帧即可见，不会先闪一帧空白。
// 仍进同一份 LRU：同一 key 的多个节点共用一张位图。
func (rn *renderNode) setImage(img image.Image) {
	key := rn.imageKey()
	if b, ok := lookupImage(key); ok {
		rn.img = b
		return
	}
	b := backendNewBitmap(processImage(img, rn.imgBlur, rn.imgGray))
	storeImage(key, b)
	rn.img = b
}

// loadImage 异步加载图片：命中缓存立即返回；否则在后台 goroutine 解码并应用滤镜，
// 完成后经 Post 回到渲染线程安装缓存并触发重绘。imgCache/imgLoading/imgWaiters 仅在
// 渲染线程（reconcile 与 drainPosts）访问，故无需加锁。
func (rn *renderNode) loadImage() {
	key := rn.imageKey()
	if img, ok := lookupImage(key); ok {
		rn.img = img
		return
	}
	rn.img = nil // 加载完成前不显示旧图
	src, blur, gray := rn.imgSrc, rn.imgBlur, rn.imgGray
	imgWaiters[key] = append(imgWaiters[key], rn)
	if imgLoading[key] {
		return // 已在加载，完成时统一通知全部等待者
	}
	imgLoading[key] = true
	go func() {
		img, err := decodeImageSource(src)
		if err == nil && img != nil {
			img = processImage(img, blur, gray)
		}
		Post(func() {
			delete(imgLoading, key)
			waiters := imgWaiters[key]
			delete(imgWaiters, key)
			if err != nil || img == nil {
				return // 失败：保持未加载（不缓存失败），src 再次设置时会重试
			}
			ei := backendNewBitmap(img)
			storeImage(key, ei)
			for _, w := range waiters {
				if w.imageKey() == key { // 期间 src 或滤镜可能已改，仅回填仍需要它的节点
					w.img = ei
					w.yn.MarkDirty()
					if g := w.ownerGame(); g != nil {
						g.needsLayout = true
					}
				}
			}
		})
	}()
}

// decodeImageSource 从本地路径或 http(s) URL 读取并解码一张图片（在后台 goroutine 调用）。
func decodeImageSource(src string) (image.Image, error) {
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		resp, err := imgHTTPClient.Get(src)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("image: GET %s -> %s", src, resp.Status)
		}
		img, _, err := image.Decode(resp.Body)
		return img, err
	}
	f, err := os.Open(src)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

// applyHostProps 把某个 host 元素的属性写入其 renderNode。f 用于登记绑定清理（BindInput）。
func applyHostProps(f *Fiber, rn *renderNode, hp *hostProps) {
	syncYoga(rn, hp.style)
	wasDisabled := rn.disabled
	rn.disabled = hp.disabled
	if rn.disabled && !wasDisabled && f.game != nil {
		// 用旧回调结束按压/悬停，再安装本轮属性，避免重新启用后残留交互态。
		f.game.clearDisabledInteractions()
	}
	rn.onClick = hp.onClick
	rn.onHover = hp.onHover
	rn.onPress = hp.onPress
	rn.onDrag = hp.onDrag
	rn.onContextMenu = hp.onContextMenu
	rn.onPointerDown = hp.onPointerDown
	rn.onKeyDown = hp.onKeyDown
	rn.onFocus = hp.onFocus
	rn.onBlur = hp.onBlur
	rn.measure = hp.measure
	rn.scrollRef = hp.scrollRef
	if hp.focusRef != nil {
		hp.focusRef.node = rn
	}
	rn.accessibilityLabel = hp.accessibilityLabel
	rn.accessibilityRole = hp.accessibilityRole
	rn.accessibilitySelected = hp.accessibilitySelected
	rn.accessibilitySelectedSet = hp.accessibilitySelectedSet
	rn.navGroup = hp.navGroup
	rn.navOrient = hp.navOrient
	rn.cursor = hp.cursor
	rn.cursorSet = hp.cursorSet
	rn.focusable = !rn.disabled && (rn.kind == rnInput || hp.onClick != nil)
	if hp.focusableSet {
		rn.focusable = !rn.disabled && hp.focusableValue
	}
	switch rn.kind {
	case rnInput:
		rn.applyTextStyle(hp.style)
		attachInputBind(f, hp.bindValue, rn)
		if hp.bindValue != nil {
			// 双向绑定：值由信号接管（含打字回写），订阅幂等（按信号身份去重）。
			rn.applyBoundInput(hp.bindValue.current())
		} else {
			rn.value = hp.value
		}
		rn.placeholder = hp.placeholder
		rn.multiline = hp.multiline
		rn.onChange = hp.onChange
		if hp.bindValue != nil {
			bindValue, onChange := hp.bindValue, hp.onChange
			rn.onChange = func(value string) {
				if onChange != nil {
					onChange(value)
				}
				// Set may normalize or reject the edit. Always display the
				// source's canonical value, including when no event was emitted.
				rn.applyBoundInput(bindValue.current())
			}
		}
		rn.onSubmit = hp.onSubmit
		if rn.caretPos > len(rn.value) {
			rn.caretPos = len(rn.value)
		}
		if rn.selAnchor > len(rn.value) {
			rn.selAnchor = len(rn.value)
		}
		rn.yn.MarkDirty()
	case rnImage:
		rn.objectFit = hp.objectFit
		rn.planeImg = hp.planeImg
		if rn.imgSrc != hp.src || rn.imgBlur != hp.style.imgBlur || rn.imgGray != hp.style.imgGray {
			rn.imgSrc = hp.src
			rn.imgBlur = hp.style.imgBlur
			rn.imgGray = hp.style.imgGray
			if hp.src == "" {
				rn.img = nil
			} else if hp.imgData != nil {
				rn.setImage(hp.imgData)
			} else {
				rn.loadImage()
			}
			rn.yn.MarkDirty()
		}
	}
}

// fitRect 按 object-fit 计算图片在框 b 内的绘制矩形；bool 表示是否需要裁剪到 b（cover）。
func fitRect(iw, ih float32, b Rect, fit ObjectFit) (Rect, bool) {
	if iw <= 0 || ih <= 0 || fit == FitFill {
		return b, false
	}
	scale := b.W / iw
	switch fit {
	case FitContain:
		if s := b.H / ih; s < scale {
			scale = s
		}
	case FitCover:
		if s := b.H / ih; s > scale {
			scale = s
		}
	}
	dw, dh := iw*scale, ih*scale
	return Rect{X: b.X + (b.W-dw)/2, Y: b.Y + (b.H-dh)/2, W: dw, H: dh}, fit == FitCover
}

// syncYoga 把 StyleProps 写进 yoga 节点，并缓存绘制属性。所有尺寸按 uiScale 换算到物理像素。
func syncYoga(rn *renderNode, s StyleProps) {
	yn := rn.yn
	k := uiScale

	syncLayout(yn, s.layout, k)

	rn.bg = s.bg
	rn.hasGradient = s.hasGradient
	rn.gradFrom, rn.gradTo, rn.gradAngle = s.gradFrom, s.gradTo, s.gradAngle
	rn.gradRadial = s.gradRadial
	rn.radius = s.radius * k
	rn.borderW = s.borderW * k
	rn.borderColor = s.borderColor
	rn.opacity = s.opacity
	rn.scale, rn.scaleY = s.scale, s.scaleY
	rn.scaleYSet = s.hasScaleY
	rn.rotate = s.rotate
	rn.transX, rn.transY = s.transX*k, s.transY*k
	rn.rotateX, rn.rotateY = s.rotateX, s.rotateY
	rn.transZ = s.transZ * k           // Z 位移随 uiScale 换算到物理像素
	rn.perspective = s.perspective * k // 透视距离同为物理像素，与投影坐标同一量纲
	rn.scene3D = s.scene3D
	rn.zIndex = s.zIndex

	rn.hasShadow = s.hasShadow
	rn.shadowColor = s.shadowColor
	rn.shadowX, rn.shadowY = s.shadowX*k, s.shadowY*k
	rn.shadowBlur, rn.shadowSpread = s.shadowBlur*k, s.shadowSpread*k
	rn.clip = rn.scroll || s.clip

	// 容器可通过 TextColor/FontSize/FontWeight/Italic 为后代文本设定继承值
	inheritChanged := rn.hasInhColor != s.hasColor || rn.inhColor != s.color ||
		rn.hasInhSize != s.hasFontSize || rn.inhSize != s.fontSize ||
		rn.hasInhWeight != s.hasWeight || rn.inhWeight != s.weight ||
		rn.hasInhItalic != s.hasItalic || rn.inhItalic != s.italic
	rn.hasInhColor = s.hasColor
	rn.inhColor = s.color
	rn.hasInhSize = s.hasFontSize
	rn.inhSize = s.fontSize
	rn.hasInhWeight = s.hasWeight
	rn.inhWeight = s.weight
	rn.hasInhItalic = s.hasItalic
	rn.inhItalic = s.italic
	if inheritChanged {
		rn.markInheritedDirty()
	}

	rn.animatedLayout = s.animateLayout
	if s.animateLayout && rn.ownerGame() != nil {
		rn.ownerGame().hasLayoutAnim = true
	}
}

// computeBounds 自顶向下把 yoga 相对坐标累加为绝对 bounds，并应用滚动偏移。
func computeBounds(rn *renderNode, ox, oy float32) {
	x := ox + rn.yn.LayoutLeft()
	y := oy + rn.yn.LayoutTop()
	rn.bounds = Rect{X: x, Y: y, W: rn.yn.LayoutWidth(), H: rn.yn.LayoutHeight()}

	cox, coy := x, y
	if rn.scroll {
		var maxBottom float32
		for _, c := range rn.children {
			if b := c.yn.LayoutTop() + c.yn.LayoutHeight() + c.yn.LayoutMargin(yoga.EdgeBottom); b > maxBottom {
				maxBottom = b
			}
		}
		if maxBottom > 0 {
			maxBottom += rn.yn.LayoutPadding(yoga.EdgeBottom) + rn.yn.LayoutBorder(yoga.EdgeBottom)
		}
		rn.contentH = maxBottom
		maxScroll := rn.contentH - rn.bounds.H
		if maxScroll < 0 {
			maxScroll = 0
		}
		if rn.scrollY > maxScroll {
			rn.scrollY = maxScroll
		}
		if rn.scrollY < 0 {
			rn.scrollY = 0
		}
		coy -= rn.scrollY
	}
	for _, c := range rn.children {
		computeBounds(c, cox, coy)
	}
}

// paint 是绘制入口；需要变换/整组透明度时先合成到离屏图层再变换绘制。
// camera3D 是一台共享相机：由 Scene3D 容器确立，为其直接子元素提供同一个投影原点与
// 视角，使它们灭点一致。见 Scene3D 的文档。
type camera3D struct {
	ox, oy           float32 // 投影原点 = 场景中心
	rotateX, rotateY float32 // 场景平面的倾角
	perspective      float32
}

// cameraOf 返回某个 Scene3D 场景根确立的相机。
func cameraOf(rn *renderNode) *camera3D {
	b := rn.bounds
	return &camera3D{
		ox: b.X + b.W/2, oy: b.Y + b.H/2,
		rotateX: rn.rotateX, rotateY: rn.rotateY, perspective: rn.perspective,
	}
}

// layerOf 构造某节点合成时施加的变换。绘制与命中测试必须共用它 —— 两边各算一套正是
// 「画得到却点不到」的根源（本仓已因此修过一次：e19e310）。
func layerOf(rn *renderNode, cam *camera3D) layerTransform {
	b := rn.bounds
	t := layerTransform{
		cx: b.X + b.W/2, cy: b.Y + b.H/2,
		w: b.W, h: b.H,
		scale: rn.scale, scaleY: rn.effectiveScaleY(), rotate: rn.rotate,
		tx: rn.effTransX(), ty: rn.effTransY(), opacity: rn.opacity,
		rotateX: rn.rotateX, rotateY: rn.rotateY,
		transZ: rn.transZ, perspective: rn.perspective,
	}
	if cam != nil {
		t.camX, t.camY, t.hasCam = cam.ox, cam.oy, true
		t.perspective = cam.perspective
		t.rotateX += cam.rotateX // 欧拉角相加，非严格矩阵复合（见 Scene3D 文档）
		t.rotateY += cam.rotateY
	}
	return t
}

// paintOrder 返回子节点的绘制顺序：按 zIndex 升序（大的后画=在上面），同值保持兄弟顺序。
//
// 绘制正序遍历它、命中测试逆序遍历它 —— 必须共用这一个函数，否则「画在上面的」和
// 「点得到的」会是两个元素（本仓已两次栽在绘制与命中各算一套上：e19e310、27f5ce5）。
func paintOrder(rn *renderNode) []*renderNode {
	sorted := false
	for _, c := range rn.children {
		if c.zIndex != 0 {
			sorted = true
			break
		}
	}
	if !sorted { // 绝大多数容器没人设 zIndex：直接用原切片，不排序不分配
		return rn.children
	}
	out := make([]*renderNode, len(rn.children))
	copy(out, rn.children)
	// 必须是稳定排序：同 zIndex 时保持兄弟顺序，与不设 zIndex 的行为一致
	sort.SliceStable(out, func(i, j int) bool { return out[i].zIndex < out[j].zIndex })
	return out
}

func paint(p painter, rn *renderNode) { paintIn(p, rn, nil) }

// paintIn 绘制 rn；cam 非 nil 表示 rn 是某个 Scene3D 的直接子元素，应透过该相机投影。
func paintIn(p painter, rn *renderNode, cam *camera3D) {
	if rn.scene3D {
		paintScene(p, rn, cam)
		return
	}
	// 地板：必须绕开图层+仿射那条路 —— 精确投影正是靠「不走仿射」得来的。
	if rn.planeImg != nil && cam != nil && paintPlaneImage(p, rn, cam) {
		return
	}
	if rn.needsLayer() || cam != nil {
		paintLayer(p, rn, cam)
		return
	}
	paintNode(p, rn, nil)
}

// paintScene 画一个共享相机场景：自身（背景/边框）按相机投影，然后每个直接子元素
// 各自成层、共用这台相机 —— 关键在于子元素不能被卷进场景自己的图层，
// 否则就退化成「把整块桌子当一个元素倾斜」，尺寸一大投影就失真。
func paintScene(p painter, rn *renderNode, outer *camera3D) {
	b := rn.bounds
	cam := cameraOf(rn)
	t := layerOf(rn, nil) // 场景自身不透过自己的相机：原点本就是自己的中心
	// 场景自身（桌面）：原点就是自己的中心，故与无相机时等价 —— 也就是说它照样受
	// 「大元素失真」的约束：640x420 的桌面在 50° 下内容斜切达 211px（自身高度的 50%），
	// 画出来是被斜切的平行四边形而非梯形。卡牌没这个问题（78x104 只斜 6px）。
	// 要让桌面精确，得按投影四边形直接填充而不是走仿射 —— 那需要一个新的绘制原语，
	// 尚未做。眼下：陡角度下别指望场景自身的背景当桌面，或把倾角放缓。
	o := rn.opacity
	rn.opacity = 1
	p.BeginLayer()
	paintSelf(p, rn)
	rn.opacity = o
	p.EndLayer(t)
	// 场景的 Clip 在 3D 下不生效：裁剪矩形是未投影的，会把卡切错（见 Scene3D 文档）。
	for _, c := range paintOrder(rn) {
		paintIn(p, c, cam)
	}
	if rn.scroll && rn.contentH > b.H {
		drawScrollbar(p, rn)
	}
	_ = outer // 场景不嵌套：内层场景自成相机，不继承外层
}

// paintLayer 把子树合成到独立图层，再围绕中心做 scale/rotate/translate 及整组透明度合回。
// cam 非 nil 时改走共享相机投影：角度叠加到相机上，投影原点用场景中心。
func paintLayer(p painter, rn *renderNode, cam *camera3D) {
	t := layerOf(rn, cam) // 先取，下面会临时改 rn.opacity
	o := rn.opacity
	rn.opacity = 1 // 组透明度在合成时统一施加，内部按不透明绘制
	if t.is3D() {
		paintProjectedLayer(p, rn, t)
	} else {
		p.BeginLayer()
		paintNode(p, rn, nil) // 子树在本图层内扁平化
		p.EndLayer(t)
	}
	rn.opacity = o
}

// paintProjectedLayer 把投影层按「元素」拆开录制回放：层自身 + 每个直接子元素各录一个宏，
// 回放时各用自己的三角仿射（elementContentAffine），斜切误差从整层尺寸降到元素尺寸。
// 裁剪仍用整层投影四边形、溢出行为与整层单仿射一致；命中端 hitNodeIn 的逐元素逆仿射
// 与这里共用同一份数学，画哪点哪。
func paintProjectedLayer(p painter, rn *renderNode, t layerTransform) {
	b := rn.bounds
	p.BeginProjected(t)

	// 元素 0：层自身 visuals（阴影/背景/边框/文字/图片/图标）。
	// 层自身就是一整块纯图片时同样走精确单应贴图（投影层本身即图片的常见形态：
	// Scene3D 里的 Img 子元素、倾斜的照片卡）。
	if projExactImage(rn) {
		d0, d1, d2, d3 := projCorners(t)
		p.ProjectedImage(rn.img, [4]pt{d0, d1, d2, d3}, 1, rn.imageKey(), nil, 0)
	} else {
		p.BeginProjectedElement(b)
		paintSelf(p, rn)
		p.EndProjectedElement()
	}

	// 每个直接子元素各成宏；层裁剪跨子元素联合生效（录进各元素的宏里，
	// 与整层单仿射时录在同一个宏中同理 —— 裁剪矩形随所属元素的仿射变形）。
	// 「元素自身就是一整块图」的纯图片走精确单应贴图（projExactImage），
	// 仿射斜切对整块图最显眼，按四角真实投影预变形后正着贴。
	var layerClip *Rect
	if rn.clip {
		c := Rect{X: b.X, Y: b.Y, W: b.W, H: b.H}
		layerClip = &c
	}
	for _, c := range paintOrder(rn) {
		if projExactImage(c) {
			et := t
			et.cx = c.bounds.X + c.bounds.W/2
			et.cy = c.bounds.Y + c.bounds.H/2
			et.w, et.h = c.bounds.W, c.bounds.H
			d0, d1, d2, d3 := projCorners(et)
			p.ProjectedImage(c.img, [4]pt{d0, d1, d2, d3}, c.opacity, c.imageKey(), layerClip, rn.radius)
			continue
		}
		p.BeginProjectedElement(c.bounds)
		if rn.clip {
			p.PushClip(b, rn.radius)
			paintIn(p, c, nil)
			p.PopClip()
		} else {
			paintIn(p, c, nil)
		}
		p.EndProjectedElement()
	}

	// 末元素：滚动条与焦点环（画在子元素之上，与 paintNode 的顺序一致）。
	p.BeginProjectedElement(b)
	if rn.scroll && rn.contentH > b.H {
		drawScrollbar(p, rn)
	}
	if showFocusRing(rn) {
		drawFocusRing(p, rn, b)
	}
	p.EndProjectedElement()

	p.EndProjected()
}

// projExactImage 判断元素能否走「精确单应贴图」：元素自身就是一整块图时仿射斜切
// 最显眼（误差随图尺寸增长），值得按四角真实投影预变形。要求是纯图片 —— 无变换/
// 阴影/适配变形，否则视觉语义不只"一块图"（或还有阴影要画），交回常规元素路径。
func projExactImage(c *renderNode) bool {
	return c.kind == rnImage && c.img != nil && c.objectFit == FitFill &&
		!c.needsLayer() && !c.hasShadow
}

func paintNode(p painter, rn *renderNode, cam *camera3D) {
	var semanticPainter AccessibilityPainter
	if current, ok := p.(AccessibilityPainter); ok {
		if node, present := accessibilityFor(rn); present {
			current.PushAccessibility(node)
			semanticPainter = current
		}
	}
	paintSelf(p, rn)
	b := rn.bounds

	// 裁剪：把子节点画进自身矩形（越界部分被裁掉；有圆角则裁到圆角）。
	if rn.clip {
		p.PushClip(b, rn.radius)
		for _, c := range paintOrder(rn) {
			paintIn(p, c, cam)
		}
		p.PopClip()
	} else {
		for _, c := range paintOrder(rn) {
			paintIn(p, c, cam)
		}
	}

	if rn.scroll && rn.contentH > b.H {
		drawScrollbar(p, rn)
	}

	// 键盘焦点环（:focus-visible 内缩绘制，避免在 ScrollView / Clip 容器内被裁出边角）
	if showFocusRing(rn) {
		drawFocusRing(p, rn, b)
	}
	if semanticPainter != nil {
		semanticPainter.PopAccessibility()
	}
}

// paintSelf 只画元素自身（阴影/背景/边框/文字/图片/图标），不含子节点。
func paintSelf(p painter, rn *renderNode) {
	b := rn.bounds
	o := rn.opacity
	if rn.hasShadow {
		p.Shadow(b.X, b.Y, b.W, b.H, rn.radius,
			rn.shadowX, rn.shadowY, rn.shadowBlur, rn.shadowSpread, rn.shadowColor.Alpha(o))
	}
	switch rn.kind {
	case rnBox, rnScroll:
		if rn.hasGradient && rn.gradRadial {
			rn.paintRadialGradient(p, o)
		} else if rn.hasGradient {
			p.FillGradient(b.X, b.Y, b.W, b.H, rn.radius, rn.gradFrom.Alpha(o), rn.gradTo.Alpha(o), rn.gradAngle)
		} else {
			p.FillRect(b.X, b.Y, b.W, b.H, rn.radius, rn.bg.Alpha(o))
		}
		if rn.borderW > 0 {
			p.StrokeRect(b.X, b.Y, b.W, b.H, rn.radius, rn.borderW, rn.borderColor.Alpha(o))
		}
	case rnInput:
		paintInput(p, rn)
	case rnText:
		if len(rn.runs) > 0 {
			paintRichText(p, rn, o)
			break
		}
		lines, _ := rn.wrapped(b.W)
		for i, ln := range lines {
			p.DrawText(rn.displayText(ln), rn.face, rn.color.Alpha(o), b.X, b.Y+float32(i)*float32(rn.lineH), rn.fauxBold, rn.fauxItalic)
		}
	case rnImage:
		if rn.img != nil {
			iw, ih := rn.img.Size()
			dr, needClip := fitRect(float32(iw), float32(ih), b, rn.objectFit)
			if needClip { // cover：裁剪到框（遵循圆角）
				p.PushClip(b, rn.radius)
				p.DrawImage(rn.img, dr, o)
				p.PopClip()
			} else {
				p.DrawImage(rn.img, dr, o)
			}
		}
	case rnIcon:
		if path := rn.scaledIconPath(); path != nil {
			if rn.iconStroke > 0 {
				sw := rn.iconStroke * rn.iconScale() // 描边宽随缩放
				p.StrokePath(path, b.X, b.Y, sw, rn.color.Alpha(o))
			} else {
				p.FillPath(path, b.X, b.Y, rn.color.Alpha(o))
			}
		}
	}

}

func scrollbarGeometry(rn *renderNode) (track, thumb Rect, ok bool) {
	if rn == nil || !rn.scroll || rn.contentH <= rn.bounds.H || rn.bounds.H <= 0 || rn.bounds.W <= 0 {
		return Rect{}, Rect{}, false
	}
	b := rn.bounds
	hitW := min(10*uiScale, b.W)
	track = Rect{X: b.X + b.W - hitW, Y: b.Y, W: hitW, H: b.H}
	thumbH := b.H * b.H / rn.contentH
	minThumb := 24 * uiScale
	if thumbH < minThumb {
		thumbH = min(minThumb, b.H)
	}
	maxScroll := rn.contentH - b.H
	var t float32
	if maxScroll > 0 {
		t = clampf(rn.scrollY/maxScroll, 0, 1)
	}
	ty := b.Y + t*(b.H-thumbH)
	thumb = Rect{X: track.X, Y: ty, W: hitW, H: thumbH}
	return track, thumb, true
}

func scrollbarColor(rn *renderNode, dragging bool) Color {
	base := LightTheme.MutedForeground
	if rn != nil {
		for f := rn.owner; f != nil; f = f.parent {
			if f.typ == typeProvider && f.ctxID == themeContext.id {
				if th, ok := f.ctxValue.(Theme); ok {
					base = th.MutedForeground
				}
				break
			}
		}
	}
	if dragging {
		return base.Alpha(0.65)
	}
	return base.Alpha(0.38)
}

func drawScrollbar(p painter, rn *renderNode) {
	_, thumb, ok := scrollbarGeometry(rn)
	if !ok {
		return
	}
	b := rn.bounds
	g := rn.ownerGame()
	dragging := g != nil && g.scrollDrag == rn
	w := 4 * uiScale
	if dragging {
		w = 6 * uiScale
	}
	margin := 2 * uiScale
	p.FillRect(b.X+b.W-w-margin, thumb.Y, w, thumb.H, w/2, scrollbarColor(rn, dragging))
}

func paintInput(p painter, rn *renderNode) {
	b := rn.bounds
	p.FillRect(b.X, b.Y, b.W, b.H, rn.radius, rn.bg)
	if rn.borderW > 0 {
		p.StrokeRect(b.X, b.Y, b.W, b.H, rn.radius, rn.borderW, rn.borderColor)
	}
	padL := rn.yn.LayoutPadding(yoga.EdgeLeft)
	padT := rn.yn.LayoutPadding(yoga.EdgeTop)
	tx := b.X + padL
	lineH := float32(rn.lineH)

	// 组字（IME 预编辑）：文本本身已在 value 内，这里只取出区间画下划线。
	val := rn.value
	caret := clampi(rn.caretPos, 0, len(val))
	preLo, preHi := -1, -1
	if isFocused(rn) && rn.composeHi > rn.composeLo {
		preLo = clampi(rn.composeLo, 0, len(val))
		preHi = clampi(rn.composeHi, 0, len(val))
	}
	usePlaceholder := val == "" && rn.placeholder != ""
	selLo := clampi(min(rn.selAnchor, rn.caretPos), 0, len(rn.value))
	selHi := clampi(max(rn.selAnchor, rn.caretPos), 0, len(rn.value))
	hasSel := preLo < 0 && selLo != selHi

	if rn.multiline {
		ty := b.Y + padT
		avail := b.W - padL*2
		if usePlaceholder {
			for i, sp := range wrapSpans(rn.placeholder, rn.face, rn.lineH, avail) {
				p.DrawText(rn.displayText(sp.text), rn.face, Gray, tx, ty+float32(i)*lineH, rn.fauxBold, rn.fauxItalic)
			}
			return
		}
		spans := wrapSpans(val, rn.face, rn.lineH, avail)
		if hasSel {
			paintSpanRange(p, spans, selLo, selHi, rn.face, rn.lineH, tx, ty, lineH, false)
		}
		if preLo >= 0 { // 预编辑下划线
			paintSpanRange(p, spans, preLo, preHi, rn.face, rn.lineH, tx, ty, lineH, true)
		}
		for i, sp := range spans {
			p.DrawText(rn.displayText(sp.text), rn.face, rn.color, tx, ty+float32(i)*lineH, rn.fauxBold, rn.fauxItalic)
		}
		if isFocused(rn) && caretVisible() {
			for i, sp := range spans {
				if caret <= sp.end {
					cx := sp.xInSpan(caret, rn.face, rn.lineH, tx)
					cy := ty + float32(i)*lineH
					p.Line(cx, cy, cx, cy+lineH, rn.color)
					break
				}
			}
		}
		return
	}

	ty := b.Y + (b.H-lineH)/2

	if hasSel && rn.face != nil {
		for _, span := range bidiRangeX(val, selLo, selHi, rn.face, rn.lineH, tx) {
			p.FillRect(span[0], ty, span[1]-span[0], lineH, 0, Color{R: 59, G: 130, B: 246, A: 90})
		}
	}
	if preLo >= 0 && rn.face != nil { // 预编辑下划线
		for _, span := range bidiRangeX(val, preLo, preHi, rn.face, rn.lineH, tx) {
			p.Line(span[0], ty+lineH-1, span[1], ty+lineH-1, rn.color)
		}
	}

	if usePlaceholder {
		p.DrawText(rn.displayText(rn.placeholder), rn.face, Gray, tx, ty, rn.fauxBold, rn.fauxItalic)
	} else {
		p.DrawText(rn.displayText(val), rn.face, rn.color, tx, ty, rn.fauxBold, rn.fauxItalic)
	}
	if isFocused(rn) && caretVisible() {
		cx := bidiCaretX(val, caret, rn.face, rn.lineH, tx)
		p.Line(cx, ty, cx, ty+lineH, rn.color)
	}
}

// paintSpanRange 逐行为字节区间 [lo,hi) 绘制高亮块或底部下划线（多行输入用）。
func paintSpanRange(p painter, spans []wrapSpan, lo, hi int, face fontFace, lineH float64, tx, ty, lh float32, underline bool) {
	for i, sp := range spans {
		a, c := max(lo, sp.start), min(hi, sp.end)
		if a >= c {
			continue
		}
		y := ty + float32(i)*lh
		for _, span := range bidiRangeX(sp.text, a-sp.start, c-sp.start, face, lineH, tx) {
			if underline {
				p.Line(span[0], y+lh-1, span[1], y+lh-1, Color{R: 30, G: 30, B: 30, A: 255})
			} else {
				p.FillRect(span[0], y, span[1]-span[0], lh, 0, Color{R: 59, G: 130, B: 246, A: 90})
			}
		}
	}
}

func caretVisible() bool { return (time.Now().UnixMilli()/500)%2 == 0 }

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampf(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// caretFromX 把绝对屏幕 x 映射到单行输入内最近的字节偏移（在 rune 边界上）。
func (rn *renderNode) caretFromX(px float32) int {
	if rn.face == nil || rn.value == "" {
		return 0
	}
	padL := rn.yn.LayoutPadding(yoga.EdgeLeft)
	return bidiOffset(rn.value, px-(rn.bounds.X+padL), rn.face, rn.lineH)
}

// caretFromPoint 把绝对屏幕点映射到多行输入内的字节偏移。
func (rn *renderNode) caretFromPoint(px, py float32) int {
	if rn.face == nil || rn.value == "" {
		return 0
	}
	padL := rn.yn.LayoutPadding(yoga.EdgeLeft)
	padT := rn.yn.LayoutPadding(yoga.EdgeTop)
	spans := wrapSpans(rn.value, rn.face, rn.lineH, rn.bounds.W-padL*2)
	row := int((py - (rn.bounds.Y + padT)) / float32(rn.lineH))
	if row < 0 {
		row = 0
	}
	if row >= len(spans) {
		row = len(spans) - 1
	}
	return spans[row].offsetInSpan(px-(rn.bounds.X+padL), rn.face, rn.lineH)
}

// caretRect 返回 caret 处的屏幕矩形（物理像素），用于放置 IME 候选窗。
func (rn *renderNode) caretRect(caret int) image.Rectangle {
	b := rn.bounds
	padL := rn.yn.LayoutPadding(yoga.EdgeLeft)
	lineH := float32(rn.lineH)
	caret = clampi(caret, 0, len(rn.value))
	var cx, cy float32
	if rn.multiline {
		padT := rn.yn.LayoutPadding(yoga.EdgeTop)
		tx := b.X + padL
		cx, cy = tx, b.Y+padT
		for i, sp := range wrapSpans(rn.value, rn.face, rn.lineH, b.W-padL*2) {
			if caret <= sp.end {
				cx = sp.xInSpan(caret, rn.face, rn.lineH, tx)
				cy = b.Y + padT + float32(i)*lineH
				break
			}
		}
	} else {
		cx = bidiCaretX(rn.value, caret, rn.face, rn.lineH, b.X+padL)
		cy = b.Y + (b.H-lineH)/2
	}
	return image.Rect(int(cx), int(cy), int(cx)+1, int(cy+lineH))
}

// caretAt 根据单行/多行选择合适的光标定位方式。
func (rn *renderNode) caretAt(px, py float32) int {
	if rn.multiline {
		return rn.caretFromPoint(px, py)
	}
	return rn.caretFromX(px)
}

func (rn *renderNode) multilineSpans(val string) []wrapSpan {
	var padL float32
	if rn.yn != nil {
		padL = rn.yn.LayoutPadding(yoga.EdgeLeft)
	}
	return wrapSpans(val, rn.face, rn.lineH, rn.bounds.W-padL*2)
}

func (rn *renderNode) caretLineBounds(val string, caret int) (int, int) {
	spans := rn.multilineSpans(val)
	if len(spans) == 0 {
		return 0, len(val)
	}
	for _, sp := range spans {
		if caret <= sp.end {
			return sp.start, sp.end
		}
	}
	last := spans[len(spans)-1]
	return last.start, last.end
}

func (rn *renderNode) caretMoveVertical(val string, caret int, deltaRow int) int {
	spans := rn.multilineSpans(val)
	if len(spans) == 0 {
		return caret
	}
	row := len(spans) - 1
	for i, sp := range spans {
		if caret <= sp.end {
			row = i
			break
		}
	}
	nextRow := row + deltaRow
	if nextRow < 0 {
		return 0
	}
	if nextRow >= len(spans) {
		return len(val)
	}
	relX := spans[row].xInSpan(caret, rn.face, rn.lineH, 0)
	return spans[nextRow].offsetInSpan(relX, rn.face, rn.lineH)
}

func (rn *renderNode) ownerGame() *game {
	if rn == nil || rn.owner == nil {
		return nil
	}
	return rn.owner.game
}

func isFocused(rn *renderNode) bool {
	g := rn.ownerGame()
	return g != nil && g.focusedFiber != nil && g.focusedFiber.rnode == rn && !rn.isDisabled()
}

// showFocusRing 仅在键盘导航聚焦（:focus-visible）或输入框聚焦时返回 true，
// 鼠标点击普通按钮不再弹出焦点环。
func showFocusRing(rn *renderNode) bool {
	if !rn.focusable || !isFocused(rn) {
		return false
	}
	g := rn.ownerGame()
	return g != nil && (g.focusVisible || rn.kind == rnInput)
}

func focusRingColor(rn *renderNode) Color {
	if rn != nil && rn.owner != nil {
		for p := rn.owner.parent; p != nil; p = p.parent {
			if p.typ == typeProvider && p.ctxID == themeContext.id {
				if th, ok := p.ctxValue.(Theme); ok && th.Ring.A > 0 {
					return th.Ring.Alpha(0.75)
				}
				break
			}
		}
	}
	return LightTheme.Ring.Alpha(0.75)
}

func drawFocusRing(p painter, rn *renderNode, b Rect) {
	if b.W <= 2 || b.H <= 2 {
		return
	}
	r := rn.radius - 1
	if r < 0 {
		r = 0
	}
	// 内缩 1px 绘制 2px 描边，使整个焦点环严格落在控件 bounds 内，不会被 ScrollView/Clip 裁成四个角。
	p.StrokeRect(b.X+1, b.Y+1, b.W-2, b.H-2, r, 2, focusRingColor(rn))
}

// hitTest 返回命中点最深、且带 onClick 的处理器（兼容旧调用）。
func hitTest(rn *renderNode, px, py float32) func() {
	n := hitNode(rn, px, py)
	for c := n; c != nil; c = c.parent {
		if c.onClick != nil {
			return c.onClick
		}
	}
	return nil
}

// invTransform 把父空间坐标反变换到本节点的未变换（布局）空间。
func (rn *renderNode) invTransform(px, py float32, cam *camera3D) (float32, float32) {
	if !rn.hasTransform() && cam == nil {
		return px, py
	}
	if t := layerOf(rn, cam); t.is3D() {
		// 3D：绘制施加的就是 contentAffine，这里取它的逆 —— 同一个矩阵，画哪点哪。
		q := contentAffine(t).invert().transform(pt{px, py})
		return q.X, q.Y
	}
	b := rn.bounds
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	x := px - (cx + rn.effTransX())
	y := py - (cy + rn.effTransY())
	if rn.rotate != 0 {
		rad := -float64(rn.rotate) * math.Pi / 180
		cos, sin := float32(math.Cos(rad)), float32(math.Sin(rad))
		x, y = x*cos-y*sin, x*sin+y*cos
	}
	if rn.scale != 0 {
		x /= rn.scale
	}
	if scaleY := rn.effectiveScaleY(); scaleY != 0 {
		y /= scaleY
	}
	return x + cx, y + cy
}

// collectFocusables 按树序收集可聚焦节点（输入框与可点击元素）。
func collectFocusables(rn *renderNode, out *[]*renderNode) {
	if rn == nil || rn.disabled {
		return
	}
	if rn.focusable {
		*out = append(*out, rn)
	}
	for _, c := range rn.children {
		collectFocusables(c, out)
	}
}

// nextFocus 返回 Tab 顺序中的下一个/上一个可聚焦节点（环形）。
func nextFocus(list []*renderNode, cur *renderNode, forward bool) *renderNode {
	if len(list) == 0 {
		return nil
	}
	idx := -1
	for i, r := range list {
		if r == cur {
			idx = i
			break
		}
	}
	if idx == -1 {
		if forward {
			return list[0]
		}
		return list[len(list)-1]
	}
	if forward {
		return list[(idx+1)%len(list)]
	}
	return list[(idx-1+len(list))%len(list)]
}

// hitNode 返回包含该点的最深 renderNode（沿途反变换查询点，命中测试跟随 transform）。
// hitNode 自顶向下找命中的最深节点（子节点逆序遍历 = 上层优先）。
//
// 命中必须与绘制用同一套裁剪语义：绘制只在设了 clip 时裁掉后代，所以这里也只有 clip
// 容器才能拦下后代。曾经无论是否 clip 都用自身 bounds 提前 return，导致溢出到未裁剪父
// 容器之外的元素「画得出来却点不到」。
//
// 代价是非裁剪容器无法靠 bounds 剪枝，命中要走完整棵树；对典型规模的树只是若干次矩形
// 比较，且悬停只在光标移动时才重算，可以接受。
func hitNode(rn *renderNode, px, py float32) *renderNode { return hitNodeIn(rn, px, py, nil) }

// hitNodeIn 的相机走向必须与 paintIn 逐字对应，否则又会「画在一处、点在另一处」：
//
//   - 场景根：子元素各自透过相机独立投影、不跟随场景自身的变换（对应 paintScene），
//     所以子节点拿到的是原始屏幕点 + 相机，而不是场景反变换后的点。
//   - 投影层（3D 变换或相机子元素，对应 paintProjectedLayer）：逐元素投影 —— 每个直接
//     子元素用它自己的三角仿射逆，与绘制端共用 elementContentAffine，画哪点哪。
//   - 其他节点：子树随本节点一起被变换、在层内是扁平的（对应 paintLayer 传 nil），
//     所以子节点拿反变换后的点、且不再带相机。
func hitNodeIn(rn *renderNode, px, py float32, cam *camera3D) *renderNode {
	lx, ly := rn.invTransform(px, py, cam)
	inside := rn.bounds.contains(lx, ly)
	if rn.clip && !inside {
		return nil // 裁剪容器：框外的后代不可见，也就不可命中（scroll 容器同样置了 clip）
	}
	if rn.scene3D {
		cx, cy, childCam := px, py, cameraOf(rn)
		return rn.hitChildren(cx, cy, childCam, inside)
	}
	if t := layerOf(rn, cam); (rn.hasTransform() || cam != nil) && t.is3D() {
		// 层自身 visuals 的命中用 invTransform（元素 0 的仿射即层的 contentAffine，
		// 与 elementContentAffine(t, rn.bounds) 一致）；子元素逐个用自己的逆仿射。
		t := t
		order := paintOrder(rn)
		for i := len(order) - 1; i >= 0; i-- {
			c := order[i]
			q := elementContentAffine(t, c.bounds).invert().transform(pt{px, py})
			if rn.clip && !rn.bounds.contains(q.X, q.Y) {
				continue // 被层裁剪挡住的元素不可命中
			}
			if h := hitNodeIn(c, q.X, q.Y, nil); h != nil {
				return h
			}
		}
		if inside {
			return rn
		}
		return nil
	}
	return rn.hitChildren(lx, ly, nil, inside)
}

// hitChildren 逆绘制顺序命中子节点（上层优先），未命中且自身 inside 时返回自己。
// 与 paint 共用 paintOrder，顺序不可能分岔。
func (rn *renderNode) hitChildren(cx, cy float32, childCam *camera3D, inside bool) *renderNode {
	order := paintOrder(rn)
	for i := len(order) - 1; i >= 0; i-- {
		if h := hitNodeIn(order[i], cx, cy, childCam); h != nil {
			return h
		}
	}
	if inside {
		return rn
	}
	return nil
}

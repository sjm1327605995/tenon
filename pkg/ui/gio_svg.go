package ui

import (
	"math"
	"strconv"

	"gioui.org/f32"
	"gioui.org/op/clip"
)

// ---- gio 后端：SVG path 解析（图标 / 图表矢量）----
//
// 解析 SVG path 的 d 属性并按 scale 缩放，发到一个中立 pathSink（可脱离 gio 单测）。
// 椭圆弧 A 采样成折线；其余命令直译。gioPathSink 把它写进 gio 的 clip.Path。

type pathSink interface {
	moveTo(x, y float32)
	lineTo(x, y float32)
	cubeTo(x1, y1, x2, y2, x, y float32)
	quadTo(x1, y1, x, y float32)
	closePath()
}

// gioPathSink 把解析结果写入 clip.Path，并整体平移 (ox,oy)。
type gioPathSink struct {
	p      *clip.Path
	ox, oy float32
}

func (s *gioPathSink) pt(x, y float32) f32.Point { return f32.Pt(x+s.ox, y+s.oy) }
func (s *gioPathSink) moveTo(x, y float32)       { s.p.MoveTo(s.pt(x, y)) }
func (s *gioPathSink) lineTo(x, y float32)       { s.p.LineTo(s.pt(x, y)) }
func (s *gioPathSink) cubeTo(x1, y1, x2, y2, x, y float32) {
	s.p.CubeTo(s.pt(x1, y1), s.pt(x2, y2), s.pt(x, y))
}
func (s *gioPathSink) quadTo(x1, y1, x, y float32) { s.p.QuadTo(s.pt(x1, y1), s.pt(x, y)) }
func (s *gioPathSink) closePath()                  { s.p.Close() }

// svgParser 解析 d 属性，按 scale 缩放后驱动 sink。
type svgParser struct {
	sink           pathSink
	px, py         float32 // 当前点
	sx, sy         float32 // 子路径起点
	lastCmd        byte
	lastCX, lastCY float32 // 上一条三次贝塞尔的第二个控制点（供 S/s 反射）
	lastQX, lastQY float32 // 上一条二次贝塞尔的控制点（供 T/t 反射）
	scale          float32
}

func parseSVGInto(d string, scale float32, sink pathSink) {
	(&svgParser{sink: sink, scale: scale}).parse(d)
}

func svgIsCommandB(b byte) bool {
	switch b {
	case 'M', 'm', 'L', 'l', 'H', 'h', 'V', 'v',
		'C', 'c', 'S', 's', 'Q', 'q', 'T', 't',
		'A', 'a', 'Z', 'z':
		return true
	}
	return false
}

func isSVGWS(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// svgLexer 按 SVG path 规范逐 token 读取命令、浮点数和弧标志位。
// 正确处理：紧贴小数点（.5.5、1.2.3）、紧贴正负号（4-4、1+2）、
// 科学计数法（1e-5、2E+3）以及紧贴的弧标志位（a5 5 0 0110 0）。
type svgLexer struct {
	s   string
	pos int
}

func (l *svgLexer) skipSep() {
	for l.pos < len(l.s) && (isSVGWS(l.s[l.pos]) || l.s[l.pos] == ',') {
		l.pos++
	}
}

func (l *svgLexer) hasCommand() bool {
	l.skipSep()
	return l.pos < len(l.s) && svgIsCommandB(l.s[l.pos])
}

func (l *svgLexer) readCommand() byte {
	l.skipSep()
	if l.pos >= len(l.s) || !svgIsCommandB(l.s[l.pos]) {
		return 0
	}
	c := l.s[l.pos]
	l.pos++
	return c
}

func (l *svgLexer) nextNumber() (float32, bool) {
	l.skipSep()
	if l.pos >= len(l.s) || svgIsCommandB(l.s[l.pos]) {
		return 0, false
	}
	start := l.pos
	if l.s[l.pos] == '+' || l.s[l.pos] == '-' {
		l.pos++
	}
	hasInt := false
	for l.pos < len(l.s) && isDigit(l.s[l.pos]) {
		hasInt = true
		l.pos++
	}
	hasFrac := false
	if l.pos < len(l.s) && l.s[l.pos] == '.' {
		l.pos++
		for l.pos < len(l.s) && isDigit(l.s[l.pos]) {
			hasFrac = true
			l.pos++
		}
	}
	if !hasInt && !hasFrac {
		l.pos = start
		return 0, false
	}
	if l.pos < len(l.s) && (l.s[l.pos] == 'e' || l.s[l.pos] == 'E') {
		expPos := l.pos
		l.pos++
		if l.pos < len(l.s) && (l.s[l.pos] == '+' || l.s[l.pos] == '-') {
			l.pos++
		}
		hasExp := false
		for l.pos < len(l.s) && isDigit(l.s[l.pos]) {
			hasExp = true
			l.pos++
		}
		if !hasExp {
			l.pos = expPos
		}
	}
	f, err := strconv.ParseFloat(l.s[start:l.pos], 64)
	if err != nil {
		return 0, false
	}
	return float32(f), true
}

func (l *svgLexer) nextFlag() (bool, bool) {
	l.skipSep()
	if l.pos >= len(l.s) {
		return false, false
	}
	switch l.s[l.pos] {
	case '0':
		l.pos++
		return false, true
	case '1':
		l.pos++
		return true, true
	default:
		return false, false
	}
}

func (p *svgParser) parse(d string) {
	lex := svgLexer{s: d}
	var cmd byte
	firstCmd := true
	for {
		lex.skipSep()
		if lex.pos >= len(lex.s) {
			break
		}
		if lex.hasCommand() {
			cmd = lex.readCommand()
		} else if cmd == 0 {
			break
		}
		if cmd == 'Z' || cmd == 'z' {
			p.sink.closePath()
			p.px, p.py = p.sx, p.sy
			p.lastCmd = cmd
			firstCmd = false
			continue
		}
		if cmd == 'A' || cmd == 'a' {
			consumed := false
			for {
				rx, ok1 := lex.nextNumber()
				ry, ok2 := lex.nextNumber()
				rot, ok3 := lex.nextNumber()
				largeArc, ok4 := lex.nextFlag()
				sweep, ok5 := lex.nextFlag()
				x, ok6 := lex.nextNumber()
				y, ok7 := lex.nextNumber()
				if !(ok1 && ok2 && ok3 && ok4 && ok5 && ok6 && ok7) {
					break
				}
				consumed = true
				ex, ey := p.apply(x, y, cmd == 'A')
				p.arcTo(rx*p.scale, ry*p.scale, rot, largeArc, sweep, ex, ey)
				p.lastCmd = cmd
			}
			firstCmd = false
			if !consumed {
				break
			}
			continue
		}
		var args []float32
		for {
			v, ok := lex.nextNumber()
			if !ok {
				break
			}
			args = append(args, v)
		}
		if len(args) == 0 {
			// 跳过无法识别的非命令字符，避免死循环
			lex.pos++
			firstCmd = false
			continue
		}
		p.exec(cmd, args, firstCmd)
		firstCmd = false
		// 后续无命令字母的坐标对按 SVG 规范视为 L/l
		if cmd == 'M' {
			cmd = 'L'
		} else if cmd == 'm' {
			cmd = 'l'
		}
	}
}

func (p *svgParser) apply(x, y float32, abs bool) (float32, float32) {
	if abs {
		return x * p.scale, y * p.scale
	}
	return p.px + x*p.scale, p.py + y*p.scale
}

func (p *svgParser) exec(cmd byte, a []float32, firstCmd bool) {
	abs := cmd >= 'A' && cmd <= 'Z'
	switch cmd {
	case 'M', 'm':
		if len(a) < 2 {
			return
		}
		// SVG 规范 9.3.3：路径开头的首个小写 m 视为绝对坐标 M，其后的隐式折线仍为相对 l。
		moveAbs := abs || firstCmd
		p.px, p.py = p.apply(a[0], a[1], moveAbs)
		p.sink.moveTo(p.px, p.py)
		p.sx, p.sy = p.px, p.py
		p.lastCmd = cmd
		for i := 2; i+1 < len(a); i += 2 {
			p.px, p.py = p.apply(a[i], a[i+1], abs)
			p.sink.lineTo(p.px, p.py)
			if abs {
				p.lastCmd = 'L'
			} else {
				p.lastCmd = 'l'
			}
		}
	case 'L', 'l':
		for i := 0; i+1 < len(a); i += 2 {
			p.px, p.py = p.apply(a[i], a[i+1], abs)
			p.sink.lineTo(p.px, p.py)
			p.lastCmd = cmd
		}
	case 'H', 'h':
		for _, x := range a {
			if abs {
				p.px = x * p.scale
			} else {
				p.px += x * p.scale
			}
			p.sink.lineTo(p.px, p.py)
			p.lastCmd = cmd
		}
	case 'V', 'v':
		for _, y := range a {
			if abs {
				p.py = y * p.scale
			} else {
				p.py += y * p.scale
			}
			p.sink.lineTo(p.px, p.py)
			p.lastCmd = cmd
		}
	case 'C', 'c':
		for i := 0; i+5 < len(a); i += 6 {
			x1, y1 := p.apply(a[i], a[i+1], abs)
			x2, y2 := p.apply(a[i+2], a[i+3], abs)
			x, y := p.apply(a[i+4], a[i+5], abs)
			p.sink.cubeTo(x1, y1, x2, y2, x, y)
			p.px, p.py = x, y
			p.lastCX, p.lastCY = x2, y2
			p.lastCmd = cmd
		}
	case 'S', 's':
		for i := 0; i+3 < len(a); i += 4 {
			x1, y1 := p.px, p.py
			if p.lastCmd == 'C' || p.lastCmd == 'c' || p.lastCmd == 'S' || p.lastCmd == 's' {
				x1, y1 = 2*p.px-p.lastCX, 2*p.py-p.lastCY
			}
			x2, y2 := p.apply(a[i], a[i+1], abs)
			x, y := p.apply(a[i+2], a[i+3], abs)
			p.sink.cubeTo(x1, y1, x2, y2, x, y)
			p.px, p.py = x, y
			p.lastCX, p.lastCY = x2, y2
			p.lastCmd = cmd
		}
	case 'Q', 'q':
		for i := 0; i+3 < len(a); i += 4 {
			x1, y1 := p.apply(a[i], a[i+1], abs)
			x, y := p.apply(a[i+2], a[i+3], abs)
			p.sink.quadTo(x1, y1, x, y)
			p.px, p.py = x, y
			p.lastQX, p.lastQY = x1, y1
			p.lastCmd = cmd
		}
	case 'T', 't':
		for i := 0; i+1 < len(a); i += 2 {
			x1, y1 := p.px, p.py
			if p.lastCmd == 'Q' || p.lastCmd == 'q' || p.lastCmd == 'T' || p.lastCmd == 't' {
				x1, y1 = 2*p.px-p.lastQX, 2*p.py-p.lastQY
			}
			x, y := p.apply(a[i], a[i+1], abs)
			p.sink.quadTo(x1, y1, x, y)
			p.px, p.py = x, y
			p.lastQX, p.lastQY = x1, y1
			p.lastCmd = cmd
		}
	}
}

// arcTo 把 SVG 椭圆弧（endpoint 参数化）转中心参数化后采样成折线（rx≠ry、旋转均支持）。
func (p *svgParser) arcTo(rx, ry, rotDeg float32, largeArc, sweep bool, ex, ey float32) {
	x1, y1 := p.px, p.py
	if rx == 0 || ry == 0 || (x1 == ex && y1 == ey) {
		p.sink.lineTo(ex, ey)
		p.px, p.py = ex, ey
		return
	}
	rxf, ryf := math.Abs(float64(rx)), math.Abs(float64(ry))
	phi := float64(rotDeg) * math.Pi / 180
	cosP, sinP := math.Cos(phi), math.Sin(phi)
	dx, dy := float64(x1-ex)/2, float64(y1-ey)/2
	x1p := cosP*dx + sinP*dy
	y1p := -sinP*dx + cosP*dy
	if l := x1p*x1p/(rxf*rxf) + y1p*y1p/(ryf*ryf); l > 1 {
		s := math.Sqrt(l)
		rxf *= s
		ryf *= s
	}
	sign := 1.0
	if largeArc == sweep {
		sign = -1.0
	}
	num := rxf*rxf*ryf*ryf - rxf*rxf*y1p*y1p - ryf*ryf*x1p*x1p
	den := rxf*rxf*y1p*y1p + ryf*ryf*x1p*x1p
	co := 0.0
	if den > 0 && num > 0 {
		co = sign * math.Sqrt(num/den)
	}
	cxp := co * rxf * y1p / ryf
	cyp := -co * ryf * x1p / rxf
	cx := cosP*cxp - sinP*cyp + float64(x1+ex)/2
	cy := sinP*cxp + cosP*cyp + float64(y1+ey)/2
	ang := func(ux, uy, vx, vy float64) float64 {
		d := ux*vx + uy*vy
		l := math.Hypot(ux, uy) * math.Hypot(vx, vy)
		a := math.Acos(math.Max(-1, math.Min(1, d/l)))
		if ux*vy-uy*vx < 0 {
			a = -a
		}
		return a
	}
	t1 := ang(1, 0, (x1p-cxp)/rxf, (y1p-cyp)/ryf)
	dt := ang((x1p-cxp)/rxf, (y1p-cyp)/ryf, (-x1p-cxp)/rxf, (-y1p-cyp)/ryf)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	} else if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	n := int(math.Ceil(math.Abs(dt) / (math.Pi / 16)))
	if n < 1 {
		n = 1
	}
	for k := 1; k <= n; k++ {
		t := t1 + dt*float64(k)/float64(n)
		x := cx + rxf*math.Cos(t)*cosP - ryf*math.Sin(t)*sinP
		y := cy + rxf*math.Cos(t)*sinP + ryf*math.Sin(t)*cosP
		p.sink.lineTo(float32(x), float32(y))
	}
	p.px, p.py = ex, ey
}

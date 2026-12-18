package ui

import (
	"math"
	"testing"
)

type recSink struct {
	moves, lines, cubes, quads, closes int
	lastX, lastY                       float32
	lastCX1, lastCY1                   float32
	lastQX1, lastQY1                   float32
}

func (s *recSink) moveTo(x, y float32) { s.moves++; s.lastX, s.lastY = x, y }
func (s *recSink) lineTo(x, y float32) { s.lines++; s.lastX, s.lastY = x, y }
func (s *recSink) cubeTo(x1, y1, x2, y2, x, y float32) {
	s.cubes++
	s.lastCX1, s.lastCY1 = x1, y1
	s.lastX, s.lastY = x, y
}
func (s *recSink) quadTo(x1, y1, x, y float32) {
	s.quads++
	s.lastQX1, s.lastQY1 = x1, y1
	s.lastX, s.lastY = x, y
}
func (s *recSink) closePath() { s.closes++ }

func TestSVGParseBasic(t *testing.T) {
	s := &recSink{}
	parseSVGInto("M0 0 L10 0 L10 10 Z", 1, s)
	if s.moves != 1 || s.lines != 2 || s.closes != 1 {
		t.Fatalf("矩形路径: moves=%d lines=%d closes=%d want 1/2/1", s.moves, s.lines, s.closes)
	}
}

func TestSVGParseScaleAndCurves(t *testing.T) {
	s := &recSink{}
	// 绝对三次贝塞尔 + 相对折线，scale=2
	parseSVGInto("M1 1 C2 2 3 3 4 4 l1 0", 2, s)
	if s.moves != 1 || s.cubes != 1 || s.lines != 1 {
		t.Fatalf("moves=%d cubes=%d lines=%d want 1/1/1", s.moves, s.cubes, s.lines)
	}
	if s.lastX != (4+1)*2 || s.lastY != 4*2 { // 终点 (4,4)+相对(1,0)=(5,4)，再*scale
		t.Fatalf("终点=%v,%v want 10,8", s.lastX, s.lastY)
	}
}

func TestSVGParseArcSamples(t *testing.T) {
	s := &recSink{}
	// 半圆弧应被采样成多段折线（而非退化成一条线）
	parseSVGInto("M0 0 A5 5 0 0 1 10 0", 1, s)
	if s.moves != 1 || s.lines < 4 {
		t.Fatalf("弧采样: moves=%d lines=%d want 1 / >=4", s.moves, s.lines)
	}
}

func TestSVGParseLeadingLowercaseMoveTo(t *testing.T) {
	s := &recSink{}
	// SVG 规范 9.3.3：首条 m 的首个坐标对是绝对坐标，后续坐标对仍为相对 lineto。
	parseSVGInto("m14 12 4 4 4-4", 1, s)
	if s.moves != 1 || s.lines != 2 {
		t.Fatalf("moves=%d lines=%d want 1/2", s.moves, s.lines)
	}
	if s.lastX != 22 || s.lastY != 12 {
		t.Fatalf("终点=%v,%v want 22,12", s.lastX, s.lastY)
	}
}

func TestSVGParseAdjacentDecimalsAndPackedArcFlags(t *testing.T) {
	s := &recSink{}
	// 紧贴小数点（.5.5）+ 紧贴弧标志位（01）
	parseSVGInto("M10 10a.5.5 0 011 0", 1, s)
	if s.moves != 1 || s.lines < 1 {
		t.Fatalf("紧贴弧参数解析失败: moves=%d lines=%d", s.moves, s.lines)
	}
	if math.Abs(float64(s.lastX-11)) > 1e-3 || math.Abs(float64(s.lastY-10)) > 1e-3 {
		t.Fatalf("终点=%v,%v want 11,10", s.lastX, s.lastY)
	}
}

func TestSVGParseScientificNotation(t *testing.T) {
	s := &recSink{}
	parseSVGInto("M1e1 2E+0 L1.5e-1 -2e0", 1, s)
	if s.moves != 1 || s.lines != 1 {
		t.Fatalf("科学计数法: moves=%d lines=%d want 1/1", s.moves, s.lines)
	}
	if math.Abs(float64(s.lastX-0.15)) > 1e-4 || math.Abs(float64(s.lastY-(-2))) > 1e-4 {
		t.Fatalf("终点=%v,%v want 0.15,-2", s.lastX, s.lastY)
	}
}

func TestSVGParseSmoothBezierReflection(t *testing.T) {
	// S 应反射上一条 C 的第二个控制点：(2*10-8, 2*0-4) = (12, -4)
	s := &recSink{}
	parseSVGInto("M0 0 C2 4 8 4 10 0 S18 -4 20 0", 1, s)
	if s.cubes != 2 {
		t.Fatalf("cubes=%d want 2", s.cubes)
	}
	if s.lastCX1 != 12 || s.lastCY1 != -4 {
		t.Fatalf("S 反射控制点=(%v,%v) want (12,-4)", s.lastCX1, s.lastCY1)
	}

	// T 应反射上一条 Q 的控制点：(2*10-5, 2*0-5) = (15, -5)
	s = &recSink{}
	parseSVGInto("M0 0 Q5 5 10 0 T20 0", 1, s)
	if s.quads != 2 {
		t.Fatalf("quads=%d want 2", s.quads)
	}
	if s.lastQX1 != 15 || s.lastQY1 != -5 {
		t.Fatalf("T 反射控制点=(%v,%v) want (15,-5)", s.lastQX1, s.lastQY1)
	}
}

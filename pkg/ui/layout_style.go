package ui

import (
	"fmt"

	"github.com/sjm1327605995/tenon/yoga"
)

// Number is a numeric value accepted by Px and Pct.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Length is a CSS-like layout length. Its zero value is Unset.
type Length struct {
	value float32
	unit  yoga.Unit
}

// Px returns a logical-point length.
func Px[T Number](value T) Length { return Length{value: float32(value), unit: yoga.UnitPoint} }

// Pct returns a percentage length. Fifty percent is Pct(50), not Pct(0.5).
func Pct[T Number](value T) Length { return Length{value: float32(value), unit: yoga.UnitPercent} }

// Auto returns the automatic length for properties that support auto.
func Auto() Length { return Length{unit: yoga.UnitAuto} }

// Unset clears a property and restores its Yoga default.
func Unset() Length { return Length{} }

// Value returns the numeric value, or yoga.Undefined for Auto and Unset.
func (l Length) Value() float32 {
	if l.unit == yoga.UnitAuto || l.unit == yoga.UnitUndefined {
		return yoga.Undefined
	}
	return l.value
}

// Unit returns the Yoga unit.
func (l Length) Unit() yoga.Unit { return l.unit }

func (l Length) pointValue() float32 {
	if l.unit == yoga.UnitUndefined {
		return yoga.Undefined
	}
	return l.value
}

type setting[T any] struct {
	value T
	set   bool
}

func settingValue[T any](s setting[T], fallback T) T {
	if s.set {
		return s.value
	}
	return fallback
}

type layoutStyle struct {
	direction     setting[yoga.Direction]
	flexDirection setting[yoga.FlexDirection]
	justify       setting[yoga.Justify]
	alignContent  setting[yoga.Align]
	alignItems    setting[yoga.Align]
	alignSelf     setting[yoga.Align]
	positionType  setting[yoga.PositionType]
	flexWrap      setting[yoga.Wrap]
	overflow      setting[yoga.Overflow]
	display       setting[yoga.Display]
	boxSizing     setting[yoga.BoxSizing]

	flex          setting[float32]
	flexGrow      setting[float32]
	flexShrink    setting[float32]
	aspectRatio   setting[float32]
	flexBasis     Length
	dimensions    [yoga.DimensionCount]Length
	minDimensions [yoga.DimensionCount]Length
	maxDimensions [yoga.DimensionCount]Length
	margin        [yoga.EdgeCount]Length
	position      [yoga.EdgeCount]Length
	padding       [yoga.EdgeCount]Length
	border        [yoga.EdgeCount]Length
	gap           [yoga.GutterCount]Length
}

func setLayoutValue[T any](target *setting[T], value T) StyleOpt {
	return func(*StyleProps) {
		target.value, target.set = value, true
	}
}

func setLength(target *Length, value Length, allowAuto, allowPercent bool) StyleOpt {
	return func(*StyleProps) {
		if value.unit == yoga.UnitAuto && !allowAuto {
			panic("ui: auto is not supported by this layout property")
		}
		if value.unit == yoga.UnitPercent && !allowPercent {
			panic("ui: percentage is not supported by this layout property")
		}
		if value.unit > yoga.UnitAuto {
			panic(fmt.Sprintf("ui: invalid layout unit %d", value.unit))
		}
		*target = value
	}
}

// Direction sets inline direction, including RTL layout.
func Direction(value yoga.Direction) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.direction, value)(s) }
}

// FlexDirection sets the main axis and its direction.
func FlexDirection(value yoga.FlexDirection) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.flexDirection, value)(s) }
}

// JustifyContent distributes children along the main axis.
func JustifyContent(value yoga.Justify) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.justify, value)(s) }
}

// AlignContent distributes flex lines along the cross axis.
func AlignContent(value yoga.Align) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.alignContent, value)(s) }
}

// AlignItems aligns children within each flex line.
func AlignItems(value yoga.Align) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.alignItems, value)(s) }
}

// AlignSelf overrides AlignItems for one child.
func AlignSelf(value yoga.Align) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.alignSelf, value)(s) }
}

// PositionType selects static, relative, or absolute positioning.
func PositionType(value yoga.PositionType) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.positionType, value)(s) }
}

// FlexWrap controls single-line, wrapped, and reverse-wrapped layout.
func FlexWrap(value yoga.Wrap) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.flexWrap, value)(s) }
}

// Overflow sets Yoga overflow and the corresponding paint clipping behavior.
// Use ScrollView for scroll input and scrollbars; OverflowScroll alone only clips.
func Overflow(value yoga.Overflow) StyleOpt {
	return func(s *StyleProps) {
		setLayoutValue(&s.layout.overflow, value)(s)
		s.clip = value != yoga.OverflowVisible
	}
}

// Display selects flex, none, or contents layout.
func Display(value yoga.Display) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.display, value)(s) }
}

// BoxSizing controls whether dimensions include padding and border.
func BoxSizing(value yoga.BoxSizing) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.boxSizing, value)(s) }
}

// Flex sets the Yoga flex shorthand. Use yoga.Undefined to clear it.
func Flex(value float32) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.flex, value)(s) }
}

// Grow sets flex-grow. Use yoga.Undefined to clear it.
func Grow(value float32) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.flexGrow, value)(s) }
}

// Shrink sets flex-shrink. Use yoga.Undefined to clear it.
func Shrink(value float32) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.flexShrink, value)(s) }
}

// AspectRatio sets width / height. Zero, infinity, and yoga.Undefined clear it.
func AspectRatio(value float32) StyleOpt {
	return func(s *StyleProps) { setLayoutValue(&s.layout.aspectRatio, value)(s) }
}

// Dimension sets width or height with any supported unit.
func Dimension(dimension yoga.Dimension, value Length) StyleOpt {
	return func(s *StyleProps) { setLength(&s.layout.dimensions[dimension], value, true, true)(s) }
}

// MinDimension sets minimum width or height.
func MinDimension(dimension yoga.Dimension, value Length) StyleOpt {
	return func(s *StyleProps) { setLength(&s.layout.minDimensions[dimension], value, false, true)(s) }
}

// MaxDimension sets maximum width or height.
func MaxDimension(dimension yoga.Dimension, value Length) StyleOpt {
	return func(s *StyleProps) { setLength(&s.layout.maxDimensions[dimension], value, false, true)(s) }
}

func Width(value float32) StyleOpt  { return Dimension(yoga.DimensionWidth, Px(value)) }
func Height(value float32) StyleOpt { return Dimension(yoga.DimensionHeight, Px(value)) }
func WidthValue(value Length) StyleOpt {
	return Dimension(yoga.DimensionWidth, value)
}
func HeightValue(value Length) StyleOpt {
	return Dimension(yoga.DimensionHeight, value)
}
func WidthPct(value float32) StyleOpt  { return Dimension(yoga.DimensionWidth, Pct(value)) }
func HeightPct(value float32) StyleOpt { return Dimension(yoga.DimensionHeight, Pct(value)) }
func WidthAuto(s *StyleProps)          { Dimension(yoga.DimensionWidth, Auto())(s) }
func HeightAuto(s *StyleProps)         { Dimension(yoga.DimensionHeight, Auto())(s) }
func MinWidth(value float32) StyleOpt  { return MinDimension(yoga.DimensionWidth, Px(value)) }
func MinHeight(value float32) StyleOpt { return MinDimension(yoga.DimensionHeight, Px(value)) }
func MaxWidth(value float32) StyleOpt  { return MaxDimension(yoga.DimensionWidth, Px(value)) }
func MaxHeight(value float32) StyleOpt { return MaxDimension(yoga.DimensionHeight, Px(value)) }
func MinWidthPct(value float32) StyleOpt {
	return MinDimension(yoga.DimensionWidth, Pct(value))
}
func MinHeightPct(value float32) StyleOpt {
	return MinDimension(yoga.DimensionHeight, Pct(value))
}
func MaxWidthPct(value float32) StyleOpt {
	return MaxDimension(yoga.DimensionWidth, Pct(value))
}
func MaxHeightPct(value float32) StyleOpt {
	return MaxDimension(yoga.DimensionHeight, Pct(value))
}

// Fill makes the element fill its parent on both axes.
func Fill(s *StyleProps) {
	WidthPct(100)(s)
	HeightPct(100)(s)
}

// FlexBasisValue sets flex-basis with points, percentage, auto, or unset.
func FlexBasisValue(value Length) StyleOpt {
	return func(s *StyleProps) { setLength(&s.layout.flexBasis, value, true, true)(s) }
}
func FlexBasis(value float32) StyleOpt    { return FlexBasisValue(Px(value)) }
func FlexBasisPct(value float32) StyleOpt { return FlexBasisValue(Pct(value)) }
func FlexBasisAuto(s *StyleProps)         { FlexBasisValue(Auto())(s) }

// MarginAt sets any physical, logical, shorthand, or reset margin edge.
func MarginAt(edge yoga.Edge, value Length) StyleOpt {
	return func(s *StyleProps) { setLength(&s.layout.margin[edge], value, true, true)(s) }
}

// PaddingAt sets any physical, logical, shorthand, or reset padding edge.
func PaddingAt(edge yoga.Edge, value Length) StyleOpt {
	return func(s *StyleProps) { setLength(&s.layout.padding[edge], value, false, true)(s) }
}

// BorderAt sets a Yoga border width. Border also sets its paint color.
func BorderAt(edge yoga.Edge, value Length) StyleOpt {
	return func(s *StyleProps) { setLength(&s.layout.border[edge], value, false, false)(s) }
}

// Inset sets any physical, logical, shorthand, or reset position edge.
func Inset(edge yoga.Edge, value Length) StyleOpt {
	return func(s *StyleProps) { setLength(&s.layout.position[edge], value, true, true)(s) }
}

// GapAt sets all, row, or column gap with points, percentage, or unset.
func GapAt(gutter yoga.Gutter, value Length) StyleOpt {
	return func(s *StyleProps) { setLength(&s.layout.gap[gutter], value, false, true)(s) }
}

func Margin(value float32) StyleOpt  { return MarginAt(yoga.EdgeAll, Px(value)) }
func Padding(value float32) StyleOpt { return PaddingAt(yoga.EdgeAll, Px(value)) }
func MarginXY(horizontal, vertical float32) StyleOpt {
	return Styles(MarginAt(yoga.EdgeHorizontal, Px(horizontal)), MarginAt(yoga.EdgeVertical, Px(vertical)))
}
func PaddingXY(horizontal, vertical float32) StyleOpt {
	return Styles(PaddingAt(yoga.EdgeHorizontal, Px(horizontal)), PaddingAt(yoga.EdgeVertical, Px(vertical)))
}
func Gap(value float32) StyleOpt       { return GapAt(yoga.GutterAll, Px(value)) }
func RowGap(value float32) StyleOpt    { return GapAt(yoga.GutterRow, Px(value)) }
func ColumnGap(value float32) StyleOpt { return GapAt(yoga.GutterColumn, Px(value)) }

func Row(s *StyleProps)           { FlexDirection(yoga.FlexDirectionRow)(s) }
func RowReverse(s *StyleProps)    { FlexDirection(yoga.FlexDirectionRowReverse)(s) }
func Column(s *StyleProps)        { FlexDirection(yoga.FlexDirectionColumn)(s) }
func ColumnReverse(s *StyleProps) { FlexDirection(yoga.FlexDirectionColumnReverse)(s) }
func Relative(s *StyleProps)      { PositionType(yoga.PositionTypeRelative)(s) }
func Static(s *StyleProps)        { PositionType(yoga.PositionTypeStatic)(s) }
func Wrap(s *StyleProps)          { FlexWrap(yoga.WrapWrap)(s) }
func WrapReverse(s *StyleProps)   { FlexWrap(yoga.WrapWrapReverse)(s) }
func NoWrap(s *StyleProps)        { FlexWrap(yoga.WrapNoWrap)(s) }

func ItemsStart(s *StyleProps)   { AlignItems(yoga.AlignFlexStart)(s) }
func ItemsCenter(s *StyleProps)  { AlignItems(yoga.AlignCenter)(s) }
func ItemsEnd(s *StyleProps)     { AlignItems(yoga.AlignFlexEnd)(s) }
func ItemsStretch(s *StyleProps) { AlignItems(yoga.AlignStretch)(s) }
func ItemsBaseline(s *StyleProps) {
	AlignItems(yoga.AlignBaseline)(s)
}
func JustifyStart(s *StyleProps)   { JustifyContent(yoga.JustifyFlexStart)(s) }
func JustifyCenter(s *StyleProps)  { JustifyContent(yoga.JustifyCenter)(s) }
func JustifyEnd(s *StyleProps)     { JustifyContent(yoga.JustifyFlexEnd)(s) }
func JustifyBetween(s *StyleProps) { JustifyContent(yoga.JustifySpaceBetween)(s) }
func JustifyAround(s *StyleProps)  { JustifyContent(yoga.JustifySpaceAround)(s) }
func JustifyEvenly(s *StyleProps)  { JustifyContent(yoga.JustifySpaceEvenly)(s) }
func ContentStart(s *StyleProps)   { AlignContent(yoga.AlignFlexStart)(s) }
func ContentCenter(s *StyleProps)  { AlignContent(yoga.AlignCenter)(s) }
func ContentEnd(s *StyleProps)     { AlignContent(yoga.AlignFlexEnd)(s) }
func ContentStretch(s *StyleProps) { AlignContent(yoga.AlignStretch)(s) }
func ContentBetween(s *StyleProps) { AlignContent(yoga.AlignSpaceBetween)(s) }
func ContentAround(s *StyleProps)  { AlignContent(yoga.AlignSpaceAround)(s) }
func ContentEvenly(s *StyleProps)  { AlignContent(yoga.AlignSpaceEvenly)(s) }

var edgeApplicationOrder = [yoga.EdgeCount]yoga.Edge{
	yoga.EdgeAll, yoga.EdgeHorizontal, yoga.EdgeVertical,
	yoga.EdgeStart, yoga.EdgeEnd,
	yoga.EdgeLeft, yoga.EdgeTop, yoga.EdgeRight, yoga.EdgeBottom,
}

func setDimensionLength(node *yoga.Node, dimension yoga.Dimension, value Length) {
	switch value.unit {
	case yoga.UnitPercent:
		if dimension == yoga.DimensionWidth {
			node.StyleSetWidthPercent(value.pointValue())
		} else {
			node.StyleSetHeightPercent(value.pointValue())
		}
	case yoga.UnitAuto:
		if dimension == yoga.DimensionWidth {
			node.StyleSetWidthAuto()
		} else {
			node.StyleSetHeightAuto()
		}
	default:
		if dimension == yoga.DimensionWidth {
			node.StyleSetWidth(value.pointValue())
		} else {
			node.StyleSetHeight(value.pointValue())
		}
	}
}

func setMinDimensionLength(node *yoga.Node, dimension yoga.Dimension, value Length) {
	if value.unit == yoga.UnitPercent {
		if dimension == yoga.DimensionWidth {
			node.StyleSetMinWidthPercent(value.pointValue())
		} else {
			node.StyleSetMinHeightPercent(value.pointValue())
		}
	} else if dimension == yoga.DimensionWidth {
		node.StyleSetMinWidth(value.pointValue())
	} else {
		node.StyleSetMinHeight(value.pointValue())
	}
}

func setMaxDimensionLength(node *yoga.Node, dimension yoga.Dimension, value Length) {
	if value.unit == yoga.UnitPercent {
		if dimension == yoga.DimensionWidth {
			node.StyleSetMaxWidthPercent(value.pointValue())
		} else {
			node.StyleSetMaxHeightPercent(value.pointValue())
		}
	} else if dimension == yoga.DimensionWidth {
		node.StyleSetMaxWidth(value.pointValue())
	} else {
		node.StyleSetMaxHeight(value.pointValue())
	}
}

func setMarginLength(node *yoga.Node, edge yoga.Edge, value Length) {
	switch value.unit {
	case yoga.UnitPercent:
		node.StyleSetMarginPercent(edge, value.pointValue())
	case yoga.UnitAuto:
		node.StyleSetMarginAuto(edge)
	default:
		node.StyleSetMargin(edge, value.pointValue())
	}
}

func setPaddingLength(node *yoga.Node, edge yoga.Edge, value Length) {
	if value.unit == yoga.UnitPercent {
		node.StyleSetPaddingPercent(edge, value.pointValue())
	} else {
		node.StyleSetPadding(edge, value.pointValue())
	}
}

func setBorderLength(node *yoga.Node, edge yoga.Edge, value Length) {
	node.StyleSetBorder(edge, value.pointValue())
}

func setPositionLength(node *yoga.Node, edge yoga.Edge, value Length) {
	switch value.unit {
	case yoga.UnitPercent:
		node.StyleSetPositionPercent(edge, value.pointValue())
	case yoga.UnitAuto:
		node.StyleSetPositionAuto(edge)
	default:
		node.StyleSetPosition(edge, value.pointValue())
	}
}

func setGapLength(node *yoga.Node, gutter yoga.Gutter, value Length) {
	if value.unit == yoga.UnitPercent {
		node.StyleSetGapPercent(gutter, value.pointValue())
	} else {
		node.StyleSetGap(gutter, value.pointValue())
	}
}

func syncLayout(node *yoga.Node, style layoutStyle, scale float32) {
	node.StyleSetDirection(settingValue(style.direction, yoga.DirectionInherit))
	node.StyleSetFlexDirection(settingValue(style.flexDirection, yoga.FlexDirectionColumn))
	node.StyleSetJustifyContent(settingValue(style.justify, yoga.JustifyFlexStart))
	node.StyleSetAlignContent(settingValue(style.alignContent, yoga.AlignFlexStart))
	node.StyleSetAlignItems(settingValue(style.alignItems, yoga.AlignStretch))
	node.StyleSetAlignSelf(settingValue(style.alignSelf, yoga.AlignAuto))
	node.StyleSetPositionType(settingValue(style.positionType, yoga.PositionTypeRelative))
	node.StyleSetFlexWrap(settingValue(style.flexWrap, yoga.WrapNoWrap))
	node.StyleSetOverflow(settingValue(style.overflow, yoga.OverflowVisible))
	node.StyleSetDisplay(settingValue(style.display, yoga.DisplayFlex))
	node.StyleSetBoxSizing(settingValue(style.boxSizing, yoga.BoxSizingBorderBox))
	node.StyleSetFlex(settingValue(style.flex, yoga.Undefined))
	defaultGrow, defaultShrink := float32(0), float32(0)
	if style.flex.set && !yoga.IsNaN(style.flex.value) {
		defaultGrow, defaultShrink = yoga.Undefined, yoga.Undefined
	}
	node.StyleSetFlexGrow(settingValue(style.flexGrow, defaultGrow))
	node.StyleSetFlexShrink(settingValue(style.flexShrink, defaultShrink))
	node.StyleSetAspectRatio(settingValue(style.aspectRatio, yoga.Undefined))

	basis := style.flexBasis
	if basis.unit == yoga.UnitUndefined {
		basis = Auto()
	}
	switch basis.unit {
	case yoga.UnitPercent:
		node.StyleSetFlexBasisPercent(basis.value)
	case yoga.UnitPoint:
		node.StyleSetFlexBasis(basis.value * scale)
	default:
		node.StyleSetFlexBasisAuto()
	}

	for dimension := yoga.Dimension(0); dimension < yoga.DimensionCount; dimension++ {
		size := style.dimensions[dimension]
		minSize := style.minDimensions[dimension]
		maxSize := style.maxDimensions[dimension]
		if size.unit == yoga.UnitPoint {
			size.value *= scale
		}
		if minSize.unit == yoga.UnitPoint {
			minSize.value *= scale
		}
		if maxSize.unit == yoga.UnitPoint {
			maxSize.value *= scale
		}
		setDimensionLength(node, dimension, size)
		setMinDimensionLength(node, dimension, minSize)
		setMaxDimensionLength(node, dimension, maxSize)
	}
	for _, edge := range edgeApplicationOrder {
		if style.margin[edge].unit == yoga.UnitUndefined && !node.StyleGetMargin(edge).IsUndefined() {
			setMarginLength(node, edge, Unset())
		}
		if style.padding[edge].unit == yoga.UnitUndefined && !node.StyleGetPadding(edge).IsUndefined() {
			setPaddingLength(node, edge, Unset())
		}
		if style.border[edge].unit == yoga.UnitUndefined && !yoga.IsNaN(node.StyleGetBorder(edge)) {
			setBorderLength(node, edge, Unset())
		}
		if style.position[edge].unit == yoga.UnitUndefined && !node.StyleGetPosition(edge).IsUndefined() {
			setPositionLength(node, edge, Unset())
		}
	}
	for _, edge := range edgeApplicationOrder {
		margin := style.margin[edge]
		if margin.unit == yoga.UnitPoint {
			margin.value *= scale
		}
		if margin.unit != yoga.UnitUndefined {
			setMarginLength(node, edge, margin)
		}

		padding := style.padding[edge]
		if padding.unit == yoga.UnitPoint {
			padding.value *= scale
		}
		if padding.unit != yoga.UnitUndefined {
			setPaddingLength(node, edge, padding)
		}

		border := style.border[edge]
		if border.unit == yoga.UnitPoint {
			border.value *= scale
		}
		if border.unit != yoga.UnitUndefined {
			setBorderLength(node, edge, border)
		}

		position := style.position[edge]
		if position.unit == yoga.UnitPoint {
			position.value *= scale
		}
		if position.unit != yoga.UnitUndefined {
			setPositionLength(node, edge, position)
		}
	}
	for gutter := yoga.Gutter(0); gutter < yoga.GutterCount; gutter++ {
		gap := style.gap[gutter]
		if gap.unit == yoga.UnitPoint {
			gap.value *= scale
		}
		setGapLength(node, gutter, gap)
	}
}

# Yoga CSS API

Tenon 将 Yoga 3.2.1 的布局能力统一暴露在 `pkg/ui`。旧的 `Width(320)`、`Padding(16)` 等写法保持可用；需要百分比、Auto、逻辑边或重置时，使用带单位的 `Length`。

## 长度与泛型

```go
ui.Px(320)       // point，逻辑像素
ui.Px(12.5)      // 可直接写 float64
ui.Pct(50)       // 50%，不是 0.5
ui.Auto()        // 自动值
ui.Unset()       // 清除并恢复 Yoga 默认
```

`Px` 和 `Pct` 使用 `Number` 约束，支持内置整数、浮点数及其自定义类型。`Length` 的零值就是 `Unset()`，因此样式结构体不需要 NaN 哨兵。`Value()` 对 Auto/Unset 返回 `yoga.Undefined`，`Unit()` 返回 Yoga 单位。

解释执行的热更新仍受 Yaegi 泛型限制；编译后的应用和测试可使用泛型入口。

## 完整属性映射

| CSS / Yoga | Tenon |
| --- | --- |
| direction | `Direction(yoga.DirectionRTL)` |
| flex-direction | `FlexDirection(...)`，`Row` / `RowReverse` / `Column` / `ColumnReverse` |
| justify-content | `JustifyContent(...)`，含 Between / Around / Evenly |
| align-content | `AlignContent(...)` |
| align-items | `AlignItems(...)`，含 Stretch / Baseline |
| align-self | `AlignSelf(...)` |
| position | `PositionType(...)`，`Static` / `Relative` / `Absolute` |
| flex-wrap | `FlexWrap(...)`，`NoWrap` / `Wrap` / `WrapReverse` |
| overflow | `Overflow(...)`，同时控制绘制裁剪 |
| display | `Display(...)`：Flex / None / Contents |
| box-sizing | `BoxSizing(...)`：BorderBox / ContentBox |
| flex | `Flex(number)` |
| flex-grow / flex-shrink | `Grow(number)` / `Shrink(number)` |
| flex-basis | `FlexBasisValue(Px/Pct/Auto/Unset)` |
| width / height | `Dimension(axis, value)` 或 `WidthValue` / `HeightValue` |
| min/max dimensions | `MinDimension` / `MaxDimension` |
| margin | `MarginAt(edge, value)` |
| padding | `PaddingAt(edge, value)` |
| border-width | `BorderAt(edge, Px(value))` |
| inset | `Inset(edge, value)` |
| gap | `GapAt(gutter, value)`，`Gap` / `RowGap` / `ColumnGap` |
| aspect-ratio | `AspectRatio(number)` |

`Edge` 支持 Left、Top、Right、Bottom、Start、End、Horizontal、Vertical、All；`Gutter` 支持 Column、Row、All。所有 Yoga `Align`、`Justify` 等枚举直接复用，避免 Tenon 再维护一套容易缺失的映射。

## 示例

```go
ui.Div(ui.Style(
    ui.Row,
    ui.Direction(yoga.DirectionRTL),
    ui.BoxSizing(yoga.BoxSizingContentBox),
    ui.WidthValue(ui.Pct(80)),
    ui.MinDimension(yoga.DimensionWidth, ui.Px(320)),
    ui.MaxDimension(yoga.DimensionWidth, ui.Pct(100)),
    ui.PaddingAt(yoga.EdgeHorizontal, ui.Px(24)),
    ui.PaddingAt(yoga.EdgeLeft, ui.Px(8)),
    ui.MarginAt(yoga.EdgeStart, ui.Auto()),
    ui.ColumnGap(12),
    ui.FlexBasisValue(ui.Pct(50)),
    ui.AlignSelf(yoga.AlignBaseline),
))
```

点值会按 `uiScale` 转为物理像素，百分比保持百分比，不会被提前换算。

## 优先级和重置

每次同步先清除旧 Yoga 边缘值，再按以下顺序应用：

```text
All → Horizontal / Vertical → Start / End → Left / Top / Right / Bottom
```

因此 `Padding(16)` 后再写 `PaddingAt(EdgeLeft, Px(0))`，左边为 0，其余边为 16。样式在下一帧被移除时，不会遗留旧的 min/max、border、inset 或其他值。

Auto 仅允许用于 Yoga 支持的属性：普通尺寸、flex-basis、margin 和 inset。Padding、Border、Gap、Min/Max 等不支持 Auto；错误单位会在应用样式时 panic。Border 不支持百分比。

`OverflowScroll` 只负责 Yoga overflow 与裁剪，不自动增加输入和滚动条；需要滚动行为时使用 `ScrollView`。`BorderAt` 设置 Yoga 布局边框宽度；`Border(width, color)` 同时设置整框绘制边框和颜色，尚不表示每条边拥有独立颜色。

## 验证

`pkg/ui/layout_style_test.go` 覆盖泛型数值类型、全部 Yoga 枚举、所有长度族、DPI 缩放、样式清除、无效单位和真实布局边界。运行：

```sh
go test ./pkg/ui ./yoga
```

# tenon/pkg/icons

完整的 Lucide 图标目录，固定到上游提交 `c7977adf07596b573bb01ff83e9c29501d1e341b`。当前包含 **2181 个名称（含上游别名）**。SVG 中的 path、line、polyline、polygon、circle、ellipse 和 rect 已转换为 Tenon 可绘制的路径；全量条目都经过几何解析测试。

```go
import "github.com/sjm1327605995/tenon/pkg/icons"

node := icons.Icon("house", 20)
node = icons.Icon("rocket", 24, ui.TextColor(ui.Hex("#6657e8")))

path, ok := icons.Path("chart-no-axes-column")
path = icons.MustPath("settings") // 未知名称 panic
names := icons.Names()            // 排序后的副本
count := icons.Count()
```

`ui.Icon` 默认使用 2px 描边，颜色继承当前文本颜色。`icons.Icon` 只负责路径适配，不引入另一套渲染器。完整可视化目录见 Tenon 文档应用（`example/docs`）的图标页面。

## 更新

```sh
python scripts/generate_lucide.py
go test ./pkg/icons
```

生成器下载 `ARCHIVE` 常量指定的官方固定提交，更新 `lucide_data.go`。文档应用直接引用 `pkg/icons`，无需生成另一套网页数据。升级时应先修改 `COMMIT`，再运行生成器和全量测试，不直接跟踪不稳定的上游分支。

许可证见 [LICENSE](LICENSE)。其中 Lucide 为 ISC，列出的 Feather 派生图标保留 MIT 声明。

# Tenon documentation app

Tenon 项目的自举文档应用：整个页面使用 `pkg/ui`、`pkg/shadcn`、`pkg/icons` 和 Yoga 实现，而不是 HTML 组件。

```sh
go run ./example/docs
go test ./example/docs
GOOS=js GOARCH=wasm go build ./example/docs
```

包含首页、59 个组件文档条目、组件搜索与实时预览、完整 Yoga 属性对照和组合式 Yoga playground、2181 个 Lucide 名称的过滤与代码复制，以及明暗主题。Playground 可组合主轴、Justify、AlignItems、AlignContent、AlignSelf、RTL、BoxSizing、Padding、Gap 和 Wrap，并支持一键重置。

`components.json` 由 `python scripts/generate_docs.py` 从共享组件数据生成。WASM 打包使用 `bash ./scripts/build-docs.sh`，不要在仓库中提交生成的大型二进制。

# Tenon documentation application

这里的网页不是另一套 HTML 组件实现。`index.html` 只负责加载 Go WebAssembly；首页、组件搜索、Yoga 实时预览、图标目录、主题和复制操作全部由 `example/docs` 中的 Tenon 应用渲染。

## 本地运行

原生桌面版本：

```sh
go run ./example/docs
```

浏览器 WASM 版本：

```sh
bash ./scripts/build-docs.sh
go run ./scripts/docsite
```

打开 `http://127.0.0.1:8080/docs/site/`。启动器获取 `tenon.wasm.gz`，通过浏览器 `DecompressionStream` 流式解压后执行。需要支持该 API 的现代浏览器。

## 内容来源

- 共享组件数据：`docs/components.js`，由 `scripts/generate_docs.py` 转换为 `example/docs/components.json`，同时供静态数据检查和 Go 嵌入使用。
- 图标：`pkg/icons` 中固定版本的 Lucide 数据；生成器只维护 Go 数据，不再生成另一套网页 UI。
- 页面：`example/docs/home.go`、`components.go`、`layout.go` 和 `app.go`。
- 部署：`scripts/build-docs.sh` 构建压缩 WASM，`.github/workflows/docs.yml` 发布到 GitHub Pages。

`docs/site/tenon.wasm*` 和 `wasm_exec.js` 是本地/CI 构建产物，不提交到版本库。仓库 Pages 已设置为 GitHub Actions 部署，目标地址为 `https://sjm1327605995.github.io/tenon/`；实际可用性仍以最新工作流和浏览器访问结果为准。

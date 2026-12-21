# LanAirApp (`mygo` 分支) — 阑山桌面新版插件市场

> 本分支为 **阑山桌面 MyGo 版（Go + TinadecUI）** 官方插件市场源，服务于 **JS (`goja`) / Wasm (`wazero`)** 双沙盒运行时与 `.lmdpkg` 插件包格式。
> 旧版 `.NET` `.laapp` 市场完整保留在 `main` 分支。

## 宿主读取地址

```
https://raw.githubusercontent.com/wwiinnddyy/LanAirApp/mygo/market/index.json
```

宿主在「设置 → 插件」中读取该索引，支持浏览、按运行时筛选（JS / Wasm）、下载并校验 SHA-256 后一键安装（重启后生效）。

## 仓库结构

```text
market/
├── index.json                       # 市场索引（由 CI 生成，请勿手改）
├── registry/official-plugins.json   # 收录名单（人工维护）
├── packages/                        # 官方托管的 .lmdpkg 插件包
├── schema/market-index.schema.json  # 索引 JSON Schema (v1.0.0)
└── tools/
    ├── indexbuilder/                # 校验 .lmdpkg 并生成 market/index.json
    └── validator/                   # 校验 market/index.json 完整性
```

## 本地生成与校验

```bash
go run ./market/tools/indexbuilder --registry market/registry/official-plugins.json --output market/index.json
go run ./market/tools/validator market/index.json
```

## 收录新插件

1. 按主仓库 `examples/plugins/` 规范编写 JS 或 Wasm 插件，根目录包含 `manifest.json`（`runtime`: `"js"` 或 `"wasm"`）与入口文件；
2. 打包为 `.lmdpkg`（标准 ZIP）放入 `market/packages/` 或提供公开 HTTPS Release 下载链接；
3. 在 `market/registry/official-plugins.json` 中追加条目并提交 PR 至 `mygo` 分支，CI 会自动校验并更新 `market/index.json`。

## 许可证

MIT

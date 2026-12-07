# ⚡ neodb-go 开发与契约约束

本文档是 `github.com/vincentchyu/neodb-go` 的长期架构记忆与工程红线，所有 AI Agent 在阅读、分析或修改本仓库前必须严格遵守。

---

## 1. 权威 OpenAPI / Swagger 契约（唯一事实源）

- **权威 OpenAPI 文档 URL**：`https://neodb.social/api/openapi.json`
- 任何新增或修改 API 端点、路径参数、Query 参数、枚举常量或响应结构体字段时，**必须**先拉取并核对 `https://neodb.social/api/openapi.json` 中的 `paths` 与 `components.schemas`，严禁凭印象猜测字段名、必填性或返回包装结构。
- 已对齐的核心契约要点：
  - `GET /api/catalog/item/{item_uuid}/similar` 返回 `RecommendationResult`（`{"data": [...], "pages": ..., "count": ...}`），兼容纯数组退化形态；
  - `ItemCategory` / `SearchableItemCategory` 覆盖 `book`、`movie`、`tv`、`movie,tv`、`music`、`game`、`podcast`、`performance`、`people`、`collection`；
  - `MarkSchema`（`ShelfRecord`）、`CollectionSchema`（`Collection`）、`Account`、`Post` 均以 OpenAPI 定义为准，并保留向后兼容字段。

---

## 2. 联邦 / ActivityPub 异构字段容错红线

NeoDB 作为联邦宇宙（Fediverse / Mastodon 兼容）节点，其 `Post`、外部站点转发与远端账号对象在实际生产 JSON 中存在同一字段呈现“数组 / 单对象 / null / 布尔”混用的情况。**严禁在 SDK 中写死单一 JSON 形态导致整页响应反序列化失败**：

1. **`Post.ext_neodb`（`tag`、`relatedWith`）**：
   - 必须使用 `FlexibleList[T]`，兼容 JSON 数组 `[...]`、单对象 `{...}` 与 `null`；禁止退回裸切片 `[]ExtNeoDBTag` / `[]ExtNeoDBRelation`。
2. **`Account.moved`**：
   - OpenAPI 中定义为 `anyOf: boolean | Account | null`，必须使用 `*AccountMoved` 自定义 `UnmarshalJSON` 同时兼容 `bool`、`*Account` 与 `null`。
3. **新增任意 Fediverse 扩展字段**时，均须按真实远端样本与 OpenAPI `anyOf` 联合类型做好容错处理。

---

## 3. 编码与测试规范

- **零第三方依赖**：`go.mod` 仅允许依赖 Go 标准库（Go 1.24+），禁止引入外部库。
- **现代 Go 风格**：遵循 Go 1.24 惯用法——优先使用 `slices`、`maps`、`cmp.Or`、泛型辅助类型、`json:",omitzero"`（用于数值/布尔/结构体/时间零值省略；字符串/切片/map 保持 `omitempty`）与 `t.Context()`。
- **注释语言**：导出类型、函数、常量以及关键内部容错逻辑的注释与错误包装信息统一使用清晰中文（阐述“为什么”）。
- **测试双轨隔离**：
  - 默认离线单元测试：`go test -v -race -count=1 ./...`（使用 `httptest.NewServer`，100% 离线确定性运行）；
  - 真网集成测试：使用 `//go:build integration` 隔离，通过 `go test -tags=integration -v -count=1 ./...` 验证真实 NeoDB 公开接口。

# neodb-go

轻量、零第三方依赖的 [NeoDB](https://neodb.social/) Go REST API 客户端，同时覆盖**免 Token 公开目录检索/专辑详情/社区评论提取**与**需 Token 的个人书影音架同步**场景。

## 特性

- **零外部依赖**：仅使用 Go 标准库（Go 1.24+），可直接嵌入任意项目。
- **公开接口开箱即用**：支持 `Search`、`GetAlbum`、`GetItemDetail`、`ListItemPosts`、`ListItemCollections`、`GetSimilarItems`、`FetchByURL`。
- **结构化中文与评论提纯**：
  - `Item.LocalizedTitleZH()` / `Item.LocalizedDescriptionZH()`：按简体中文优先序提取多语言标题与简介。
  - `Post.ExtractComment()` / `ExtractReview()` / `ExtractRating()` / `ExtractShelfStatus()`：直接从 `ext_neodb.relatedWith` 提取无 HTML 噪声的纯文本短评、Markdown 长评与 1~10 分制评分。
- **个人书影音同步**：支持 `ListMyShelf`、`ListAllMyShelf` 自动分页与 `ListUserShelf`。
- **可观测性与限速扩展**：通过 `WithHTTPClient` 注入带 OTel / Tracing 能力的 `*http.Client`，通过 `WithRequestInterval` 礼貌限速。

## 安装

```bash
go get github.com/vincentchyu/neodb-go
```

## 快速示例

### 1. 免 Token 查询专辑中文简介与社区短评

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/vincentchyu/neodb-go"
)

func main() {
	ctx := context.Background()
	client := neodb.NewClient()

	album, err := client.GetAlbum(ctx, "7VVMknuzuiYJnk9bunjO4A")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("标题:", album.LocalizedTitleZH())
	fmt.Println("简介:", album.LocalizedDescriptionZH())

	posts, err := client.ListItemPosts(ctx, album.UUID, neodb.ListPostsParams{
		Type: neodb.PostTypeComment,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range posts.Data {
		if comment := p.ExtractComment(); comment != "" {
			fmt.Printf("[%s | 赞 %d] %s\n", p.Account.Username, p.FavouritesCount, comment)
		}
	}
}
```

### 2. 带 Token 同步个人书影音架

```go
client := neodb.NewClient(
	neodb.WithToken(os.Getenv("NEODB_API_TOKEN")),
	neodb.WithRequestInterval(300*time.Millisecond),
)

records, err := client.ListAllMyShelf(ctx, neodb.ShelfComplete, neodb.CategoryMusic)
```

### 3. 注入自定义 `http.Client`（例如接入链路追踪）

```go
client := neodb.NewClient(
	neodb.WithHTTPClient(telemetry.WrapHTTPClient(&http.Client{Timeout: 8 * time.Second})),
)
```

## 测试

```bash
# 运行离线单元测试（无需网络与 Token）
go test -v -race -count=1 ./...

# 运行真实 NeoDB 公开接口集成冒烟测试（需联网）
go test -tags=integration -v -count=1 ./...
```

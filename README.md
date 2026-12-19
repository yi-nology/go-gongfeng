# go-gongfeng

腾讯工蜂（Tencent CODE / git.code.tencent.com）REST API 的 Go SDK +
面向 AI Agent 的 CLI。

> 文档来源：官方 API（https://code.tencent.com/help/api/prepare ），完整镜像
> 见 [docs/api/](docs/api/)（22 个能力域：prepare / projects / groups /
> namespaces / users / session / issues / labels / milestones / watchers /
> repositories / branches / tags / commits / commit_check / commit_review /
> releases / webhooks / merge_requests / notes / mr_review / forks）。
> 上游删过 tag 的教训同样适用于文档，镜像随仓库留存。

## 身世（lineage）

- 源起 [studyzy/gongfeng-sdk-go](https://github.com/studyzy/gongfeng-sdk-go)
  v0.6.0（官方随后删除了该 tag）；
- [zy84338719/gongfeng-sdk-go](https://github.com/zy84338719/gongfeng-sdk-go)
  按官方文档重建并修正（Release 改 ID 寻址、commit status 与 MR 路径修正、
  移除官方不存在的端点、补齐 review_events/token 等字段，带
  `GONGFENG_TOKEN` 真实环境集成测试）；
- 本仓是其收编延续：叠加 oekit 适配层（见下），作为独立组件供
  [go-git-platform](https://github.com/yi-nology/go-git-platform) 的
  Tencent Code backend 依赖；
- 2026-12-19 起 absorb [studyzy/gongfeng-cli](https://github.com/studyzy/gongfeng-cli)
  整体（嵌套模块 `cli/gongfeng`，重接本 SDK；传输层 stripTokenTransport
  hack 由 SDK 的 WithAnonymous 取代）。

## 快速上手（SDK）

```go
client, err := gongfeng.NewClient(token,
    gongfeng.WithBaseURL("https://git.code.tencent.com"), // 默认即公有云
    gongfeng.WithRetry(3),      // 可选；幂等请求自动退避重试
    gongfeng.WithLogger(myLogger), // 可选；默认 noop
)
// 20 个服务域挂在 Client 上：
mr, _, err := client.MergeRequests.CreateMergeRequest(ctx, "owner/repo",
    &gongfeng.CreateMergeRequestOptions{SourceBranch: gongfeng.Ptr("f"), TargetBranch: gongfeng.Ptr("main")})
)
```

认证：`PRIVATE-TOKEN` 头（每个请求自动携带；`WithAnonymous` 匿名模式
豁免，供 session 引导）。所有列表接口支持 `page` / `per_page` 分页，
`Response` 解析 `X-Total` / `X-Total-Pages` 等分页头。

可运行的完整示例见 [examples/quickstart](examples/quickstart/main.go)。

## 能力增强

**分页游走**——`Paginate` 依据 `X-Next-Page` 走完整个列表（50 页预算
封顶，单页失败保留已取页）：

```go
projects, err := gongfeng.Paginate(func(page int) ([]*gongfeng.Project, *gongfeng.Response, error) {
    return client.Projects.ListProjects(ctx, &gongfeng.ListProjectsOptions{
        ListOptions: gongfeng.ListOptions{Page: page, PerPage: 100},
    })
})
```

**可选重试**——`WithRetry(attempts)` 对幂等请求（GET/HEAD）的
网络错误与 429/500/502/503/504 自动指数退避（Retry-After 解析委托
oekit concurrency retry/httpx 单源，服务端建议优先，单次封顶 10s）；
写请求永不重放。默认关闭。

**错误判定**——`IsNotFound` / `IsUnauthorized` / `IsForbidden` /
`IsRateLimited` / `StatusCode(err)` 基于类型化 `*ErrorResponse` 的
errors.As 链判定，跨包装可用。

## CLI

```bash
go install github.com/yi-nology/go-gongfeng/cli/gongfeng@latest
gongfeng --help
```

面向 AI Agent 的腾讯工蜂命令行：输出 token 最小化（列表紧凑 JSON、
详情 Markdown frontmatter、`--pretty` 仅供人类）；`--help` 参考卡即唯一
权威命令参考（枚举列全值）；配置链 flag > env > `./.gongfeng.json` >
`~/.gongfeng.json`；多站点按 `git remote -v` host 自动选站（不匹配即
报错，绝不静默连错站）；`gongfeng skill init` 向 10 种 AI 工具目录写
SKILL.md。命令面覆盖 SDK 全部方法与参数（反射覆盖测试钉住）。
详见 [cli/gongfeng/README.md](cli/gongfeng/README.md)。

## 仓库布局

| 模块 | 内容 |
|---|---|
| 根（`github.com/yi-nology/go-gongfeng`） | SDK：20 服务域 143 端点 + Paginate/WithRetry/错误判定/金样面 |
| `cli/gongfeng`（`.../cli/gongfeng`，独立 go module） | 面向 AI Agent 的 CLI（cobra；依赖面 cobra/pflag/yaml/父仓 SDK） |
| `docs/api/` | 官方文档镜像（22 域）+ API 金样 `docs/api-surface.txt` |
| `examples/quickstart` | SDK 可运行示例 |

## 端点覆盖审计

以 docs/api/ 官方文档镜像为准做了端点级比对（143 个 METHOD+path）：
SDK 覆盖率 **100%**。两个已知的文档侧错误在 SDK 中按实际情况处理——
`GET projects/:id/merge_requests/:id/changed_files`（复数旧路径，官方
文档遗留；SDK 走官方当前生效的 `merge_request` 单数形态）与
`PUT …/reviews/:id/notes/note_id`（文档笔误，`note_id` 缺 `:` 占位）。

## 设计约定

- **错误**走 `github.com/oekit/pkg/errors`：保留 cause 链的包装用
  `oekiterrors.Wrap`（动态上下文进 kv），格式化构造用 stdlib
  `fmt.Errorf`（含 `%w`）；
- **日志**：`Client` 接受最小 kv 风格 `Logger` 接口（4 方法，默认 noop），
  与 `oekit/logx`、宿主工程的同构接口结构兼容，注入无需适配层；`Do` 记录
  请求 debug 行（method/path/status/耗时）与失败 error 行；
- **并发**：SDK 保持无 goroutine 的同步设计；有界并发由消费方承担
  （例如 go-git-platform 的批量原语）；
- **TLS**：默认客户端启用 TLS 1.2 + 宽密码套件（兼容部分工蜂实例的旧
  TLS 配置）；可用 `WithHTTPClient` 整体替换；
- **oagentkit 裁决**：不引入（egress SSRF 守卫会砍 self-hosted 工蜂
  实例这一合法场景；CLI 不记请求日志无脱敏消费点）。

## 验证

```bash
make check        # 根 SDK：GOWORK=off test + vet + golangci-lint
make check-cli    # CLI：GOWORK=off race + lint
make tidy         # 双模块 go mod tidy
```

CI（ubuntu+macos 双矩阵）分模块跑 build+test（GOWORK=off）。

## License

Apache-2.0（承自上游 SDK）。

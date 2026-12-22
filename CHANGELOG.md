# Changelog

All notable changes to this project are documented in this file. The format is
based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.7.4] - 2026-12-22

### Changed

- **oekit 地板随行**：`github.com/oekit/pkg` v0.85.0 → v0.86.0、
  `github.com/oekit/concurrency` v0.52.0 → v0.53.0。concurrency
  v0.53.0 删除了 `retry/httpx.ParseRetryAfter` 兼容薄转发（规范单源为
  `pkg/httpjson.ParseRetryAfter`）：`RetryAfter` 导出助手与内部退避
  解析均迁移至 `pkg/httpjson.ParseRetryAfter`（语义不变——RFC 9110 双
  形态、0 秒成立、过去时刻钳 0、坏值拒绝）；`retry/httpx` 的
  `Retryable` / `IsTransportRetryable` 判定原语继续使用。服务端行为
  零变化。

## [0.7.3] - 2026-12-20

### Added

- **`RetryAfter(err) (time.Duration, bool)` 导出助手**：从错误链的
  ErrorResponse 响应头解析 Retry-After 建议（RFC 9110 双形态，与
  WithRetry 内部退避同一解析单源）——WithRetry 关闭时消费方可据此自行
  退避，对称 StatusCode/Is* 出口面（对比 go-github 错误面设计审出的
  缺口）。go-gongfeng v0.7.2 之下不可用。
- **热路径 benchmark 基线**（bench_test.go：NewRequest 28 allocs /
  本地往返 105 / 写路径 117——分配数为稳定指标，wall time 受测试调度
  噪声影响大；首次建立，供后续优化对照）。
- `scripts/wire-audit.py`：docs/api 镜像 vs SDK 路由全量比对工具化
  （当年一次性 /tmp 脚本转正；当前基线 106 镜像端点 vs 104 SDK 路由，
  sdk-only=0，doc-only=2 条已注记文档侧笔误）。

## [0.7.2] - 2026-12-20

### Added（cli/gongfeng/v0.1.4）

- CLI `branch protect` 追加 `--allow-force-push` /
  `--code-owner-approval-required`（镜像补全面透传；flag⇔SDK-option
  覆盖不变量随 v0.7.2 新字段回绿）；`branch protect` 的 request-level
  wire 钉补 extended-fields 用例；CLI go.mod require 抬 v0.7.2。

### Changed

### Changed

- **保护分支 typed 面镜像补全**（下游 go-git-platform extras raw 面 wire
  实测在发、官方文档 PUT protect 未列的两字段按镜像补全表达力）：
  `ProtectBranchOptions` 增 `AllowForcePush` /
  `CodeOwnerApprovalRequired`（bool 指针，omitempty——服务端忽略与否
  留 live 实证 open item）；`ProtectedBranchMember` 增 `Username` /
  `Name`（响应镜像）。additive，零破坏。

## [0.7.1] - 2026-12-19

### Changed

- **oekit 深收编三连**（依赖面不变，pkg/concurrency 均已在白名单）：
  - `Time.UnmarshalJSON` 的手写 7-layout for 循环委托
    `timex.ParseFirst`（pkg #197 单源；layout 列表即服务端方言记录）；
    行为注记：解析失败错误不再携带最后一个 layout 的内层 cause（原语
    只承诺 ok 布尔）。
  - `retryable` 判定委托 `retry/httpx.Retryable`（429 + 全 5xx 服务端
    故障族，403 恒不重试）与 `IsTransportRetryable`。**行为修正**：
    ctx 取消/超时不再进入重试循环（旧实现会把调用方主动取消也重试到
    预算耗尽；现由 TestRetryStopsOnContextCancel 钉住）；501/505 纳入
    5xx 可重试族。幂等门控（仅 GET/HEAD、写请求永不重放）保持 SDK
    特有契约不变。
  - `Client.token` 迁 `secretx.SecureString`（XOR 混淆驻留，内存扫描
    缓解——上游文档点名「git provider token」即此消费形态）；公共面
    零变化。
- **地板追平**：`oekit/pkg` v0.82.0 → v0.83.0（concurrency v0.51.0
  维持 latest）；Go 地板 1.27.3 → **1.27.5**（双模块）——GO-2026-7051/
  GO-2026-7052（net/http IDNA CPU / http2 trailers CPU）修复线，
  govulncheck 双模块清零。下游迁移说明：工具链需 ≥1.27.5；MVS 零抬升
  （pkg v0.83 不高于 go-git-platform 现行地板）。

### Added

- CI 门禁强化：root/cli 双 job 各加 race 与 golangci-lint（Linux 矩阵
  v2.14.0），root 加 govulncheck（与 go-git-platform 收尾验证顺序对齐）。
- `cli/gongfeng/v0.1.3`：go 地板 1.27.5 随行（Release 产物在修复后的
  toolchain 上重建，stdlib 漏洞清零）；SDK require 维持 v0.7.0（CLI
  未消费 v0.7.1 行为修正面）。

## [0.7.0] - 2026-12-19

### Added

- **新能力域 ×3（2026-12-19 与官方 live 文档对齐吸收）**：
  - **branches +7**：`ProtectBranch`/`UnprotectBranch`（push/merge
    access_level 0/30/40，有值时覆盖 developers_can_*）、保护分支成员
    CRUD ×4（access_level 20/30/40）、`GetBranchLifecycle`（tloc 分支
    生命周期）；
  - **`Statistics`（tloc 代码行统计，新服务域）+7**：daily count/diff、
    user/lang/file diff、users/:uid drilldown ×2（文档 users/:uid 与
    users/:user_id 为占位符双拼写，同一端点）；
  - **`OAuth2`（新服务域）+3 + `WithOAuth2Token`**：`/oauth/token` 三种
    grant（authorization_code/refresh_token/client_credentials，form 表单，
    不带认证头）+ `AuthorizeURL` 授权页 URL 构造 + API 访问走
    `OAUTH-TOKEN` 头（官方 /help/oauth2「访问工蜂 Git API」节，SDK 取头
    形态不用 query 形态）；镜像新增 docs/api/oauth2.md 与 tloc.md。
- **`WithAnonymous()` 客户端选项**：允许空 token 构造客户端（工蜂 session
  引导——登录/密码换 token 是唯一合法的无凭据调用），匿名模式下请求不注入
  `PRIVATE-TOKEN` 头；非匿名空 token 仍 fail-fast。取代 CLI 侧的
  stripTokenTransport 传输层 hack。
- **`cli/gongfeng` 嵌套模块（v0.1.0，吸收 studyzy/gongfeng-cli 整体）**：
  面向 AI Agent 的腾讯工蜂 CLI——输出 token 最小化（列表紧凑 JSON/详情
  Markdown frontmatter/`--pretty` 仅供人类）、`--help` 参考卡即唯一权威
  命令参考（枚举列全值）、配置链 flag > env > `./.gongfeng.json` >
  `~/.gongfeng.json`、多站点按 `git remote -v` host 自动选站（不匹配即
  报错不静默连错站）、`skill init` 向 10 种 AI 工具目录写 SKILL.md、
  反射覆盖测试钉住「SDK 全部 option 字段 ⇔ CLI flag」；命令面覆盖
  v0.7.0 SDK 全量（branch 保护族 8 条 / stats(tloc) 族 7 条 /
  auth oauth2-token + authorize-url / 全局 `--oauth-token`）；发版走
  `cli/gongfeng/v*` 标签 + 手写发布流水线（6 二进制 + SBOM + checksums +
  provenance，`--latest=false`；OSS goreleaser 不支持 monorepo tag 剥前缀
  故不采用）。注记：`cli/gongfeng/v0.1.0`/`v0.1.1` 为仅模块版本
  （GoReleaser 两次失败后转手写流水线，无 GitHub Release 资产）。
- 仓库基建：AGENTS.md（权威规范：依赖白名单/wire 契约纪律/双模块两阶段
  发布纪律/CLI 三面同源规则）、Makefile（check/check-cli）、go.work、
  CI 双模块化（GOWORK=off 分模块）、API 金样测试
  （`docs/api-surface.txt`，147 方法面，`TestGoldenSurfaceMatches`）。

### Changed

- **Retry-After 解析委托 oekit 单源**：`retryAfter` 迁
  `oekit/concurrency/retry/httpx.ParseRetryAfter`（RFC 9110 双形态；语义
  变更一处——过去/恰为 now 的 HTTP-date 从「回落本地退避」改为「钳 0 =
  立即重试」的 RFC 口径，负数秒与溢出值仍拒绝）。
- 依赖：`oekit/concurrency` v0.51.0 新增（Retry-After 解析委托线；pkg 地板维持上游追平轮的 v0.82.0）。
- README：stale 的 `oekiterrors.Errorf` 表述修正（v0.4.0 起为 stdlib
  fmt.Errorf）；「升级上游」节删除（本仓自 2026-12-19 起为主干，不再跟随
  上游整体覆盖，上游修复按需手工收编）。

### Fixed

## [0.6.0] - 2026-11-13

### Changed（**BREAKING**：oekit/pkg 地板 v0.46.0 → v0.48.0）

- **依赖地板抬高，强制下游同步 Errorf 迁移**：v0.48.0 删除 `errors.Errorf`
  Deprecated 兼容层（上游 #401/#405 恢复件的终局退役）。本仓 4 处
  `oekiterrors.Errorf` → stdlib `fmt.Errorf` 已在 0.5.0 完成，本版是地板对齐。
  **下游要做什么**：go.mod 同步抬 `github.com/oekit/pkg v0.48.0` 并
  `go mod tidy`；仍用 `errors.Errorf` 的下游在新地板下编译红——迁移口径：
  普通格式化包装 `fmt.Errorf("...: %w", err)`，kv 结构化上下文 `errors.Wrap`。

## [0.5.0] - 2026-11-13

### Fixed

- MR 订阅三方法结构体解包修正（#7）：GET 订阅解包 `bool`、PUT 订阅/退订返回
  `(*Response, error)` 不解包 body——与 Issue 订阅面同款，服务端成功客户端不再
  报 unmarshal 错。
- CreateMRComment 请求字段 body→note（#8）：按 API 文档 `note` 字段发，评论
  正文不再静默为空。
- CommitStatus 读 state 键（#9）：json tag `status`→`state`，`Status` 字段不再
  恒空。
- Paginate 用 X-Next-Page 选页（#10）：下一页页码取响应头而非计数器自增，页码
  跳跃时不再静默漏页。
- GetCommitStatusResult 补分页入口（#11）：签名加 `opts *ListOptions`，page/
  per_page 可传。

## [0.4.0] - 2026-11-12

### Changed

- 适配 `github.com/oekit/pkg` v0.45+ 的 errors 面（issue #6）：pkg v0.45.0
  **移除 `errors.Errorf`**（BREAKING——上游「普通错误包装统一 stdlib
  fmt.Errorf("%w")，本包只留 Wrap kv/MultiError/Recovered 等 stdlib 没有
  的能力」），本仓 4 处 `oekiterrors.Errorf` 迁 stdlib `fmt.Errorf`（签名
  同型、均 ≤1 个 `%w`，Unwrap 语义不变）；`oekiterrors.New/Wrap` 用法
  保留（v0.46 仍提供）。
- 依赖地板：`github.com/oekit/pkg` v0.42.0 → **v0.46.0**（全量测试通过）。
  **迁移说明**：升级本版后 MVS 会把 pkg 抬至 ≥v0.45.0，仍引用
  `errors.Errorf` 的下游需一并迁 stdlib `fmt.Errorf`（go-git-platform
  收编轮同步进行）。

## [0.3.1] - 2026-11-11

### Changed

- 依赖升级：`github.com/oekit/pkg` v0.28.0 → v0.42.0（`go get -u ./...`，
  全量测试通过，无破坏性变更）。

### Fixed

- **Paginate 单页失败不再回滚已取回的页（issue #3）**：单页失败一支此前
  返回 `nil`，与自身 doc「已取回的页不回滚」直接相反（触及页数预算
  一支却返回部分结果，两条错误路径口径相反）。现在统一为「部分结果
  + 包装错误」：`err != nil` 时返回的 slice 是中断前已成功拉取的部分。
  `GetReleaseByTag` 同步改为先在已取回的部分里找 tag、命中即返回
  （网络抖动不再丢掉已扫到的 release——工蜂无 by-tag 端点，下游无路
  可绕）；未命中且 `err != nil` 时错误优先于 `ErrReleaseNotFound`
  上抛，调用方可区分「列表没扫完」与「扫完了但没有」。
- **backoffSleep 优先采用服务端 Retry-After（issue #4）**：旧条件
  `ra < delay` 只在服务端建议**更短**时才采用，限流窗口的常态（服务端
  要求等 3s/60s、本地退避才 200ms/400ms）下 Retry-After 被完全忽略，
  SDK 在限流窗口内持续撞墙，与注释「优先采用」相反。取舍逻辑抽为
  `retryDelay`：响应携带合法 Retry-After 时一律采用服务端建议（无论
  长短，封顶 `maxRetryDelay`），否则本地指数退避（同样封顶）。
  `retryAfter` 解析顺带支持 HTTP-date 形式（`http.ParseTime`，过去的
  日期拒绝），与姊妹仓 go-gitcode 的口径对齐。

## [0.3.0] - 2026-11-06
### Added

- `Releases.GetReleaseByTag(ctx, pid, tag)`：按 tag 取单个 Release 的语法糖
  （工蜂 wire 无 by-tag 端点，SDK 内用 `Paginate` 扫列表匹配，把下游
  GetReleaseByTag/UpdateRelease/DeleteRelease 三条统一面的「扫列表解析 ID」
  detour 收进上游共享）。命中即返回、无缓存；未命中返回哨兵
  `ErrReleaseNotFound`（`errors.Is` 可判定）。附三组单测（命中/未命中/跨页）。
- `UpdateMergeRequestOptions.AssigneeID` 字段注释显式标注：工蜂 MR 更新
  wire 只有单 `assignee_id`，多指派不可表达，防下游按 GitLab `assignee_ids`
  血统误传数组（go-git-platform 分歧台账登记的两处 wire 缺口，见 issue #1）。
## [0.2.1] - 2026-10-30

### Fixed

- **重试耗尽现按注释契约返回 `errRetryExhausted` 包装**：`WithRetry` 预算耗尽
  （开重试、最后一次失败仍属可重试类）时错误经 `oekiterrors.Wrap` 标注
  "retries exhausted" 并带 `attempts` kv——该哨兵在 v0.2.0 已写但未接线，属于
  遗漏。Wrap 保 cause 链，`IsNotFound`/`IsRateLimited` 等 errors.As 判定不受
  影响；单次尝试（默认不开重试）与 body 不可重放的提前收尾仍原样返回裸错误。

### Added

- 选项与错误面测试补齐：`WithHTTPClient`（自定义传输实挂验证）、`WithLogger`
  （注入 debug 行 + nil 回落 noop）、`ErrorResponse.Error` 文案、noop logger
  零 panic；重试耗尽断言扩到包装文案与 cause 链。覆盖率 75.9% → 76.5%（剩余
  0% 项为 noop 空函数体的统计伪影，无语句可覆盖）。
- `examples/quickstart`：可运行示例（客户端构造 / 分页游走 / 错误分类 /
  webhook 增删查改），README 快速上手已链接。

## [0.2.0] - 2026-10-30

### Added

- `Paginate[T]`：沿 `X-Next-Page` 游走完整列表（50 页预算封顶；单页失败带
  page kv 包装）。
- `WithRetry(attempts)`：幂等请求（GET/HEAD）对网络错误与 429/500/502/503/504
  指数退避重放（尊重 `Retry-After`，单次封顶 10s）；写请求与 body 不可重建的
  请求永不重放；默认关闭（1 = off），上限 5。
- 错误判定助手：`StatusCode`/`IsNotFound`/`IsUnauthorized`/`IsForbidden`/
  `IsRateLimited`，基于类型化 `*ErrorResponse` 的 errors.As 链；`retryAfter`
  解析器。
- 11 个能力测试（分页游走/封顶/错误包装、重试恢复/永不重放写/跳过 404/耗尽/
  默认关闭、错误助手、Retry-After 解析）。

## [0.1.0] - 2026-10-30

### Added

- 工蜂 REST SDK 独立组件。lineage：studyzy/gongfeng-sdk-go v0.6.0（上游已删
  tag）→ zy84338719/gongfeng-sdk-go（官方文档对齐修正 + 真实环境集成测试）→
  本组件。20 个服务域 143 个官方文档端点 100% 覆盖（审计方式见 README）。
- SDK 自有最小 kv 风格 `Logger` 接口（默认 noop）+ `WithLogger` 注入与请求
  debug/error 日志行，打断对下游 adapter 的依赖方向。
- 错误面 oekit/pkg errors（带格式构造 `Errorf`、静态 `New`）。
- 官方 API 文档镜像（22 个能力域，docs/api/）。

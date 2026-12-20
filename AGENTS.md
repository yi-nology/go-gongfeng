# AGENTS.md — go-gongfeng 权威规范

本仓是腾讯工蜂 REST API 的 Go SDK（根模块）+ 面向 AI Agent 的 CLI（嵌套
模块 cli/gongfeng）。生态惯例：oekit 系仓每仓根目录一份 AGENTS.md。
不确定 API 时以源码与测试为准：`go doc github.com/yi-nology/go-gongfeng`。

## 规则一：依赖白名单（硬规则）

根 SDK 模块只许：`github.com/oekit/pkg`、`github.com/oekit/concurrency`、
`github.com/oekit/logx`（尚未消费）+ `google/go-querystring`。**禁止引入**
上层模块（httpx/bootstrap/hertz/kitex/gorm/redis/registry 等）与
oagentkit 全矩阵——本仓是公共 SDK，依赖传递给全部下游。已裁决不引入
（勿再评估）：guardx/egress（BaseURL 由消费方控制，self-hosted 工蜂实例
是合法私网场景）、logx（自有最小 kv Logger 注入面，引 logx 会变硬依赖）、
distlock/locallock（pkg v0.84.0 #801 单机 Locker——SDK 无锁消费点：同步
设计零共享状态，批量有界并发归消费方）、kv 中立面（pkg v0.85.0 #806
Store/LocalStore——无状态客户端无 KV 面）、gopool 溢出策略/shedding
可观测（concurrency v0.52.0 #520——SDK 零 goroutine，Go/CtxGo 加
error 返回值的 BREAKING 对本仓零触达）。

三条具体规则：

1. **错误处理**：保留 cause 链的包装一律 `oekiterrors.Wrap(err, msg, kv...)`
   （动态上下文进 kv，不进消息文本）；格式化错误构造一律 stdlib
   `fmt.Errorf`（含 `%w`）。上游 pkg v0.45 已删 `errors.Errorf`
   （gongfeng#6 适配先例），禁止回迁。禁止 `%v` 包装、禁止 `_` 丢弃错误。
2. **日志**：SDK 面向自有最小 kv `Logger` 接口注入（4 方法，默认 noop），
   与 oekit/logx、宿主工程同构接口结构兼容、注入零适配。禁止新增 stdlib
   `log` / `fmt.Println` 调试输出。
3. **并发**：保持无 goroutine 同步设计（有界并发由消费方承担）；批量/
   重试只走 `WithRetry`（幂等 GET/HEAD、Retry-After 优先、写永不重放）。

## 规则二：wire 契约纪律

- `docs/api/` 镜像（22 域）是官方文档的仓内权威：SDK 路由以镜像为准做
  端点级比对；官方文档与 SDK 不一致时先实证（live 实例或官方页）再改
  SDK，并在 `docs/api/` 同步刷新镜像。
- **金样测试钉公共面**：`docs/api-surface.txt`（`TestGoldenSurfaceMatches`
  反射生成）钉 Client 全部服务域方法集；新增公共方法须重生成金样并在
  提交信息里论证；**误删公共方法即红，回补勿删金样行**。
- 平台偏离（复数/单数路径、参数名特例）在域文件注释里显式标注。

## 规则三：迭代与发布套路

- 提交信息：中文 conventional commits，版本号写在标题末尾 `（vX.Y.Z）`。
- **双模块版本线**：根 SDK 发 `vX.Y.Z`；CLI 发 `cli/gongfeng/vX.Y.Z`
  （独立发版，按自身变更节奏，不与父仓同号绑定）。
- **两阶段发布纪律**（mcp/ 同款）：CLI 的 go.mod require 必须指向**已发布**
  的父 SDK 版本；CLI 代码用到父仓新 API 时：先发父版 → 再提 require bump
  + API 适配提交 → 最后打 CLI tag。发版前对**待 tag 的 HEAD 树**跑
  `make check && make check-cli`，勿以「工作区已跑过」替代。
- CLI 发版走 GoReleaser（6 二进制 + checksums，`cli-release.yml`）。

## 规则四：仓库结构与验证陷阱

- **cli/gongfeng 是独立 go module**：根模块 `go test ./...` 不覆盖它，
  必须单独验证（`make check-cli`）。go.work 已入库承接本地协同；CI 用
  GOWORK=off 分模块验证。
- **CLI 三面同源**：参考卡（--help）、子命令 usage、SKILL.md 由同一命令
  树生成（internal/cmd/help.go）。改任何 Usage/flag 会同时影响三面，
  `（枚举：…）`标记必须列全值（这是 agent 学取值的唯一来源）。
- **SDK 每个请求参数 ⇔ CLI flag 全覆盖**：cli 的
  `TestSDKOptionFieldsHaveCLIFlags` 反射枚举 SDK option 结构体逐字段断言
  有对应 flag。SDK 新增 option 字段后**必须**同步补 CLI flag + 覆盖测试
  + `sdkOptionTypes` 清单，否则该测试红。
- 测试夹具不依赖本机 git 全局身份；live 集成测试无 `GONGFENG_TOKEN` 时
  自行跳过。
- 可能有其他会话并行开发本仓：动工前 `git status`；批量改前重新 Read。
- go.work 改动要同步 Makefile/CI 的分模块目标清单。

## 规则五：与上游的关系

- lineage：studyzy/gongfeng-sdk-go（上游删 tag）→ zy84338719 fork（文档
  对齐 + 真实环境集成测试）→ 本仓收编（2026-10-30 起）。2026-12-19 起
  **absorb studyzy/gongfeng-cli 整体**（嵌套模块 cli/gongfeng，重接本 SDK
  + WithAnonymous 取代 stripTokenTransport hack）。此后本仓为主干、不再
  跟随上游整体覆盖升级——上游修复按需手工收编（wire 断言由双侧测试钉
  住，收编前先跑本仓套件确认语义）。

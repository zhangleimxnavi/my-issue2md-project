# issue2md - Implementation Task List

> Version: 1.0 | Date: 2026-04-10
> Based on: plan.md v1.0, spec.md v1.0, constitution.md v1.0

---

## Notation

- **[P]** = 可并行执行（无依赖或仅依赖已完成的任务）
- **RED** = 编写失败测试（TDD 第一步）
- **GREEN** = 编写最小实现使测试通过（TDD 第二步）
- 依赖关系用 `→` 表示：`T1.2 → T2.1` 意味着 T2.1 依赖 T1.2 完成

---

## Phase 1: Foundation（数据结构定义）

> 目标：建立所有后续包共享的数据契约和基础设施。

### T1.1 — 更新 go.mod，添加外部依赖

- **文件**: `go.mod`, `go.sum`
- **内容**:
  - 添加 `github.com/google/go-github/v69`
  - 添加 `github.com/shurcooL/githubv4`
  - 运行 `go mod tidy`
- **依赖**: 无
- **验收**: `go build ./...` 编译通过（此时无 Go 文件，仅确保依赖可解析）

### T1.2 — 创建领域数据结构 types.go

- **文件**: `internal/github/types.go`
- **内容**: 定义 `ResourceType`, `ResourceStatus`, `User`, `ReactionGroup`, `Comment`, `Issue`, `PullRequest`, `DiscussionReply`, `Discussion` 及其常量
- **规范来源**: plan.md 第 4 节 Core Data Structures
- **依赖**: T1.1（go.mod 中的 module 路径）
- **验收**: `go vet ./internal/github/` 通过

### T1.3 — [P] [RED] 创建 parser 表格驱动测试

- **文件**: `internal/parser/parser_test.go`
- **内容**: 表格驱动测试，覆盖以下 case：
  - 标准 Issue URL → 正确解析
  - 标准 PR URL → 正确解析
  - 标准 Discussion URL → 正确解析
  - 非 GitHub 域名 → 返回错误
  - 缺少 number → 返回错误
  - 路径多余层级 → 返回错误
  - URL 带查询参数 → 正确解析（忽略参数）
- **规范来源**: spec.md AC-1（URL 识别验收标准）
- **依赖**: T1.2（`github.ResourceType` 类型定义）
- **验收**: `go test ./internal/parser/` 编译失败（因为 parser.go 尚不存在）— 这就是 RED 状态

### T1.4 — [P] [GREEN] 实现 URL 解析 parser.go

- **文件**: `internal/parser/parser.go`
- **内容**:
  - 定义 `ParsedURL` struct（Owner, Repo, Type, Number）
  - 实现 `Parse(rawURL string) (ParsedURL, error)` 函数
  - 使用标准库 `net/url` + `strconv` + `strings`
  - 所有错误使用 `fmt.Errorf` 包装
- **依赖**: T1.3（测试已存在）
- **验收**: `go test ./internal/parser/` 全部通过

### T1.5 — [P] [RED] 创建 config 表格驱动测试

- **文件**: `internal/config/config_test.go`
- **内容**: 表格驱动测试，覆盖以下 case：
  - 仅 URL → Config{URL=..., Token=""}
  - URL + output_file → Config{URL=..., OutputFile=...}
  - --enable-reactions flag → Config{EnableReactions=true}
  - --enable-user-links flag → Config{EnableUserLinks=true}
  - 所有 flags 组合
  - 缺少 URL（无位置参数）→ 返回错误
  - --help → 输出帮助信息（可用 os.Exit 拦截或检查输出）
- **依赖**: T1.1
- **验收**: 编译失败（config.go 尚不存在）— RED 状态

### T1.6 — [P] [GREEN] 实现配置加载 config.go

- **文件**: `internal/config/config.go`
- **内容**:
  - 定义 `Config` struct
  - 实现 `Load(args []string) (*Config, error)`
  - 使用标准库 `flag` 解析 flags
  - 从 `os.Getenv("GITHUB_TOKEN")` 读取 token
  - `flag.CommandLine` 方式避免全局 flag 污染
- **依赖**: T1.5
- **验收**: `go test ./internal/config/` 全部通过

### T1.7 — [P] 创建 Makefile

- **文件**: `Makefile`
- **内容**:
  - `test`: 运行 `go test ./internal/...`（排除集成测试）
  - `test-integration`: 运行 `go test -tags=integration ./internal/...`
  - `build`: 构建 `cmd/issue2md` 二进制
  - `web`: 构建 `cmd/issue2mdweb` 二进制
  - `vet`: 运行 `go vet ./...`
- **依赖**: T1.1
- **验收**: `make test` 可执行（即使无测试文件也不报错）

---

## Phase 1 依赖图

```
T1.1 (go.mod)
  ├── T1.2 (types.go)
  │     ├── T1.3 → T1.4 (parser TDD)
  │     └── (converter 和 github 的前置)
  ├── T1.5 → T1.6 (config TDD)   [P with T1.3+T1.4]
  └── T1.7 (Makefile)            [P with all above]
```

---

## Phase 2: GitHub Fetcher（API 交互逻辑）

> 目标：实现 `Fetcher` 接口，通过 httptest 模拟 GitHub API 响应进行 TDD。

### T2.1 — 创建 Client 骨架与 Fetcher 接口

- **文件**: `internal/github/client.go`
- **内容**:
  - 定义 `Fetcher` 接口（3 个方法）
  - 定义 `Client` struct（restClient, graphqlClient, httpClient 私有字段）
  - 实现 `NewClient(token string) *Client`
  - 编译期接口检查 `var _ Fetcher = (*Client)(nil)`
  - FetchIssue/FetchPullRequest/FetchDiscussion 暂为空实现，返回 `nil, nil`
- **依赖**: T1.2（types.go）, T1.1（go-github 和 githubv4 依赖）
- **验收**: `go build ./internal/github/` 通过

### T2.2 — [P] [RED] 创建 Issue 获取 httptest 测试

- **文件**: `internal/github/issue_test.go`
- **内容**: 使用 `net/http/httptest` 模拟 GitHub REST API，表格驱动覆盖：
  - 标准 Open Issue（含评论）→ 验证返回 Issue 字段完整
  - Closed Issue → Status=StatusClosed
  - Issue 无评论 → Comments 为空切片
  - 评论含已删除（author=null）→ Author.Login="[deleted]"
  - 评论含已编辑 → Edited=true
  - 评论含已隐藏 → Hidden=true
  - 多页评论 → 自动分页合并
  - 404 响应 → 返回错误
  - 速率限制 403 → 返回可识别错误
- **依赖**: T2.1
- **验收**: 编译通过但测试失败（FetchIssue 返回 nil）— RED

### T2.3 — [P] [GREEN] 实现 FetchIssue

- **文件**: `internal/github/issue.go`
- **内容**:
  - 实现 `func (c *Client) FetchIssue(ctx, owner, repo, number) (*Issue, error)`
  - 调用 `c.restClient.Issues.Get()` 获取 Issue
  - 调用 `c.restClient.Issues.ListComments()` 获取评论（自动分页）
  - 将 go-github 类型映射到我们的领域类型
  - 处理 deleted author → `User{Login: "[deleted]"}`
  - 所有错误用 `fmt.Errorf("fetch issue %s/%s#%d: %w", ...)` 包装
- **依赖**: T2.2
- **验收**: `go test ./internal/github/ -run TestFetchIssue` 通过

### T2.4 — [P] [RED] 创建 PR 获取 httptest 测试

- **文件**: `internal/github/pullrequest_test.go`
- **内容**: httptest 模拟，表格驱动覆盖：
  - 标准 Open PR + Review 评论 → 验证字段完整
  - Merged PR → Status=StatusMerged
  - Closed 但未 Merge → Status=StatusClosed
  - PR 无 Review 评论 → ReviewComments 为空
  - 404 响应 → 返回错误
- **依赖**: T2.1
- **验收**: 测试失败 — RED

### T2.5 — [P] [GREEN] 实现 FetchPullRequest

- **文件**: `internal/github/pullrequest.go`
- **内容**:
  - 实现 `func (c *Client) FetchPullRequest(ctx, owner, repo, number) (*PullRequest, error)`
  - 调用 `c.restClient.PullRequests.Get()` 获取 PR
  - 调用 `c.restClient.PullRequests.ListComments()` 获取 Review 评论
  - PR 状态映射：`state=="open"` → StatusOpen, `state=="closed" && merged` → StatusMerged, `state=="closed" && !merged` → StatusClosed
  - 错误包装
- **依赖**: T2.4
- **验收**: `go test ./internal/github/ -run TestFetchPullRequest` 通过

### T2.6 — [P] [RED] 创建 Discussion 获取 httptest 测试

- **文件**: `internal/github/discussion_test.go`
- **内容**: httptest 模拟 GraphQL 响应，表格驱动覆盖：
  - 标准 Discussion + 嵌套回复 → 验证树形结构正确
  - Discussion 含 Answer → IsAnswer=true
  - Discussion 含 Category → Category 字段正确
  - 空回复列表 → Replies 为空
  - 多层嵌套（回复的回复）→ 嵌套层级正确
  - 404 响应 → 返回错误
  - 无 Token 调用 → 返回明确错误提示需要 GITHUB_TOKEN
- **依赖**: T2.1
- **验收**: 测试失败 — RED

### T2.7 — [P] [GREEN] 实现 FetchDiscussion（GraphQL）

- **文件**: `internal/github/discussion.go`
- **内容**:
  - 定义 GraphQL 查询 struct（对应 plan.md 第 8.2 节的 query）
  - 实现 `func (c *Client) FetchDiscussion(ctx, owner, repo, number) (*Discussion, error)`
  - 调用 `c.graphqlClient.Query()` 执行 GraphQL 查询
  - 处理分页（comments 和 replies 的 pageInfo）
  - 将 GraphQL 响应映射到 `Discussion` + `DiscussionReply` 嵌套结构
  - 通过 answer ID 匹配标记 IsAnswer
  - 错误包装
- **依赖**: T2.6
- **验收**: `go test ./internal/github/ -run TestFetchDiscussion` 通过

---

## Phase 2 依赖图

```
T1.2 (types.go)
  └── T2.1 (client.go: interface + struct)
        ├── T2.2 → T2.3 (FetchIssue TDD)       [P]
        ├── T2.4 → T2.5 (FetchPullRequest TDD)  [P]
        └── T2.6 → T2.7 (FetchDiscussion TDD)   [P]
```

---

## Phase 3: Markdown Converter（转换逻辑）

> 目标：将领域数据结构转换为 YAML frontmatter + Markdown 正文。

### T3.1 — [RED] 创建 frontmatter 表格驱动测试

- **文件**: `internal/converter/frontmatter_test.go`
- **内容**: 表格驱动测试，覆盖：
  - Issue frontmatter → 验证包含 title, url, author, created_at, status, type, labels
  - PR frontmatter → 验证 type=pull_request
  - Discussion frontmatter → 验证包含 category 字段
  - 空 labels → 输出空列表
  - 多 labels → 输出列表格式
  - 特殊字符处理（标题含引号等）
- **依赖**: T1.2（领域类型定义）
- **验收**: 编译失败 — RED

### T3.2 — [GREEN] 实现 YAML frontmatter 生成

- **文件**: `internal/converter/frontmatter.go`
- **内容**:
  - 定义 frontmatter 模板（使用 `text/template`）
  - 实现 `writeFrontmatter(w io.Writer, data map[string]any) error`
  - 处理 YAML 特殊字符转义（引号、换行等）
- **依赖**: T3.1
- **验收**: `go test ./internal/converter/ -run TestFrontmatter` 通过

### T3.3 — [RED] 添加 ConvertIssue 测试用例

- **文件**: `internal/converter/converter_test.go`（新建）
- **内容**: 表格驱动测试，覆盖 spec.md AC-2 验收标准：
  - 标准 Open Issue → frontmatter + 主楼 + 评论全部正确
  - Closed Issue → status=closed
  - 无评论 → 只有主楼，无 Comments section
  - 已删除评论 → 作者显示 [deleted]
  - 已编辑评论 → 标注 (edited)
  - 已隐藏评论 → 标注 (hidden)
  - EnableReactions=true → 评论下方显示 Reactions
  - EnableReactions=false → 无 Reactions 输出
  - EnableUserLinks=true → 用户名渲染为链接
  - EnableUserLinks=false → 用户名纯文本
- **依赖**: T3.2, T1.2
- **验收**: 编译失败（ConvertIssue 不存在）— RED

### T3.4 — [GREEN] 实现 ConvertIssue

- **文件**: `internal/converter/converter.go`（新建）
- **内容**:
  - 定义 `Options` struct
  - 实现 `ConvertIssue(w io.Writer, issue *github.Issue, opts Options) error`
  - 调用 frontmatter 生成 → 标题 → 主楼 → 分割线 → 评论列表
  - 评论格式：`### Comment by {author} · {time}` + 可选标记 `(edited)` `(hidden)`
  - Reactions 格式：`👍 x3 | ❤️ x1`
  - User links：`[username](https://github.com/username)` 或纯文本
- **依赖**: T3.3
- **验收**: `go test ./internal/converter/ -run TestConvertIssue` 通过

### T3.5 — [P] [RED] 添加 ConvertPullRequest 测试用例

- **文件**: `internal/converter/converter_test.go`（追加）
- **内容**: 表格驱动测试，覆盖 spec.md AC-3：
  - 标准 Open PR → frontmatter type=pull_request + 描述 + review 评论
  - Merged PR → status=merged
  - 无 Review 评论 → 只有描述
  - Reactions 和 UserLinks 开关复用 Issue 的逻辑
- **依赖**: T3.4（converter.go 已存在，追加测试）
- **验收**: 测试失败（ConvertPullRequest 尚未实现）— RED

### T3.6 — [P] [GREEN] 实现 ConvertPullRequest

- **文件**: `internal/converter/converter.go`（追加函数）
- **内容**:
  - 实现 `ConvertPullRequest(w io.Writer, pr *github.PullRequest, opts Options) error`
  - 结构与 ConvertIssue 类似，section 标题用 "Review Comments"
  - 可提取共享的评论渲染逻辑为包内私有函数 `renderComments`
- **依赖**: T3.5
- **验收**: `go test ./internal/converter/ -run TestConvertPullRequest` 通过

### T3.7 — [P] [RED] 添加 ConvertDiscussion 测试用例

- **文件**: `internal/converter/converter_test.go`（追加）
- **内容**: 表格驱动测试，覆盖 spec.md AC-4：
  - 带嵌套回复 → Markdown 引用块（>）保持层级
  - 包含 Answer → `[Answer]` 前缀标记
  - Discussion 含分类 → frontmatter 包含 category
  - 多层嵌套（3+ 层）→ 引用块正确缩进
  - Reactions 和 UserLinks 开关
- **依赖**: T3.4
- **验收**: 测试失败 — RED

### T3.8 — [P] [GREEN] 实现 ConvertDiscussion

- **文件**: `internal/converter/converter.go`（追加函数）
- **内容**:
  - 实现 `ConvertDiscussion(w io.Writer, d *github.Discussion, opts Options) error`
  - section 标题用 "Replies"
  - 嵌套回复渲染：递归使用 `>` 引用块缩进
  - Answer 标记：`### [Answer] Comment by ...`
  - 可提取 `renderDiscussionReplies` 递归函数
- **依赖**: T3.7
- **验收**: `go test ./internal/converter/ -run TestConvertDiscussion` 通过

---

## Phase 3 依赖图

```
T1.2 (types.go)
  └── T3.1 → T3.2 (frontmatter TDD)
        └── T3.3 → T3.4 (ConvertIssue TDD)
              ├── T3.5 → T3.6 (ConvertPullRequest TDD)  [P]
              └── T3.7 → T3.8 (ConvertDiscussion TDD)   [P]
```

---

## Phase 4: CLI Assembly（命令行入口集成）

> 目标：组装所有包为可执行的 CLI 工具。

### T4.1 — [RED] 创建 CLI 集成测试

- **文件**: `internal/cli/cli_test.go`
- **内容**: 使用 httptest 模拟完整 GitHub API，端到端测试：
  - Issue URL → stdout 输出完整 Markdown
  - PR URL → stdout 输出完整 Markdown
  - Discussion URL → stdout 输出完整 Markdown
  - 无效 URL → exit code 1
  - 指定 output_file → 文件创建且内容正确
  - output_file 目录不存在 → exit code 1
  - API 404 → exit code 1 + 友好错误信息
  - API 403 速率限制 → exit code 3 + 友好错误信息
- **依赖**: T1.6（config）, T1.4（parser）, T2.3+T2.5+T2.7（fetcher）, T3.4+T3.6+T3.8（converter）
- **验收**: 编译失败 — RED

### T4.2 — [GREEN] 实现 CLI Run 函数

- **文件**: `internal/cli/cli.go`
- **内容**:
  - 定义 Exit Code 常量（0, 1, 2, 3）
  - 实现 `Run(args []string) int`
  - 调用链：`config.Load` → `parser.Parse` → `NewClient` → `Fetch*` → `Convert*` → `io.Writer`
  - 错误翻译：底层技术错误 → 用户友好信息（见 plan.md 7.3）
  - 无全局变量：所有依赖通过函数参数注入
- **依赖**: T4.1
- **验收**: `go test ./internal/cli/` 通过

### T4.3 — 创建 CLI 入口 main.go

- **文件**: `cmd/issue2md/main.go`
- **内容**: `func main() { os.Exit(cli.Run(os.Args[1:])) }`
- **依赖**: T4.2
- **验收**: `go build ./cmd/issue2md/` 成功，生成的二进制可执行

### T4.4 — [P] 创建 Web 入口骨架 main.go

- **文件**: `cmd/issue2mdweb/main.go`
- **内容**: 最小化骨架，使用 `net/http`：
  - `GET /` → 返回输入表单页面
  - `POST /convert` → 调用 parser + fetcher + converter，返回 Markdown
  - HTML 模板暂用内联字符串（web/templates 和 web/static 留空）
  - 复用 internal 层的所有包
- **依赖**: T4.2
- **验收**: `go build ./cmd/issue2mdweb/` 成功

---

## Phase 4 依赖图

```
T1.4 (parser) + T1.6 (config) + T2.* (github) + T3.* (converter)
  └── T4.1 → T4.2 (cli TDD)
                ├── T4.3 (cmd/issue2md main)
                └── T4.4 (cmd/issue2mdweb main)  [P]
```

---

## Summary

| Phase | 任务数 | RED 任务 | GREEN 任务 | 其他 | 可并行组 |
|-------|--------|----------|------------|------|----------|
| Phase 1 | 7 | 2 | 2 | 3 | T1.3+T1.4 ∥ T1.5+T1.6 ∥ T1.7 |
| Phase 2 | 7 | 3 | 3 | 1 | T2.2+T2.3 ∥ T2.4+T2.5 ∥ T2.6+T2.7 |
| Phase 3 | 8 | 4 | 4 | 0 | T3.5+T3.6 ∥ T3.7+T3.8 |
| Phase 4 | 4 | 1 | 1 | 2 | T4.3 ∥ T4.4 |
| **Total** | **26** | **10** | **10** | **6** | |

### 关键路径（Critical Path）

```
T1.1 → T1.2 → T2.1 → T2.2 → T2.3 → T4.1 → T4.2 → T4.3
                                       ↑
              T1.3 → T1.4 ─────────────┤
              T1.5 → T1.6 ─────────────┤
              T2.4 → T2.5 ─────────────┤
              T2.6 → T2.7 ─────────────┤
              T3.1 → T3.2 → T3.3 → T3.4┘
```

最短完成路径约 8 个串行步骤，其余可通过并行加速。

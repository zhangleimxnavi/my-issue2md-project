# issue2md - Technical Implementation Plan

> Version: 1.0 | Date: 2026-04-10 | Status: Active
> Based on: spec.md v1.0, api-sketch.md v1.0, constitution.md v1.0

---

## 1. Technical Context

### 1.1 Technology Stack

| 层面 | 选型 | 说明 |
|------|------|------|
| 语言 | Go >= 1.21 | go.mod 已声明 `go 1.21.13` |
| CLI 解析 | 标准库 `flag` | 不引入 cobra/urfave |
| GitHub REST API | `google/go-github` (v69+) | 用于 Issue/PR 数据获取 |
| GitHub GraphQL API | `shurcooL/githubv4` | 用于 Discussion 数据获取（go-github 不覆盖 Discussion） |
| Markdown 生成 | 标准库 `text/template` + 手写 | 不引入第三方 Markdown 库 |
| Web 框架 | 标准库 `net/http` | 不引入 Gin/Echo |
| 数据存储 | 无 | 所有数据通过 API 实时获取 |

### 1.2 Spec Amendment

原 `spec.md` 第 8 节"Dependency Constraints"中禁止第三方 GitHub API 客户端库。现修正为：

> **允许引入** `google/go-github` 和 `shurcooL/githubv4`。
> **理由**：这两个库是 GitHub 官方推荐的 Go 客户端，可大幅降低 REST/GraphQL API 的调用复杂度，避免手写 HTTP 请求和分页逻辑。两者均为轻量级库，不违背"最小依赖"精神。

**其余约束不变**：仍禁止 Gin/Echo 等 Web 框架、cobra 等 CLI 框架。

---

## 2. Constitutionality Review（合宪性审查）

逐条对照 `constitution.md`，确认本方案合规性，并标记偏差。

### 第一条：简单性原则

| 条款 | 审查结论 |
|------|----------|
| 1.1 YAGNI | **合规**。仅实现 spec.md 中定义的功能，不做超前设计 |
| 1.2 标准库优先 | **有偏差，已授权**。引入 `go-github` + `githubv4` 取代手写 HTTP，由产品需求明确指定 |
| 1.3 反过度工程 | **合规**。包之间通过 struct 通信；接口仅在架构解耦需要时引入（见第 5 节） |

### 第二条：测试先行铁律

| 条款 | 审查结论 |
|------|----------|
| 2.1 TDD 循环 | **合规**。每个包的开发流程：先写失败测试 → 实现 → 重构 |
| 2.2 表格驱动 | **合规**。所有单元测试采用 Table-Driven 风格 |
| 2.3 拒绝 Mocks | **合规**。`parser`/`converter` 纯函数测试；`github` 包使用 `httptest.Server` 模拟 API 响应（非 interface mock） |

### 第三条：明确性原则

| 条款 | 审查结论 |
|------|----------|
| 3.1 错误处理 | **合规**。所有错误使用 `fmt.Errorf("...: %w", err)` 包装向上传递 |
| 3.2 无全局变量 | **合规**。所有状态通过函数参数或 struct 字段注入 |

---

## 3. Project Structure (Detailed)

```
issue2md/
├── cmd/
│   ├── issue2md/              # CLI 入口
│   │   └── main.go            # func main() { os.Exit(cli.Run(os.Args[1:])) }
│   └── issue2mdweb/           # Web 入口（预留骨架）
│       └── main.go
├── internal/
│   ├── config/                # 配置管理
│   │   ├── config.go          # Config struct, Load()
│   │   └── config_test.go
│   ├── parser/                # URL 解析
│   │   ├── parser.go          # Parse(), ParsedURL, ResourceType
│   │   └── parser_test.go
│   ├── github/                # GitHub API 交互
│   │   ├── client.go          # Client struct, NewClient(), Fetcher interface
│   │   ├── issue.go           # FetchIssue() 实现
│   │   ├── pullrequest.go     # FetchPullRequest() 实现
│   │   ├── discussion.go      # FetchDiscussion() 实现（GraphQL）
│   │   ├── types.go           # 领域数据结构: Issue, PullRequest, Discussion, Comment...
│   │   ├── client_test.go     # 集成测试（需 GITHUB_TOKEN）
│   │   └── client_http_test.go # httptest 单元测试
│   ├── converter/             # Markdown 转换
│   │   ├── converter.go       # ConvertIssue/PR/Discussion, Options
│   │   ├── frontmatter.go     # YAML frontmatter 生成
│   │   ├── converter_test.go
│   │   └── frontmatter_test.go
│   └── cli/                   # CLI 胶水层
│       ├── cli.go             # Run() 主入口
│       └── cli_test.go
├── web/
│   ├── templates/             # Web HTML 模板（预留）
│   └── static/                # 静态资源（预留）
├── specs/                     # 设计文档
├── Makefile
├── go.mod
├── go.sum
├── CLAUDE.md
└── constitution.md
```

### 3.1 Package Responsibility Matrix

| 包 | 单一职责 | 依赖 | 被依赖 |
|------|------|------|------|
| `config` | 解析 flags + 环境变量 | 标准库 `flag`, `os` | `cli` |
| `parser` | GitHub URL → 结构化数据 | 标准库 `net/url`, `strconv`, `strings` | `cli` |
| `github` | GitHub API 数据获取 | `go-github`, `githubv4`, 领域类型 | `cli` |
| `converter` | 领域类型 → Markdown | `github`（仅类型）, 标准库 `text/template`, `io` | `cli` |
| `cli` | 组装调用链 | `config`, `parser`, `github`, `converter` | `cmd/issue2md` |

### 3.2 依赖方向（严格单向）

```
cmd/issue2md/main.go
    └── internal/cli
            ├── internal/config       （无 internal 依赖）
            ├── internal/parser       （无 internal 依赖）
            ├── internal/github       （无 internal 依赖，仅依赖外部库）
            └── internal/converter    （依赖 github/types.go 的数据结构）
```

**规则**：`github` 和 `converter` 互不调用对方代码。它们通过 `types.go` 中定义的 struct 进行数据传递。

---

## 4. Core Data Structures

所有领域数据结构定义在 `internal/github/types.go`，作为 `github` 包和 `converter` 包之间的数据契约。

```go
package github

import "time"

// --- 值类型 ---

// ResourceType 表示 GitHub 资源类型。
type ResourceType int

const (
    ResourceIssue ResourceType = iota
    ResourcePullRequest
    ResourceDiscussion
)

func (t ResourceType) String() string

// ResourceStatus 表示资源的生命周期状态。
type ResourceStatus string

const (
    StatusOpen     ResourceStatus = "open"
    StatusClosed   ResourceStatus = "closed"
    StatusMerged   ResourceStatus = "merged"
    StatusAnswered ResourceStatus = "answered"
)

// --- 实体类型 ---

// User 表示 GitHub 用户摘要。
type User struct {
    Login string // GitHub 用户名
}

// ReactionGroup 表示一种 reaction 类型及其计数。
// 对应 GitHub GraphQL 中的 ReactionGroup。
type ReactionGroup struct {
    Content string // THUMBS_UP, THUMBS_DOWN, LAUGH, HOORAY, CONFUSED, HEART, ROCKET, EYES
    Count   int
}

// Comment 表示一条评论（Issue 评论或 PR Review 评论）。
type Comment struct {
    Author    User
    CreatedAt time.Time
    Body      string
    Edited    bool   // 是否被编辑过
    Deleted   bool   // 作者是否已删除（GitHub 标记）
    Hidden    bool   // 是否被隐藏/折叠（Minimized）
    Reactions []ReactionGroup
}

// Issue 表示一个 GitHub Issue 的完整数据。
type Issue struct {
    Title     string
    URL       string
    Author    User
    CreatedAt time.Time
    Status    ResourceStatus // open, closed
    Labels    []string
    Body      string
    Comments  []Comment
}

// PullRequest 表示一个 GitHub Pull Request 的完整数据。
type PullRequest struct {
    Title          string
    URL            string
    Author         User
    CreatedAt      time.Time
    Status         ResourceStatus // open, closed, merged
    Labels         []string
    Body           string
    ReviewComments []Comment // Review 级别评论（非行内）
}

// DiscussionReply 表示 Discussion 中的一条回复。
// 通过 Replies 字段实现树形嵌套结构。
type DiscussionReply struct {
    Author    User
    CreatedAt time.Time
    Body      string
    Edited    bool
    IsAnswer  bool              // 是否被标记为最佳回答
    Replies   []DiscussionReply // 子回复（嵌套）
    Reactions []ReactionGroup
}

// Discussion 表示一个 GitHub Discussion 的完整数据。
type Discussion struct {
    Title     string
    URL       string
    Author    User
    CreatedAt time.Time
    Status    ResourceStatus // open, closed, answered
    Category  string
    Body      string
    Replies   []DiscussionReply
}
```

### 4.1 数据结构字段与 Spec 映射

| Spec 要求字段 | 数据结构 | 字段 |
|------|------|------|
| 标题 | `Issue.Title` / `PullRequest.Title` / `Discussion.Title` | `string` |
| 作者 | `*.Author.Login` | `User.Login` |
| 创建时间 | `*.CreatedAt` | `time.Time`（输出时格式化为 ISO 8601） |
| 状态 | `*.Status` | `ResourceStatus` |
| 标签 | `*.Labels` | `[]string` |
| URL | `*.URL` | `string` |
| 分类 (Discussion) | `Discussion.Category` | `string` |
| 评论/回复 | `*.Comments` / `*.Replies` | `[]Comment` / `[]DiscussionReply` |
| Reactions | `Comment.Reactions` / `DiscussionReply.Reactions` | `[]ReactionGroup` |
| 已编辑 | `Comment.Edited` / `DiscussionReply.Edited` | `bool` |
| 已删除 | `Comment.Deleted` | `bool` |
| 已隐藏 | `Comment.Hidden` | `bool` |
| 最佳回答 | `DiscussionReply.IsAnswer` | `bool` |

---

## 5. Interface Design

### 5.1 `internal/github` — Fetcher Interface

引入接口的核心动机：**让 `cli` 和 `converter` 不依赖具体 HTTP 实现细节**，便于使用 `httptest.Server` 进行可靠的单元测试。

```go
package github

import "context"

// Fetcher 定义了从 GitHub 获取数据的能力。
// 具体实现由 Client 提供，测试中可替换为基于 httptest 的 fake。
type Fetcher interface {
    // FetchIssue 获取指定 Issue 及其所有评论（按时间正序，自动分页）。
    FetchIssue(ctx context.Context, owner, repo string, number int) (*Issue, error)

    // FetchPullRequest 获取指定 PR 及其 Review 评论。
    // 不获取 diff、commits、行内评论。
    FetchPullRequest(ctx context.Context, owner, repo string, number int) (*PullRequest, error)

    // FetchDiscussion 获取指定 Discussion 及其嵌套回复。
    // 使用 GraphQL API v4。
    FetchDiscussion(ctx context.Context, owner, repo string, number int) (*Discussion, error)
}
```

**实现类**：

```go
package github

import (
    "context"
    "net/http"

    githubapi "github.com/google/go-github/v69/github"
    "github.com/shurcooL/githubv4"
)

// Client 实现 Fetcher 接口。
// 封装 REST Client (go-github) 和 GraphQL Client (githubv4)。
type Client struct {
    restClient    *githubapi.Client  // Issue, PR
    graphqlClient *githubv4.Client   // Discussion
    httpClient    *http.Client       // 底层 HTTP client（用于自定义超时等）
}

// NewClient 创建 GitHub API 客户端。
// token 为空时使用匿名模式（60次/小时限制）。
// token 非空时使用认证模式（5000次/小时限制）。
func NewClient(token string) *Client

// 编译期检查：确保 Client 实现了 Fetcher 接口。
var _ Fetcher = (*Client)(nil)
```

### 5.2 `internal/converter` — Converter Functions

`converter` 包不需要接口——它是一组纯函数，输入领域 struct，输出 Markdown 文本。这符合宪法 1.3（简单的函数优于复杂的接口）。

```go
package converter

import (
    "io"

    "github.com/zhangleimxnavi/issue2md/internal/github"
)

// Options 控制 Markdown 输出的可选行为。
type Options struct {
    EnableReactions bool
    EnableUserLinks bool
}

// ConvertIssue 将 Issue 转换为 Markdown 并写入 w。
// 输出 = YAML frontmatter + 正文（主楼 + 评论）。
func ConvertIssue(w io.Writer, issue *github.Issue, opts Options) error

// ConvertPullRequest 将 PullRequest 转换为 Markdown 并写入 w。
func ConvertPullRequest(w io.Writer, pr *github.PullRequest, opts Options) error

// ConvertDiscussion 将 Discussion 转换为 Markdown 并写入 w。
// 嵌套回复通过 Markdown 引用块（>）保持层级缩进。
func ConvertDiscussion(w io.Writer, discussion *github.Discussion, opts Options) error
```

### 5.3 `internal/parser` — Parse Function

纯函数，无状态，无接口需要。

```go
package parser

// ParsedURL 保存从 GitHub URL 中提取的结构化信息。
type ParsedURL struct {
    Owner  string
    Repo   string
    Type   github.ResourceType
    Number int
}

// Parse 解析 GitHub URL 并返回结构化结果。
func Parse(rawURL string) (ParsedURL, error)
```

### 5.4 `internal/config` — Load Function

```go
package config

// Config 保存工具运行时的所有配置。
type Config struct {
    Token           string // 从环境变量 GITHUB_TOKEN 读取
    URL             string // 位置参数：GitHub URL
    OutputFile      string // 位置参数：输出文件路径（可选）
    EnableReactions bool   // Flag: --enable-reactions
    EnableUserLinks bool   // Flag: --enable-user-links
}

// Load 从命令行参数和环境变量加载配置。
// args 通常为 os.Args[1:]。
func Load(args []string) (*Config, error)
```

### 5.5 `internal/cli` — Run Function

```go
package cli

// Run 是 CLI 工具的主入口函数。
// 完整调用链：Load config → Parse URL → Fetch data → Convert to Markdown → Write output。
// 返回 exit code：0=成功, 1=一般错误, 2=网络错误, 3=速率限制。
func Run(args []string) int
```

---

## 6. Implementation Sequence (TDD)

按照依赖关系的拓扑序，从叶子包开始实现。每个包严格遵循 **Red-Green-Refactor** 循环。

### Phase 1: 基础层（无外部依赖）

| 步骤 | 包 | 内容 | 测试策略 |
|------|------|------|------|
| 1.1 | `parser` | URL 解析与类型识别 | 表格驱动，纯函数测试 |
| 1.2 | `config` | Flags 解析 + 环境变量读取 | 表格驱动，构造不同 args 组合 |
| 1.3 | `github/types` | 领域数据结构定义 | 无需单独测试（纯 struct） |

### Phase 2: 数据获取层（依赖外部 API）

| 步骤 | 包 | 内容 | 测试策略 |
|------|------|------|------|
| 2.1 | `github` | `Client` + `Fetcher` 接口 + REST (Issue) | httptest 模拟 API 响应 |
| 2.2 | `github` | PR 获取（REST） | httptest 模拟 |
| 2.3 | `github` | Discussion 获取（GraphQL） | httptest 模拟 GraphQL 响应 |
| 2.4 | `github` | 分页处理、错误处理 | 边界测试 |

### Phase 3: 转换层（依赖领域类型）

| 步骤 | 包 | 内容 | 测试策略 |
|------|------|------|------|
| 3.1 | `converter` | YAML frontmatter 生成 | 表格驱动：构造 struct → 验证输出字符串 |
| 3.2 | `converter` | Issue → Markdown | 表格驱动，覆盖空评论/已删除/已编辑/Reactions 开关 |
| 3.3 | `converter` | PR → Markdown | 同上 |
| 3.4 | `converter` | Discussion → Markdown（含嵌套） | 验证引用块层级和 [Answer] 标记 |

### Phase 4: 组装层（依赖所有包）

| 步骤 | 包 | 内容 | 测试策略 |
|------|------|------|------|
| 4.1 | `cli` | `Run()` 主流程集成 | httptest 全链路模拟 |
| 4.2 | `cmd/issue2md` | `main.go` | 手动端到端测试 |

---

## 7. Error Handling Strategy

### 7.1 错误包装规范

所有包内部错误必须使用 `fmt.Errorf` 包装，提供调用链上下文：

```go
// parser/parser.go
func Parse(rawURL string) (ParsedURL, error) {
    u, err := url.Parse(rawURL)
    if err != nil {
        return ParsedURL{}, fmt.Errorf("parse url: %w", err)
    }
    // ...
    return ParsedURL{}, fmt.Errorf("unsupported url: %q, expected github.com/{owner}/{repo}/{type}/{number}", rawURL)
}
```

```go
// github/client.go
func (c *Client) FetchIssue(ctx context.Context, owner, repo string, number int) (*Issue, error) {
    issue, _, err := c.restClient.Issues.Get(ctx, owner, repo, number)
    if err != nil {
        return nil, fmt.Errorf("fetch issue %s/%s#%d: %w", owner, repo, number, err)
    }
    // ...
}
```

### 7.2 Exit Code 映射

```go
// cli/cli.go
const (
    ExitSuccess     = 0
    ExitError       = 1 // 一般错误（URL 无效、参数错误、文件写入失败）
    ExitNetwork     = 2 // 网络错误（DNS 失败、连接超时）
    ExitRateLimited = 3 // API 速率限制
)
```

### 7.3 用户友好错误信息

`cli.Run()` 负责将底层技术错误翻译为用户可读信息：

| 底层错误 | 用户看到的输出 |
|------|------|
| URL 无法解析 | `Error: invalid GitHub URL "xxx". Please provide a valid URL like https://github.com/{owner}/{repo}/issues/{number}` |
| 404 Not Found | `Error: resource not found. Please check the URL is correct and the repository is public.` |
| 403 Rate Limited | `Error: GitHub API rate limit exceeded. Set GITHUB_TOKEN environment variable to increase the limit.` |
| 网络超时 | `Error: network timeout. Please check your internet connection.` |
| 输出目录不存在 | `Error: cannot write to "xxx": directory does not exist.` |

---

## 8. GitHub API Interaction Details

### 8.1 REST API（Issue & PR）

使用 `google/go-github`：

| 资源 | API 调用 | 说明 |
|------|------|------|
| Issue | `Issues.Get()` | 获取 Issue 元数据 + 描述 |
| Issue 评论 | `Issues.ListComments()` | 自动分页，按时间正序 |
| PR | `PullRequests.Get()` | 获取 PR 元数据 + 描述 |
| PR Review 评论 | `PullRequests.ListComments()` | Review 级别评论 |

**PR 状态映射**：

| go-github 字段 | 我们的 ResourceStatus |
|------|------|
| `State == "open"` | `StatusOpen` |
| `State == "closed" && Merged == true` | `StatusMerged` |
| `State == "closed" && Merged == false` | `StatusClosed` |

### 8.2 GraphQL API（Discussion）

`go-github` 不支持 Discussion。使用 `shurcooL/githubv4` 直接查询 GraphQL API。

核心查询结构（示意）：

```graphql
query($owner: String!, $repo: String!, $number: Int!) {
  repository(owner: $owner, name: $repo) {
    discussion(number: $number) {
      title
      url
      author { login }
      createdAt
      answer { id }
      category { name }
      body
      comments(first: 100) {
        pageInfo { hasNextPage endCursor }
        nodes {
          author { login }
          createdAt
          body
          isAnswer
          replies(first: 50) {
            nodes {
              author { login }
              createdAt
              body
              isAnswer
              # ... recursive
            }
          }
        }
      }
    }
  }
}
```

**注意**：GraphQL 需要认证 token。匿名模式下的 Discussion 获取需要验证是否可行——如果不可行，应在错误信息中明确提示用户设置 `GITHUB_TOKEN`。

---

## 9. Test Strategy Summary

| 包 | 测试类型 | 框架/工具 | 运行命令 |
|------|------|------|------|
| `parser` | 单元测试（表格驱动） | `testing` | `go test ./internal/parser/` |
| `config` | 单元测试（表格驱动） | `testing` | `go test ./internal/config/` |
| `github` | 单元测试（httptest 模拟） | `testing` + `net/http/httptest` | `go test ./internal/github/` |
| `github` | 集成测试（真实 API） | `testing` + build tag `//go:build integration` | `go test -tags=integration ./internal/github/` |
| `converter` | 单元测试（表格驱动） | `testing` | `go test ./internal/converter/` |
| `cli` | 集成测试 | `testing` + `httptest` | `go test ./internal/cli/` |

**集成测试隔离**：集成测试使用 `//go:build integration` 构建标签，默认 `make test` 不执行，需显式 `make test-integration` 运行。这避免了 CI 环境中因缺少 `GITHUB_TOKEN` 导致测试失败。

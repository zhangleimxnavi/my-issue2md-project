# API Sketch - Internal Packages Interface Design

> Version: 1.0 | Date: 2026-04-09
> 本文档描述 `internal/` 下各包对外暴露的核心接口与函数签名，作为后续开发的参考契约。

---

## 设计原则

1. **包之间通过数据结构（struct）通信，不通过接口（interface）** — 遵循宪法"反过度工程"原则，MVP 阶段使用具体类型。
2. **依赖方向单向**：`cli` → `parser` + `github` + `converter` + `config`。`converter` 和 `github` 互不依赖，它们通过数据结构耦合。
3. **所有函数接受 `context.Context` 作为第一个参数**（网络调用场景），便于超时控制和取消。
4. **错误一律向上返回，由调用方决定如何处理**。

---

## 依赖关系图

```
cmd/issue2md (main)
    └── internal/cli
            ├── internal/config
            ├── internal/parser
            ├── internal/github
            └── internal/converter
                    │
                    └── (依赖 github 包的数据结构定义)

cmd/issue2mdweb (main)
    └── internal/cli (复用) 或直接组合 parser + github + converter
```

---

## 1. `internal/parser` — URL 解析与类型识别

职责：解析 GitHub URL，提取 owner / repo / type / number。

```go
package parser

// ResourceType 表示 GitHub 资源类型。
type ResourceType int

const (
    Issue ResourceType = iota
    PullRequest
    Discussion
)

// String 返回资源类型的可读名称。
func (t ResourceType) String() string

// ParsedURL 保存从 GitHub URL 中提取的结构化信息。
type ParsedURL struct {
    Owner  string
    Repo   string
    Type   ResourceType
    Number int
}

// Parse 解析 GitHub URL 并返回结构化结果。
//
// 支持的格式:
//   - https://github.com/{owner}/{repo}/issues/{number}
//   - https://github.com/{owner}/{repo}/pull/{number}
//   - https://github.com/{owner}/{repo}/discussions/{number}
//
// 如果 URL 无法识别，返回错误。
func Parse(rawURL string) (ParsedURL, error)
```

### 测试要点

- 表格驱动：输入 → 期望输出（正确的 ParsedURL 或 错误）
- 覆盖：标准格式、缺少 number、非 GitHub 域名、路径多余层级

---

## 2. `internal/github` — GitHub API 交互

职责：封装 GitHub REST API（Issue/PR）和 GraphQL API（Discussion）的调用，返回统一的数据结构。

### 2.1 数据结构

```go
package github

import "time"

// ResourceStatus 表示资源的生命周期状态。
type ResourceStatus string

const (
    StatusOpen    ResourceStatus = "open"
    StatusClosed  ResourceStatus = "closed"
    StatusMerged  ResourceStatus = "merged"
)

// User 表示 GitHub 用户。
type User struct {
    Login string
}

// Reaction 表示一条评论上的 Reactions 统计。
type Reaction struct {
    TotalCount int
    Content    string // e.g. "THUMBS_UP", "HEART", "HOORAY", etc.
    Count      int
}

// Comment 表示一条评论。
type Comment struct {
    Author      User
    CreatedAt   time.Time
    Body        string
    Edited      bool
    Deleted     bool
    Hidden      bool
    Reactions   []Reaction // 仅在启用 reactions 时填充
}

// Issue 表示一个 GitHub Issue。
type Issue struct {
    Title     string
    URL       string
    Author    User
    CreatedAt time.Time
    Status    ResourceStatus
    Labels    []string
    Body      string
    Comments  []Comment
}

// PullRequest 表示一个 GitHub Pull Request。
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

// DiscussionReply 表示 Discussion 中的一条回复，支持嵌套。
type DiscussionReply struct {
    Author    User
    CreatedAt time.Time
    Body      string
    Edited    bool
    IsAnswer  bool
    Replies   []DiscussionReply // 子回复（嵌套）
    Reactions []Reaction
}

// Discussion 表示一个 GitHub Discussion。
type Discussion struct {
    Title     string
    URL       string
    Author    User
    CreatedAt time.Time
    Status    ResourceStatus // open, closed, answered (用 "answered" 表示)
    Category  string
    Body      string
    Replies   []DiscussionReply
}
```

### 2.2 Client 与核心函数

```go
package github

import "context"

// Client 封装了与 GitHub API 的所有交互。
// 通过 NewClient 创建，Token 可为空字符串（匿名模式）。
type Client struct {
    // 私有字段：http.Client, token 等
    // 不导出实现细节。
}

// NewClient 创建一个新的 GitHub API 客户端。
// token 为空时使用匿名模式（受 60次/小时 限制）。
func NewClient(token string) *Client

// FetchIssue 获取指定 Issue 及其所有评论。
// 评论按创建时间正序排列，自动处理分页。
func (c *Client) FetchIssue(ctx context.Context, owner, repo string, number int) (*Issue, error)

// FetchPullRequest 获取指定 PR 及其 Review 评论。
// 仅获取 Review 级别评论，不获取行内评论和 diff。
func (c *Client) FetchPullRequest(ctx context.Context, owner, repo string, number int) (*PullRequest, error)

// FetchDiscussion 获取指定 Discussion 及其嵌套回复。
// 使用 GitHub GraphQL API。
func (c *Client) FetchDiscussion(ctx context.Context, owner, repo string, number int) (*Discussion, error)
```

### 测试要点

- 集成测试优先（宪法 2.3），使用真实 GitHub API + `GITHUB_TOKEN`
- 可选：使用 `httptest.Server` 模拟 API 响应进行单元测试
- 覆盖：匿名模式速率限制、404 处理、私有仓库错误、分页获取

---

## 3. `internal/converter` — 数据转换为 Markdown

职责：将 `github` 包的数据结构转换为 Markdown 文本。与数据获取完全解耦。

```go
package converter

import (
    "io"

    "my-issue2md-project/internal/github"
)

// Options 控制 Markdown 输出的可选行为。
type Options struct {
    EnableReactions bool
    EnableUserLinks bool
}

// ConvertIssue 将 Issue 转换为 Markdown 并写入 w。
// 输出包含 YAML frontmatter + 正文。
func ConvertIssue(w io.Writer, issue *github.Issue, opts Options) error

// ConvertPullRequest 将 PullRequest 转换为 Markdown 并写入 w。
func ConvertPullRequest(w io.Writer, pr *github.PullRequest, opts Options) error

// ConvertDiscussion 将 Discussion 转换为 Markdown 并写入 w。
// 嵌套回复通过 Markdown 引用块（>）保持层级结构。
func ConvertDiscussion(w io.Writer, discussion *github.Discussion, opts Options) error
```

### 测试要点

- 表格驱动：构造 `github.Issue` / `github.PullRequest` / `github.Discussion` 实例 → 期望的 Markdown 字符串
- 覆盖：空评论、被删除评论、编辑标记、Reactions 开关、用户链接开关、嵌套回复层级

---

## 4. `internal/config` — 配置管理

职责：管理所有外部配置（环境变量、CLI flags 解析结果）。

```go
package config

// Config 保存工具运行时的所有配置。
type Config struct {
    // GitHub Token，从环境变量 GITHUB_TOKEN 读取。
    // 可为空（匿名模式）。
    Token string

    // 目标 GitHub URL。
    URL string

    // 输出文件路径。为空时输出到 stdout。
    OutputFile string

    // 可选功能开关。
    EnableReactions bool
    EnableUserLinks bool
}

// Load 从命令行参数和环境变量加载配置。
// 如果参数不合法，返回错误。
func Load(args []string) (*Config, error)
```

---

## 5. `internal/cli` — 命令行接口

职责：胶水层，组装 parser → github → converter 的调用链。

```go
package cli

// Run 是 CLI 工具的主入口。
// 调用链：Load config → Parse URL → Fetch data → Convert to Markdown → Write output。
// 返回 exit code（0=成功, 1=一般错误, 2=网络错误, 3=速率限制）。
func Run(args []string) int
```

---

## 6. 数据流示意

```
用户输入 URL
    │
    ▼
┌─────────┐
│  parser  │  Parse(url) → ParsedURL{owner, repo, type, number}
└────┬────┘
     │
     ▼
┌─────────┐
│  github  │  根据 ParsedURL.Type 调用对应 Fetch 方法
│  Client  │  → *Issue | *PullRequest | *Discussion
└────┬────┘
     │
     ▼
┌───────────┐
│ converter  │  将数据结构转换为 Markdown
│            │  → 写入 io.Writer (stdout 或 file)
└───────────┘
```

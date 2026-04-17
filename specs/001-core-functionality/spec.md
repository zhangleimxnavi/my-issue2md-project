# issue2md - Core Functionality Specification

> Version: 1.0 | Status: Draft | Date: 2026-04-09

---

## 1. Overview

`issue2md` 是一个 Go 语言编写的命令行工具，用于将 GitHub Issue、Pull Request 和 Discussion 转换为结构化的 Markdown 文件，以便离线阅读和归档讨论过程。

---

## 2. User Stories

### US-1: CLI 用户归档 Issue
> 作为一个开发者，我想通过一条命令将 GitHub Issue 转为 Markdown 文件，以便离线阅读和归档。

### US-2: CLI 用户归档 PR 讨论过程
> 作为一个开发者，我想将 PR 的描述和 Review 评论导出为 Markdown，以便回顾 PR 的讨论过程（不需要代码 diff）。

### US-3: CLI 用户归档 Discussion
> 作为一个开发者，我想将 GitHub Discussion 导出为 Markdown，并保留嵌套回复结构和标记"最佳回答"，以便完整还原讨论脉络。

### US-4: 管道集成
> 作为一个重度 CLI 用户，我想将输出重定向到其他工具（如 `less`、`pandoc`），以便灵活地后处理 Markdown 内容。

### US-5: 未来 Web 版用户（预留）
> 作为一个 Web 用户，我希望未来能通过浏览器提交 URL 并下载 Markdown 文件。（注：本 spec 不涉及 Web 版实现，但架构设计需为此预留解耦空间。）

---

## 3. Functional Requirements

### FR-1: URL 自动识别与解析

| 编号 | 需求 | 优先级 |
|------|------|--------|
| FR-1.1 | 工具接受一个 GitHub URL 作为位置参数，自动解析其类型（Issue / PR / Discussion） | P0 |
| FR-1.2 | 支持的 URL 格式（MVP）： | |
| | - Issue: `https://github.com/{owner}/{repo}/issues/{number}` | P0 |
| | - PR: `https://github.com/{owner}/{repo}/pull/{number}` | P0 |
| | - Discussion: `https://github.com/{owner}/{repo}/discussions/{number}` | P0 |
| FR-1.3 | 对于无法识别的 URL，输出清晰的错误信息并退出（exit code 1） | P0 |
| FR-1.4 | 用户不需要手动指定类型 | P0 |

### FR-2: CLI 接口

```
issue2md [flags] <url> [output_file]
```

**位置参数：**
| 参数 | 必填 | 说明 |
|------|------|------|
| `<url>` | 是 | GitHub Issue / PR / Discussion 的完整 URL |
| `[output_file]` | 否 | 输出文件路径。不提供则输出到 stdout |

**Flags：**
| Flag | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `--enable-reactions` | bool | false | 在评论下方显示 Reactions 统计 |
| `--enable-user-links` | bool | false | 将用户名渲染为指向其 GitHub 主页的链接 |
| `--help` | - | - | 显示帮助信息 |
| `--version` | - | - | 显示版本信息 |

### FR-3: GitHub API 认证

| 编号 | 需求 | 优先级 |
|------|------|--------|
| FR-3.1 | 通过环境变量 `GITHUB_TOKEN` 传入 Personal Access Token（可选） | P0 |
| FR-3.2 | 不提供 Token 时，使用匿名请求（受 GitHub API 速率限制：60 次/小时） | P0 |
| FR-3.3 | 提供 Token 时，速率限制提升至 5000 次/小时 | P0 |
| FR-3.4 | 仅支持公有仓库。遇到私有仓库的资源时，输出明确的权限错误信息 | P0 |

### FR-4: 数据获取与内容提取

#### FR-4.1: Issue

| 字段 | 说明 |
|------|------|
| 标题 | Issue 标题 |
| 作者 | Issue 创建者的 GitHub 用户名 |
| 创建时间 | ISO 8601 格式 |
| 状态 | Open / Closed |
| 标签 (Labels) | 所有标签名称 |
| 主楼内容 | Issue 描述（GitHub Flavored Markdown） |
| 评论 | 所有评论，按创建时间正序排列 |

#### FR-4.2: Pull Request

| 字段 | 说明 |
|------|------|
| 标题 | PR 标题 |
| 作者 | PR 创建者的 GitHub 用户名 |
| 创建时间 | ISO 8601 格式 |
| 状态 | Open / Closed / Merged |
| 标签 (Labels) | 所有标签名称 |
| 主楼内容 | PR 描述（不包含 diff 和 commit 历史） |
| Review 评论 | Review 级别的评论，按创建时间正序排列 |

> **明确排除**：代码 diff、commit 列表、行内 review 评论。MVP 仅关注"讨论过程"。

#### FR-4.3: Discussion

| 字段 | 说明 |
|------|------|
| 标题 | Discussion 标题 |
| 作者 | Discussion 创建者的 GitHub 用户名 |
| 创建时间 | ISO 8601 格式 |
| 状态 | Open / Closed / Answered |
| 分类 (Category) | Discussion 所属分类名称 |
| 主楼内容 | Discussion 描述 |
| 回复 | 保留嵌套结构，按创建时间正序排列 |
| 最佳回答 | 通过视觉标记区分 Answer 与普通回复 |

> **注意**：Discussion 使用 GitHub GraphQL API，与 Issue/PR 的 REST API 不同。

### FR-5: 评论边缘情况处理

| 编号 | 场景 | 处理方式 | 优先级 |
|------|------|----------|--------|
| FR-5.1 | 被删除的评论 | 保留，显示作者为 `[deleted]` | P0 |
| FR-5.2 | 被编辑过的评论 | 显示最新内容，标注 `(edited)` | P0 |
| FR-5.3 | 被隐藏/折叠的评论 (Minimized) | 包含在输出中，标注 `(hidden)` | P0 |
| FR-5.4 | 大量评论（数百条） | 全部获取，不做数量截断 | P0 |
| FR-5.5 | 评论排序 | 统一按创建时间**正序**排列 | P0 |

### FR-6: 输出格式

详见第 7 节"输出格式示例"。

**图片/附件**：保留原始 GitHub 图片 URL，不下载到本地。

### FR-7: 可选功能（通过 Flag 控制）

| Flag | 激活行为 |
|------|----------|
| `--enable-reactions` | 在主楼和每条评论下方显示 Reactions 统计，格式如：`👍 x5  🎉 x3` |
| `--enable-user-links` | 将所有用户名渲染为 Markdown 链接，指向 `https://github.com/{username}` |

---

## 4. Non-Functional Requirements

### NFR-1: 架构与解耦

| 编号 | 需求 | 说明 |
|------|------|------|
| NFR-1.1 | 分层架构 | 数据获取层（fetcher）与格式化层（formatter）严格分离，为未来 Web 版复用 |
| NFR-1.2 | 标准库优先 | 使用 Go 标准库 `net/http` 进行 HTTP 请求，不引入第三方 HTTP 框架 |
| NFR-1.3 | 最小依赖 | 除 Go 标准库外，仅允许引入必须的库（如 CLI flag 解析） |

### NFR-2: 错误处理

| 编号 | 需求 | 说明 |
|------|------|------|
| NFR-2.1 | 显式错误处理 | 所有错误必须被显式处理，使用 `fmt.Errorf("...: %w", err)` 包装 |
| NFR-2.2 | 友好的错误信息 | 错误信息面向最终用户，包含可操作的提示（如"请检查 URL 是否正确"） |
| NFR-2.3 | Exit Code 规范 | 成功: 0, 一般错误: 1, 网络错误: 2, API 速率限制: 3 |

### NFR-3: 性能

| 编号 | 需求 |
|------|------|
| NFR-3.1 | 单个 Issue/PR 的转换应在 5 秒内完成（不含极端评论数量的情况） |

---

## 5. Acceptance Criteria

### AC-1: URL 识别

| Case | 输入 | 期望结果 |
|------|------|----------|
| AC-1.1 | `https://github.com/golang/go/issues/12345` | 正确识别为 Issue，提取 owner=`golang`, repo=`go`, number=`12345` |
| AC-1.2 | `https://github.com/golang/go/pull/12345` | 正确识别为 PR |
| AC-1.3 | `https://github.com/cli/cli/discussions/1234` | 正确识别为 Discussion |
| AC-1.4 | `https://example.com/not-github` | 输出错误信息，exit code 1 |
| AC-1.5 | `https://github.com/golang/go` (缺少 number) | 输出错误信息，exit code 1 |

### AC-2: Issue 转换

| Case | 场景 | 期望结果 |
|------|------|----------|
| AC-2.1 | 标准 Open Issue | YAML frontmatter 包含 title, author, created_at, status=open, labels, url；正文包含主楼内容和评论 |
| AC-2.2 | Closed Issue | frontmatter 中 status=closed |
| AC-2.3 | Issue 无评论 | 正文只有主楼内容，无评论区 |
| AC-2.4 | Issue 含被删除的评论 | 评论作者显示为 `[deleted]` |

### AC-3: PR 转换

| Case | 场景 | 期望结果 |
|------|------|----------|
| AC-3.1 | 标准 Open PR | frontmatter 中 type=pull_request；正文包含描述和 review 评论 |
| AC-3.2 | Merged PR | frontmatter 中 status=merged |
| AC-3.3 | PR 无 review 评论 | 正文只有描述 |

### AC-4: Discussion 转换

| Case | 场景 | 期望结果 |
|------|------|----------|
| AC-4.1 | 带嵌套回复的 Discussion | 回复保留缩进层级结构 |
| AC-4.2 | 包含最佳回答的 Discussion | Answer 回复带有视觉标记（如 `[Answer]`） |
| AC-4.3 | Discussion 包含分类信息 | frontmatter 中包含 category 字段 |

### AC-5: Flags

| Case | 输入 | 期望结果 |
|------|------|----------|
| AC-5.1 | `issue2md <url>` | 输出中不包含 Reactions，用户名为纯文本 |
| AC-5.2 | `issue2md --enable-reactions <url>` | 评论下方显示 Reactions 统计 |
| AC-5.3 | `issue2md --enable-user-links <url>` | 用户名渲染为 `[username](https://github.com/username)` |

### AC-6: 输出

| Case | 场景 | 期望结果 |
|------|------|----------|
| AC-6.1 | 不指定 output_file | Markdown 输出到 stdout |
| AC-6.2 | 指定 output_file | Markdown 写入指定文件，文件名由用户决定 |
| AC-6.3 | 指定 output_file 但目录不存在 | 输出错误信息，exit code 1 |

---

## 6. Out of Scope (MVP)

以下功能明确**不在** MVP 范围内：

- 批量处理多个 URL
- GitLab / Gitee 等其他平台支持
- 私有仓库支持
- 图片/附件下载到本地
- Web 服务版本
- PR 的代码 diff 和 commit 历史
- PR 的行内 review 评论

---

## 7. Output Format Example

### 7.1 Issue 示例

````markdown
---
title: "net/http: consider adding Client.Timeout for default transport"
url: https://github.com/golang/go/issues/12345
author: gopher-dev
created_at: 2025-03-15T10:30:00Z
status: closed
type: issue
labels:
  - proposal
  - NeedsDecision
---

# net/http: consider adding Client.Timeout for default transport

**Posted by gopher-dev on 2025-03-15**

This is the issue body content in GitHub Flavored Markdown.

It can contain code blocks:

```go
client := &http.Client{Timeout: 10 * time.Second}
```

And images:

![diagram](https://user-images.githubusercontent.com/123/diagram.png)

---

## Comments

### Comment by reviewer-1 · 2025-03-15T11:00:00Z *(edited)*

This looks like a good proposal. Some thoughts:

- We should consider backward compatibility
- The default value needs careful consideration

👍 x3 | ❤️ x1

### Comment by [deleted] · 2025-03-15T12:00:00Z

This comment was deleted by its author.

### Comment by contributor-2 · 2025-03-16T09:00:00Z

I've implemented a prototype, please take a look.
````

### 7.2 Pull Request 示例

````markdown
---
title: "net/http: add Client.Timeout support"
url: https://github.com/golang/go/pull/12346
author: gopher-dev
created_at: 2025-03-20T08:00:00Z
status: merged
type: pull_request
labels:
  - release-soon
---

# net/http: add Client.Timeout support

**Posted by gopher-dev on 2025-03-20**

This PR adds timeout support to the default HTTP client transport.

## Summary

- Adds `Timeout` field to `http.Client`
- Updates default transport configuration

---

## Review Comments

### Comment by maintainer-1 · 2025-03-20T10:00:00Z

LGTM! Just one nit on the documentation.

### Comment by maintainer-2 · 2025-03-21T14:00:00Z

This looks good. Merging now.
````

### 7.3 Discussion 示例

````markdown
---
title: "What's the best approach for HTTP client timeouts?"
url: https://github.com/golang/go/discussions/100
author: learner-dev
created_at: 2025-04-01T09:00:00Z
status: answered
type: discussion
category: Q&A
---

# What's the best approach for HTTP client timeouts?

**Posted by learner-dev on 2025-04-01**

I'm new to Go and wondering about the best way to handle HTTP client timeouts.

---

## Replies

### Comment by expert-1 · 2025-04-01T09:30:00Z *(edited)*

The recommended approach is to use `context.WithTimeout`:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
req = req.WithContext(ctx)
```

👍 x10 | 🎉 x3

### Comment by expert-2 · 2025-04-01T10:00:00Z

I wrote a blog post about this topic, you might find it helpful.

> **expert-1** replied:
>
> Great blog post! One thing I'd add is to always set a deadline on the context.
>
> 👍 x2

### [Answer] Comment by maintainer-1 · 2025-04-01T11:00:00Z

The canonical way is:

```go
client := &http.Client{
    Timeout: 10 * time.Second,
}
```

See the docs for more details.

🎉 x15 | ❤️ x5
````

---

## 8. Dependency Constraints

根据项目宪法（简单性原则）：

| 允许 | 不允许 |
|------|--------|
| Go 标准库 | 第三方 Web 框架 |
| `flag` 标准库进行 CLI 解析 | 重量级 CLI 框架（如 cobra） |
| `net/http` 直接调用 GitHub API | 第三方 GitHub API 客户端库（如 go-github） |

> **说明**：MVP 阶段直接使用 `net/http` 调用 GitHub REST/GraphQL API，保持最小依赖。如果后续版本复杂度增加，再评估是否引入轻量级辅助库。

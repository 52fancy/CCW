# CCW

> **C**laude **C**ode **W**eb —— 把本地 `claude` CLI 包成可视化 Web 工作台的本地工具。

单 Go 二进制 + 内嵌 Vue 3 前端 + SQLite，运行时无需 Node.js 与任何外部服务。
管理员登录后，在浏览器里与本地 `claude` CLI 对话：结构化的消息流、工具卡片、diff、
审批面板、文件树、Git / PR、执行轨迹、模型管理、技能 / MCP / 插件市场，全部收在一个可执行文件里。

---

## 1. 功能一览

| 模块 | 能力 |
| --- | --- |
| 主对话区 | 结构化渲染：用户气泡、思考块、工具卡片（Bash 命令块 / Edit 行级 diff / Write / 结果）、Markdown、结果用量条、审批面板；**不做终端模拟** |
| 右侧栏 | 「文件」懒加载文件树 + 只读预览（文本 / 图片 / PDF，带越界与符号链接防护）；「Git」面板；「轨迹」时间线 |
| Git / PR | 暂存 / 取消暂存 / 放弃修改、提交、分支切换、提交图与提交详情、托管工作树（`.claude/worktrees/<名>` 分支 `ccw/<名>`）、`gh` 的 PR 列表 / 详情 / diff / 评审 / 合并（强制 `--match-head-commit`） |
| 执行轨迹 | 一轮对话一条时间线，模型请求 / 工具调用 / 子代理 / 事件四条泳道；只画真实观测到的时间戳，空隙不填、不插值 |
| 模型管理 | 23 家 Anthropic 兼容预置提供商；保存后自动拉取模型列表；逐对话配置提供商 / 模型 / 推理档位 / 上下文窗口 / 最大输出 |
| 权限 / 审批 | 会话内实时切换权限模式（default / acceptEdits / auto / plan / bypassPermissions）；跳过权限需 `--allow-dangerously-skip-permissions` 能力开关，root 身份下不可用（自动回落 default）；审批经 stdio 回传（允许 / 始终允许 / 拒绝） |
| 插件能力 | 技能（SKILL.md）管理、MCP 管理、插件市场（登记仓库并 `git clone --depth 1` 安装） |
| 附件与队列 | 图片以 base64 进消息、其它文件以路径引用；附件按 SHA-256 内容寻址存盘；忙碌时消息进入本地可编辑队列（最多 8 条），`Ctrl/⌘+Enter` 立刻插话 |
| 对话持久化 | 所有对话 / 消息 / 设置 / 提供商 / 登录态存 SQLite（WAL），刷新或换设备可恢复；未决审批刷新后仍可继续处理 |

---

## 2. 快速开始

### 依赖

- **Go 1.27.5+**（`go.mod` 声明 `go 1.27.5`；纯 Go 构建，无需 CGO）
- **claude CLI**（Claude Code，已在 PATH，或用 `-bin` 指定）
- 仅构建前端时需要 **Node.js 22+**（运行时不需要）
- 可选：`git`（Git 面板）、`gh`（PR 评审 / 合并）

### 构建

```bash
git clone https://github.com/<YOUR NAME>/ccw.git
cd ccw

# 一键：构建前端（输出到 web/dist）→ 编译嵌入前端的单二进制
make build            # 产物：bin/ccw（Windows 为 bin/ccw.exe）

# 或手动
cd web && npm install && npm run build && cd ..
go build -trimpath -ldflags "-s -w -X main.version=1.0.0" -o bin/ccw .
```

> 前端为 Vue 3 + Vite 8 + Tailwind CSS v4 + TypeScript，构建产物由
> `embed.go` 的 `//go:embed all:web/dist` 打进二进制。

### 运行

```bash
./bin/ccw.exe                       # 默认 127.0.0.1:18600，数据目录 ~/.config/ccw
./bin/ccw.exe -addr 0.0.0.0:8080 -config D:/ccw-data -bin claude.cmd -home D:/claude-home
```

首次使用无需配置任何账号：直接打开服务地址，页面会自动进入「首次使用：设置管理员账号与密码」，
填好用户名与密码（至少 8 位）后提交即可直接进入工作台 —— 账号只保存在数据目录下的 `ccw.db` 中，
不会上传到任何地方。之后可在「设置 → 账户」修改密码（修改后需重新登录）。
如果忘记了密码，停止服务后删除数据目录下的 `ccw.db`，下次启动会重新进入初始化页面（注意会同时清空全部对话与设置）。

### 命令行参数

| 参数 | 说明 | 默认 |
| --- | --- | --- |
| `-addr` | 监听地址 | `127.0.0.1:18600` |
| `-config` | 数据目录（SQLite、附件、插件、上传目录） | `~/.config/ccw` |
| `-bin` | claude 可执行文件（Windows 上可以是 `claude.cmd`，程序会自动经 `cmd.exe` 包装） | `claude` |
| `-home` | 传给 claude 的 HOME / 配置目录 | `<数据目录>/claude` |
| `-tls-cert` | HTTPS 证书文件（PEM，需与 `-tls-key` 同时指定） | 空（不启用 HTTPS） |
| `-tls-key` | HTTPS 私钥文件（PEM，需与 `-tls-cert` 同时指定） | 空（不启用 HTTPS） |

### 子命令

```bash
ccw                          # 启动 Web 服务
ccw version                  # 版本
```

---

## 3. 与 claude CLI 的对接方式

每个对话对应一个 `claude` 子进程（按需拉起，空闲回收），协议为 NDJSON 双向流：

```
claude -p --input-format stream-json --output-format stream-json --verbose \
       --permission-prompt-tool stdio --include-partial-messages \
       [--model ...] [--effort ...] [--permission-mode ...] \
       [--resume <session-id> | --session-id <uuid>] \
       --mcp-config <每次会话生成的配置> --strict-mcp-config \
       [--add-dir ...] [--plugin-dir ...]
```

关键约定（与参考项目一致，均为踩坑后的硬规则）：

1. **必须先发 `control_request {subtype: "initialize"}`**，CLI 在握手前不输出任何字节；握手成功前的用户消息先入队。
2. **`--permission-prompt-tool stdio` 必带**，否则需要审批的工具会被 fail-closed 静默拒绝，`can_use_tool` 永远不会到达前端。
3. `control_response` 的 `request_id` 在 `response.request_id` 里，`control_request` 的在顶层。
4. 未知控制子类型一律回 `unsupported_request`，避免 CLI 挂等。
5. `--include-partial-messages` 的增量是**整段替换语义**，前端按 message_start / content_block_delta / message_stop 组装，落库只存最终助手消息。
6. 推理档位没有运行时控制请求：改 effort 或换提供商时，以**同一会话 ID** 关闭进程并在下一条消息 `--resume` 重开。
7. 进程环境：剔除继承的 `ANTHROPIC_*`、`CLAUDECODE`、`CLAUDE_CODE_*` 等，按当前提供商精确注入 `ANTHROPIC_BASE_URL` / `ANTHROPIC_API_KEY`（或 `ANTHROPIC_AUTH_TOKEN`）/ `ANTHROPIC_MODEL` 等，避免官方凭据泄漏给第三方中转。

落库结构：

- 助手消息 `kind=message`，`payload = {model, blocks:[{type:text|thinking|tool_use}...]}`（按内容哈希去重）
- 工具结果 `kind=tool_result`，`payload.results[{tool_use_id, content, is_error, ...}]`
- 回合结果 `kind=result`，记录 `durationMs / costUsd / usage`，用于用量统计与结果条
- 流式增量只推送不落库

---

## 4. 目录结构

```
ccw/
├── main.go                     # 入口：子命令、首次运行种子数据（默认工作区 / 内置插件）、服务启动
├── embed.go                    # //go:embed all:web/dist，内嵌前端构建产物
│
├── agent_manager.go            # 会话 Manager：按需拉起 / 复用 / 空闲回收、排队
├── agent_session.go            # 单个 claude 会话状态机、审批与流式事件
├── agent_process.go            # claude 命令行参数与环境变量拼装
├── agent_proc_unix.go          # Unix 进程属性
├── agent_proc_windows.go       # Windows cmd.exe 包装（.cmd/.bat 启动）
├── agent_protocol.go           # stream-json 协议帧构造与解析
├── auth.go                     # PBKDF2-SHA256 密码、会话 token（只存 SHA-256）
├── config.go                   # 配置（命令行参数）与默认路径
├── fsapi.go                    # 路径解析与越界防护、目录列表、文本/二进制预览
├── git.go                      # git 状态/差异/提交/分支/日志/工作树、gh PR 操作
├── hub.go                      # WebSocket 广播中心
├── mcpcfg.go                   # MCP 配置读写合并、会话级 --mcp-config 生成
├── providers.go                # 23 家预置提供商与模型列表拉取
├── skills.go                   # SKILL.md 读写与校验
├── timeline.go                 # 执行轨迹（轮次 × 四泳道）
├── store.go                    # SQLite 打开与迁移、设置、工作区
├── store_conv.go               # 对话与消息存取
├── store_entities.go           # 提供商、附件、插件
├── store_users.go              # 用户与登录会话
├── server.go                   # HTTP 路由、鉴权中间件
├── server_ws.go                # WebSocket 端点
├── server_helpers.go           # JSON 响应、ID 生成等辅助
├── server_handlers_auth.go     # 登录 / 登出 / 改密
├── server_handlers_conv.go     # 对话、消息、审批、模型选择
├── server_handlers_fs.go       # 文件树、预览、原始文件
├── server_handlers_git.go      # Git 与 PR
├── server_handlers_misc.go     # 提供商、设置、技能、MCP、插件、用量
│
├── web/                        # Vue 3 + Vite + Tailwind v4 + TypeScript 前端
│   ├── src/                    # 单层扁平目录（无子目录）：App.vue / Sidebar.vue / ...
│   │   ├── store.ts            # reactive 全局状态与 WS 事件归约
│   │   └── styles.css          # 设计令牌（浅色 / 深色、字号阶梯、代码块、Markdown）
│   └── dist/                   # 前端构建产物（vite build 生成，不入库，供 go:embed 打包）
│
├── LICENSE                     # MIT
└── Makefile
```

SQLite 表：`users`、`auth_sessions`、`settings`、`workspaces`、`conversations`、`messages`
（主键 `(conversation_id, seq)`，自增序号在事务内分配）、`providers`、
`attachments`、`plugins`。连接串开启 WAL、`busy_timeout=8000`、外键，单连接写入避免竞态。

---

## 5. 各模块要点

### 5.1 权限与审批

- 权限模式：`default` / `acceptEdits` / `auto` / `plan` / `bypassPermissions`，会话中通过 `set_permission_mode` 实时切换，CLI 以 `system/status` 回报后前端更新。
- 选择 `bypassPermissions` 时启动参数带 `--allow-dangerously-skip-permissions`（能力开关），界面上有二次确认。
- 审批流：CLI 发 `control_request{can_use_tool}` → 落为待审批事件 → 前端渲染审批面板（参数 JSON 高亮、Bash 命令块、Edit 行级 diff）→ 回 `control_response{allow|deny}`；「始终允许」可携带 `permission_suggestions` 的 `updatedPermissions`。
- 未决审批存于会话内存，`GET /api/conversations/{id}` 会带 `pending`，刷新页面后可继续处理。

### 5.2 模型管理

- 23 家预置：Anthropic、DeepSeek、Moonshot、通义千问、MiniMax、小米、智谱、BigModel、硅基流动、阶跃星辰、百川、腾讯混元、百度千帆、讯飞星火、商汤 SenseNova、OpenRouter、Vercel AI Gateway、Cloudflare、GitHub Copilot、Fireworks、OpenCode、AnyRouter、AiHubMix。
- 模型列表自动拉取：`GET {root}/v1/models?limit=1000`（官方用 `x-api-key`，中转多要求 `Authorization: Bearer`，401 时自动换另一种重试）。
- 逐对话配置：输入框左下角的模型菜单分两级（提供商 / 模型、推理档位），另有上下文窗口与最大输出上限；未选时回落到「设置 → 新对话默认模型」或 `claude` 自身默认。
- API Key 只写不回显：更新时留空表示保持原值，界面只显示掩码。

### 5.3 执行轨迹

- 每轮 = 一条用户文本消息到下一个用户文本消息之前；四条泳道：模型请求、工具调用、子代理、事件。
- 每个片段只有真实的 `start`/`end`（消息 / 工具卡片 / 子代理消息的落库时间戳）；没有结束事件的片段在轮末标记 `cancelled`，`end` 取最后观测到的时间。
- 前端把该轮所有片段的 `[min(start), max(end)]` 作为横轴，按真实起止定位条形；**没有事件的时间段保持空白**，不做估算补齐。

### 5.4 技能 / MCP / 插件

- 技能：`SKILL.md` 管理，用户级写入 `~/.claude/skills/<名>/SKILL.md`，项目级写入 `<工作目录>/.claude/skills/<名>/SKILL.md`；名称限 `[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}`，界面显示 frontmatter 的 description。
- MCP：读取 `~/.claude.json` 与项目 `.mcp.json` 的 `mcpServers`，支持增删与停用（停用名单存 `settings.mcpDisabled`）；每个会话合并「用户级 + 项目级」（项目级同名覆盖用户级）写入 `<数据目录>/mcp/<会话ID>.json`，用 `--mcp-config ... --strict-mcp-config` 启动，**不会改动用户原有配置文件**（保存用户级时只更新 `mcpServers` 字段并保留其它键）。
- 插件市场：预置 4 个条目（anthropics/skills、modelcontextprotocol/servers、obra/superpowers、upstash/context7），可自行登记仓库；安装 = `git clone --depth 1` 到 `<数据目录>/plugins/<名>`，已安装的插件目录以 `--plugin-dir` 传给 claude。

### 5.5 附件与队列

- 附件上传 `POST /api/attachments`（multipart，总大小上限 64MB），按 SHA-256 去重存于 `<数据目录>/attachments/<前2位>/<sha>_<文件名>`。
- 发送时图片（png/jpeg/gif/webp）内联为 base64 image 块（≤8MB），其它文件以路径引用方式写进消息文本，让 claude 自己用 Read 工具读取。
- 对话忙碌（`busy`/`starting`）时新消息进入本地队列（localStorage 持久化，可编辑 / 删除，最多 8 条），会话回到 `idle` 自动发出队首；`Ctrl/⌘+Enter` 立即以 `priority: now` 插话。

---

## 6. 安全设计

- **管理员登录**：密码 PBKDF2-SHA256（120,000 次迭代，随机盐），常量时间比较；登录失败对不存在的用户也做一次假校验。会话 Cookie `ccw_session` 为 `HttpOnly` + `SameSite=Lax`（7 天），数据库只存 token 的 SHA-256；修改密码后其它会话全部失效。WebSocket 额外接受 `?token=`（供不便设置 Cookie 的脚本客户端）。
- **接口鉴权**：除 `/api/auth/login`、`/api/auth/setup`、`/api/auth/me` 外所有 `/api/*` 都需要有效会话；WS 同源校验。
- **目录授权**：对话、文件树、Git 操作、项目级 MCP / 技能、附件目录都必须位于已添加的工作区内（`workspaces` 表），否则 403。
- **路径穿越**：`ResolvePath`（fsapi.go）先解析符号链接再 `filepath.Rel` 判断是否仍在根内；预览模式限制为文本与栅格图 / PDF，原始字节响应带 `Content-Security-Policy: sandbox; default-src 'none'; img-src 'self'`。
- **命令注入**：Git 全部走系统 `git` 参数数组（不经过 shell），路径参数前加 `--` 语义并拒绝以 `-` 开头的路径；PR 评审 / 合并必须携带 `headSha`，用 `--match-head-commit` 防止对已更新分支的误操作；工作树移除只允许 `.claude/worktrees` 下的托管目录。
- **首次初始化**：没有任何用户时 `/api/auth/me` 返回 `needsSetup: true`，前端自动进入初始化页；`POST /api/auth/setup` 只在用户表为空时可成功一次（互斥锁串行化校验），用户名不能含空白 / 控制字符且不超过 64 字，密码 8–256 位，成功后直接签发会话 Cookie；之后该接口返回 409，未登录访问业务接口仍为 401。

---

## 7. 已知边界与设计取舍

- **单管理员**：只有 `users` 表里一个管理员账号，WS 事件对所有已登录连接全量广播；不支持多租户。
- **PR 仅 GitHub**：评审 / 合并通过 `gh` 实现；未接 `glab`（GitLab MR）。未安装 `gh` 时面板会明确提示。
- **用量口径**：只统计经 CCW 保存的 `result` 事件里的 `cost_usd` / `usage`，不包含终端里直接使用 claude 的部分；第三方中转可能不上报成本。
- **执行轨迹是观测值**：只有收到的事件才有时间区间；没有开始/结束配对的片段在轮末标为未结束（`cancelled`），不会臆造结束时间。
- **不做终端模拟**：主对话区只渲染结构化消息 / 工具卡片 / diff / 审批面板，Bash 命令以绿色命令块展示。
- **界面一致性**：CSS 变量（浅色 / 深色）、圆角（20px / 14px）、阴影、左侧 280px 侧栏与 64px 折叠轨道、56px 顶栏、20px 圆角输入卡、聊天字号 `--chat-font-size` 阶梯均照搬参考项目；初始化页、登录页与设置弹窗等新增界面沿用同一套令牌。

---

## 8. 许可证

本项目基于 [MIT 许可证](LICENSE) 开源，欢迎提 Issue / PR。

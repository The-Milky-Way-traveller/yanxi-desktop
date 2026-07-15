# yanxipro

**Tauri + Go + Vue 3** — 基于 yanxi-single 模块化架构的 AI 编码助手桌面应用。

## 架构

```
yanxipro/
├── cmd/
│   └── yanxipro-backend/     ← Go HTTP API 入口（Tauri sidecar）
├── source/
│   ├── modules/              ← yanxi-single 模块
│   │   ├── config/           ← 配置管理（viper + YAML）
│   │   ├── db/               ← SQLite 数据库
│   │   ├── pubsub/           ← 事件总线
│   │   ├── message/          ← 消息模型
│   │   ├── session/          ← 会话管理
│   │   ├── history/          ← 文件历史
│   │   ├── permission/       ← 审批流
│   │   ├── llm/              ← LLM 提供者
│   │   ├── tools/            ← Agent 工具集
│   │   ├── mcpclient/        ← MCP 客户端
│   │   ├── agent/            ← Agent 编排器
│   │   └── api/              ← HTTP API 服务
│   ├── main/                 ← yanxi-single 网关路由
│   └── project-memory/       ← ADR、经验、约定
├── frontend/                 ← Vue 3 + Vite + TypeScript
├── src-tauri/                ← Tauri v2 Rust 壳
└── .yanxi/                   ← yanxi-single 索引
```

## 技术栈

| 层 | 技术 |
|---|------|
| 窗口 | Tauri v2 (Rust) |
| 后端 | Go 1.26 (HTTP API) |
| 前端 | Vue 3 + Vite + TypeScript + Pinia |
| 模块管理 | yanxi-single MCP (12 tools) |

## 开发

```bash
# 启动 Go 后端
cd cmd/yanxipro-backend && go run . --port 8000

# 启动前端开发服务器
cd frontend && npm run dev

# 构建 Go 后端
go build -o src-tauri/binaries/yanxipro-backend.exe ./cmd/yanxipro-backend/

# 完整 Tauri 构建
cd src-tauri && cargo build
```

## yanxi-single 工具

```bash
# 发现所有模块
module_discover(project_dir=".", lazy=true)

# 读取模块 skill
module_skill_read(module="api")

# 验证模块
module_validate(module="config")

# 生成 AI explain
aiexplain_generate(project_dir=".")
```

## 模块依赖图

```
config ──┬── llm ──→ agent
         ├── tools ──→ agent
         └── mcpclient ──→ agent, api

db ──┬── message ──→ api
     ├── session ──→ api
     └── history ──→ agent

permission ──→ agent
pubsub (standalone)

api ─── agent + session + message + db + config + mcpclient
```

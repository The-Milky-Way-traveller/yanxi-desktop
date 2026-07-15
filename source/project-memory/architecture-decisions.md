# Architecture Decisions

## ADR-001: 技术栈 — Tauri + Go

**日期**: 2026-07-13
**状态**: accepted

### 背景
yanxi-desktop 原使用 Wails v2 (Go native) 构建。需要更灵活的前端生态和更好的跨平台体验。

### 决策
- **前端壳**: Tauri v2 (Rust) — 提供原生窗口 + webview
- **后端**: Go HTTP API 作为 Tauri sidecar 运行
- **前端**: Vue 3 + Vite + TypeScript
- **模块管理**: yanxi-single 微模块架构

### 理由
- Tauri 比 Wails 生态更成熟，插件丰富（文件对话框、系统托盘等）
- Go 作为 sidecar 保持后端性能优势
- HTTP API 使前后端解耦，可独立测试
- yanxi-single 的模块化管理保持项目结构一致

### 后果
- Go sidecar 需要在 Tauri 启动时 spawn
- 前端通过 HTTP fetch 而非 Wails Bindings 通信

## ADR-002: 项目布局 — yanxi-single 模块化

**日期**: 2026-07-13
**状态**: accepted

### 背景
使用 yanxi-single MCP 工具来管理项目，需要符合 `source/modules/<name>/` 目录结构。

### 决策
每个 Go 包都是一个 yanxi-single 模块，包含：
- `module.json` — 接口合约
- `<name>.go` — handler 实现
- `skill.md` — 指令优先的知识文档

### 理由
- 统一的项目结构
- 可使用 module_discover/module_validate/module_wire 等工具
- 每个模块可独立验证和测试

# Lessons Learned

## 从 yanxi-desktop 移植的经验

- `app.go` 中的 Wails Bindings 需要拆分为 HTTP handlers
- MCP 客户端原单独进程 → 现在作为模块集成
- Vue 前端原来通过 wailsjs/go 调用 → 改为 HTTP fetch
- Wails 的 runtime API（对话框、事件）→ 用 Tauri 插件替代

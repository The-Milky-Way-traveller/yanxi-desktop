---
name: api
version: 0.1.0
dependencies: []
dependents: []
---

# api 模块 Skill

## 我是干什么的

HTTP API 服务器。提供前端 Vue 应用交互的 RESTful API 端点：/api/health（健康检查）、/api/chat（发送消息）、/api/sessions（会话管理）、/api/config（配置管理）、/api/mcp（MCP 工具代理调用）、/api/module（模块发现）。使用 Chi/Gin 路由，监听 localhost 动态端口。
api 模块。

## 什么时候用我
- （待补充：什么场景下应该使用这个模块）

## 别用我做这些事
- （待补充：什么场景下不应该用这个模块，应该用其他哪个模块）

## 怎么调用我

```
handler_api(map[string]interface{}{"action": "...", ...})
// → map[string]interface{}{"result": ...}
```

## 怎么改我
1. 只改 api.go，不要碰其他模块的文件
2. 改完升 module.json 里的版本号
3. 跑 module_validate("api")
4. 如果改了接口，去依赖方的 skill.md 看看需不需要更新

## 已知坑点
- （尚无 — 踩坑后 module_validate 会自动写入）

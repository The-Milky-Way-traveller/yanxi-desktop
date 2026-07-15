---
name: mcpclient
version: 0.1.0
dependencies: []
dependents: []
---

# mcpclient 模块 Skill

## 我是干什么的

MCP 客户端。通过 stdio 连接 yanxi-single 的 MCP 服务器（yanxi-mcp.exe），调用其 12 个工具：module_discover、module_create、module_bootstrap、module_validate、module_wire、module_search、aiexplain_generate、module_skill_read/update/migrate、module_check_imports、module_search_loose。用于在桌面应用中管理项目结构。
mcpclient 模块。

## 什么时候用我
- （待补充：什么场景下应该使用这个模块）

## 别用我做这些事
- （待补充：什么场景下不应该用这个模块，应该用其他哪个模块）

## 怎么调用我

```
handler_mcpclient(map[string]interface{}{"action": "...", ...})
// → map[string]interface{}{"result": ...}
```

## 怎么改我
1. 只改 mcpclient.go，不要碰其他模块的文件
2. 改完升 module.json 里的版本号
3. 跑 module_validate("mcpclient")
4. 如果改了接口，去依赖方的 skill.md 看看需不需要更新

## 已知坑点
- （尚无 — 踩坑后 module_validate 会自动写入）

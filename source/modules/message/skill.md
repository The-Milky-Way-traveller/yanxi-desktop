---
name: message
version: 0.1.0
dependencies: []
dependents: []
---

# message 模块 Skill

## 我是干什么的

消息模型与服务。定义 ChatMessage 结构体（ID, Role, Content, SessionID, Timestamp 等字段），提供消息的 Create/List/GetBySession 操作。支持流式消息块。
message 模块。

## 什么时候用我
- （待补充：什么场景下应该使用这个模块）

## 别用我做这些事
- （待补充：什么场景下不应该用这个模块，应该用其他哪个模块）

## 怎么调用我

```
handler_message(map[string]interface{}{"action": "...", ...})
// → map[string]interface{}{"result": ...}
```

## 怎么改我
1. 只改 message.go，不要碰其他模块的文件
2. 改完升 module.json 里的版本号
3. 跑 module_validate("message")
4. 如果改了接口，去依赖方的 skill.md 看看需不需要更新

## 已知坑点
- （尚无 — 踩坑后 module_validate 会自动写入）

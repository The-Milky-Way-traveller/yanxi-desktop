---
name: session
version: 0.1.0
dependencies: []
dependents: []
---

# session 模块 Skill

## 我是干什么的

聊天会话管理。提供会话的 CRUD：Create(name)、List()、Get(id)、Delete(id)、Rename(id, name)。每个会话包含多条消息，通过 SessionID 关联。
session 模块。

## 什么时候用我
- （待补充：什么场景下应该使用这个模块）

## 别用我做这些事
- （待补充：什么场景下不应该用这个模块，应该用其他哪个模块）

## 怎么调用我

```
handler_session(map[string]interface{}{"action": "...", ...})
// → map[string]interface{}{"result": ...}
```

## 怎么改我
1. 只改 session.go，不要碰其他模块的文件
2. 改完升 module.json 里的版本号
3. 跑 module_validate("session")
4. 如果改了接口，去依赖方的 skill.md 看看需不需要更新

## 已知坑点
- （尚无 — 踩坑后 module_validate 会自动写入）

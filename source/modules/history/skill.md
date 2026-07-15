---
name: history
version: 0.1.0
dependencies: []
dependents: []
---

# history 模块 Skill

## 我是干什么的

文件编辑历史追踪。记录每次文件写入之前的旧内容，支持 undo 操作。用于 Agent 修改代码时的安全回退。
history 模块。

## 什么时候用我
- （待补充：什么场景下应该使用这个模块）

## 别用我做这些事
- （待补充：什么场景下不应该用这个模块，应该用其他哪个模块）

## 怎么调用我

```
handler_history(map[string]interface{}{"action": "...", ...})
// → map[string]interface{}{"result": ...}
```

## 怎么改我
1. 只改 history.go，不要碰其他模块的文件
2. 改完升 module.json 里的版本号
3. 跑 module_validate("history")
4. 如果改了接口，去依赖方的 skill.md 看看需不需要更新

## 已知坑点
- （尚无 — 踩坑后 module_validate 会自动写入）

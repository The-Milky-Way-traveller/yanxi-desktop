---
name: db
version: 0.1.0
dependencies: []
dependents: []
---

# db 模块 Skill

## 我是干什么的

基于 ncruces/go-sqlite3 的 SQLite 数据库模块。负责：建立数据库连接、运行 goose 数据库迁移、提供 query/exec 接口给其他模块使用。支持 WAL 模式优化写入性能。
db 模块。

## 什么时候用我
- （待补充：什么场景下应该使用这个模块）

## 别用我做这些事
- （待补充：什么场景下不应该用这个模块，应该用其他哪个模块）

## 怎么调用我

```
handler_db(map[string]interface{}{"action": "...", ...})
// → map[string]interface{}{"result": ...}
```

## 怎么改我
1. 只改 db.go，不要碰其他模块的文件
2. 改完升 module.json 里的版本号
3. 跑 module_validate("db")
4. 如果改了接口，去依赖方的 skill.md 看看需不需要更新

## 已知坑点
- （尚无 — 踩坑后 module_validate 会自动写入）

---
name: models
version: 0.1.0
dependencies: []
dependents: []
---

# models 模块 Skill

## 我是干什么的

LLM 模型定义模块。包含 8 个 provider 的 75+ 个模型定义（Anthropic: 7, OpenAI: 12, Azure: 11, Copilot: 13, Groq: 5, OpenRouter: 18, xAI: 4, Bedrock: 1），每个模型有定价（输入/输出/缓存）、上下文窗口、默认最大 token、能力标志（can_reason / supports_attachments）。提供 GetProviderModels()、GetModel()、GetProviderInfo() 查询函数。
models 模块。

## 什么时候用我
- （待补充：什么场景下应该使用这个模块）

## 别用我做这些事
- （待补充：什么场景下不应该用这个模块，应该用其他哪个模块）

## 怎么调用我

```
handler_models(map[string]interface{}{"action": "...", ...})
// → map[string]interface{}{"result": ...}
```

## 怎么改我
1. 只改 models.go，不要碰其他模块的文件
2. 改完升 module.json 里的版本号
3. 跑 module_validate("models")
4. 如果改了接口，去依赖方的 skill.md 看看需不需要更新

## 已知坑点
- （尚无 — 踩坑后 module_validate 会自动写入）

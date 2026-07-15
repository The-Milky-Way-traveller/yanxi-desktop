---
name: provider
version: 0.1.0
dependencies: []
dependents: []
---

# provider 模块 Skill

## 我是干什么的

LLM 提供者客户端模块。Provider 接口定义 Chat/StreamChat 方法，支持文本流、tool use、usage 追踪。提供三个实现：OpenAIProvider（同时兼容 Groq、xAI、OpenRouter、Local API）、AnthropicProvider（支持 extended thinking）、CopilotProvider（GitHub token → Copilot API 代理）。工厂函数 NewProvider() 根据 ModelProvider 类型自动选择。ToolDefinition 支持函数调用 schema。
provider 模块。

## 什么时候用我
- （待补充：什么场景下应该使用这个模块）

## 别用我做这些事
- （待补充：什么场景下不应该用这个模块，应该用其他哪个模块）

## 怎么调用我

```
handler_provider(map[string]interface{}{"action": "...", ...})
// → map[string]interface{}{"result": ...}
```

## 怎么改我
1. 只改 provider.go，不要碰其他模块的文件
2. 改完升 module.json 里的版本号
3. 跑 module_validate("provider")
4. 如果改了接口，去依赖方的 skill.md 看看需不需要更新

## 已知坑点
- （尚无 — 踩坑后 module_validate 会自动写入）

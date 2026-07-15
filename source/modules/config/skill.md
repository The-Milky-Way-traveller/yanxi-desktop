---
name: config
version: 0.1.0
dependencies: []
dependents: []
---

# config 模块 Skill

## 我是干什么的

基于 viper 的配置管理模块。负责：加载/保存 YAML 配置文件、管理 API 密钥（OpenAI/Anthropic/Groq/xAI/Copilot/Ollama 等）、模型预设管理（名称/模型/参数）、配置热重载。提供 LoadConfig/SaveConfig/GetAPIKey/SaveAPIKey/GetModelPresets/SaveModelPreset 等操作。
config 模块。

## 什么时候用我
- （待补充：什么场景下应该使用这个模块）

## 别用我做这些事
- （待补充：什么场景下不应该用这个模块，应该用其他哪个模块）

## 怎么调用我

```
handler_config(map[string]interface{}{"action": "...", ...})
// → map[string]interface{}{"result": ...}
```

## 怎么改我
1. 只改 config.go，不要碰其他模块的文件
2. 改完升 module.json 里的版本号
3. 跑 module_validate("config")
4. 如果改了接口，去依赖方的 skill.md 看看需不需要更新

## 已知坑点
- （尚无 — 踩坑后 module_validate 会自动写入）

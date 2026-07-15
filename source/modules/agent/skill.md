## 我是干什么的

Agent 编排器模块。核心循环：接收用户消息 → 查询会话历史 → 调用 LLM provider（streaming）→ 解析 tool_use 请求 → 返回格式化结果 → 重复最多 10 轮。支持流式事件推送（通过 pubsub.Broker），会话级锁防止并发冲突，自动标题生成。集成 LLM provider（OpenAI/Anthropic/Copilot/Groq/xAI/OpenRouter）和 6 个内置工具定义（Bash/Read/Write/Glob/Grep/Fetch）。

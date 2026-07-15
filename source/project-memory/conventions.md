# Conventions

## 代码规范
- 所有 Go handler 签名: `FuncName(input map[string]interface{}) (interface{}, error)`
- 所有错误返回标准格式: `{"error": {"code": "...", "message": "..."}}`

## 模块规范
- 每个模块必须有 `module.json` 和 `skill.md`
- 模块间只通过接口通信，不直接引用内部类型
- 每个模块 handler 应处理 error 情况

## API 规范
- HTTP API 使用 RESTful 风格
- 所有响应包含 `status` 字段
- 错误响应包含 `error.code` 和 `error.message`

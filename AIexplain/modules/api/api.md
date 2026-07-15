# api Module

## Purpose

api module — see interface for details.

## Interface

`handler(input: dict) -> dict`

### Input Schema

```json
{
  "properties": {
    "action": {
      "type": "string"
    }
  },
  "type": "object"
}
```

### Output Schema

```json
{
  "properties": {
    "error": {
      "type": "string"
    },
    "result": {}
  },
  "type": "object"
}
```

## Usage Example

```go
handler(map[string]interface{}{"action": "...", ...})
// → map[string]interface{}{"result": ...}
```

## Dependencies

- `agent`
- `session`
- `message`
- `config`
- `mcpclient`
- `db`

_Source: `source/modules/api/api.go`_

# mcpclient Module

## Purpose

mcpclient module — see interface for details.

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

- `config`

_Source: `source/modules/mcpclient/mcpclient.go`_

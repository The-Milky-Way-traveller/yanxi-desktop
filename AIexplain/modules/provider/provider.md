# provider Module

## Purpose

provider module — see interface for details.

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

- `models`

_Source: `source/modules/provider/provider.go`_

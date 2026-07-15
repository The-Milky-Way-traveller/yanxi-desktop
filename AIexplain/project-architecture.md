# Project Architecture

## Module Registry

| Module | Version | Status | Language | Interface |
|--------|---------|--------|----------|-----------|
| agent | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| api | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| config | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| db | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| diff | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| history | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| mcpclient | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| message | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| models | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| permission | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| provider | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| pubsub | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| session | 0.1.0 | wip | go | `handler(input: dict) -> dict` |
| tools | 0.1.0 | wip | go | `handler(input: dict) -> dict` |

## How to Read
- `AIexplain/<module>/<module>.md` — understand each module
- `AIexplain/modules/<name>/interface.md` — API reference

## Convention
All modules expose `handler(input: dict) -> dict`.

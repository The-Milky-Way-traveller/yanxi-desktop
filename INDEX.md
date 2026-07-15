# Project INDEX

## Module Registry

| Module | Version | Status | Language | Interface | Dependencies |
|--------|---------|--------|----------|-----------|-------------|
| agent | 0.1.0 | wip | go | `handler(input) -> dict` | llm, tools, permission, history, mcpclient |
| api | 0.1.0 | wip | go | `handler(input) -> dict` | agent, session, message, config, mcpclient, db |
| config | 0.1.0 | wip | go | `handler(input) -> dict` | — |
| db | 0.1.0 | wip | go | `handler(input) -> dict` | — |
| diff | 0.1.0 | wip | go | `handler(input) -> dict` | — |
| history | 0.1.0 | wip | go | `handler(input) -> dict` | db |
| mcpclient | 0.1.0 | wip | go | `handler(input) -> dict` | config |
| message | 0.1.0 | wip | go | `handler(input) -> dict` | db |
| models | 0.1.0 | wip | go | `handler(input) -> dict` | — |
| permission | 0.1.0 | wip | go | `handler(input) -> dict` | — |
| provider | 0.1.0 | wip | go | `handler(input) -> dict` | models |
| pubsub | 0.1.0 | wip | go | `handler(input) -> dict` | — |
| session | 0.1.0 | wip | go | `handler(input) -> dict` | db |
| tools | 0.1.0 | wip | go | `handler(input) -> dict` | config, permission |

## Interface Convention

All modules expose `handler(input: dict) -> dict`.

# Project Conventions

## Code Style
- handler entry: 'handler(input: dict) -> dict' (Python) / 'Handler(input map[string]interface{}) map[string]interface{}' (Go)
- Error code format: 'MODULE_ERROR_TYPE'
- Module names: lowercase_with_underscores

## Versioning
- Fix: patch bump (1.0.0 → 1.0.1)
- New feature (backward-compatible): minor bump (1.0.0 → 1.1.0)
- Breaking change: major bump (1.0.0 → 2.0.0)

## Workflow
1. Read module AIexplain before editing
2. Edit source code + bump version in module.json
3. Run module_validate("<name>")
4. Run aiexplain_generate() to sync

*Edit this file to add project-specific conventions.*

# Gas City Role Parser

A standalone Go parser for declarative Gas City role definitions in TOML format.

Gas City is the planned declarative orchestration layer above [Gas Town](https://github.com/steveyegge/gastown). This prototype implements the parser for role definitions as described in Wasteland task [w-gc-002](https://gastownhall.ai).

## Role Schema (v1)

```toml
version = 1                    # Required, must be 1
name = "reviewer"              # Required: lowercase, letters/numbers/_/-
scope = "rig"                  # Required: "town" or "rig"
provider = "claude"            # Required: agent runtime identifier
description = "Does reviews."  # Optional
tools = ["read", "edit"]       # Optional: tool allowlist
context = ["CLAUDE.md"]        # Optional: context files to load
constraints = ["no-write"]     # Optional: behavioral constraints

[env]
GT_ROLE = "reviewer"           # Optional: environment variables
```

### Fields

| Field | Required | Description |
|---|---|---|
| `version` | Yes | Schema version (must be `1`) |
| `name` | Yes | Role name (`^[a-z][a-z0-9_-]*$`) |
| `scope` | Yes | `"town"` (infrastructure) or `"rig"` (project-bound) |
| `provider` | Yes | Agent runtime (claude, codex, gemini, opencode, etc.) |
| `description` | No | Human-readable role description |
| `tools` | No | List of allowed tool names |
| `context` | No | List of context/doc files to load |
| `constraints` | No | List of behavioral constraints |
| `env` | No | Map of environment variables |

## Usage

```go
package main

import (
    "fmt"
    "os"

    "github.com/amperstrand/gas-city-parser"
)

func main() {
    spec, err := role.Load("role.toml")
    if err != nil {
        fmt.Fprintf(os.Stderr, "error: %v\n", err)
        os.Exit(1)
    }
    fmt.Printf("Role: %s (scope=%s, provider=%s)\n", spec.Name, spec.Scope, spec.Provider)
    fmt.Printf("Tools: %v\n", spec.Tools)
}
```

## Design Decisions

- **TOML** over YAML: consistent with Gas Town's existing formula format
- **Standalone**: no dependency on Gas Town internals (unlike PR #2518)
- **Minimal v1**: name, scope, provider, tools, context, constraints — extensible later
- **Strict validation**: rejects unknown fields, enforces name regex, validates all list entries

## Related

- [Gas Town](https://github.com/steveyegge/gastown) — multi-agent orchestration
- [Beads](https://github.com/steveyegge/beads) — issue tracker for AI agents
- [w-gc-002](https://gastownhall.ai) — Wasteland task that motivated this prototype

---
style: ste
summary: >
  The language, libraries and runtime policy for maid. maid installs as one
  binary and does not need the target project's runtime.
links: [constraints, profiles, overview, coding-style]
---

# Technology stack
<!--raw-typst #label("technology") -->

## Languages
<!--raw-typst #label("technology:languages") -->

maid is written in Go. The build produces binaries for Linux, macOS and Windows. Embedded Dolt uses cgo and ICU, so the binary links ICU.

Installing maid in a project shall take one binary and one MCP configuration entry. maid shall not need the runtime of the target project.

Go gives simple concurrency. Beads, Dolt, Forgejo and Windshift are written in Go. The official Go MCP SDK supports stdio, streamable HTTP, elicitation and list-changed notifications.

| Item | Rule |
|---|---|
| Language | Go 1.27.3 or later. Beads sets the minimum version. |
| Module path | `github.com/consoleillusion/maid` |
| Target runtime | Not required in the project that installs maid. |

## Libraries
<!--raw-typst #label("technology:libraries") -->

maid uses a library when it removes code that maid would otherwise maintain. Each dependency needs a clear reason and a MIT-compatible license. Checksum verification stays on. All shared components stay behind package boundaries, so an adapter can replace them.

| Component | Current library or tool | Target |
|---|---|---|
| MCP | `internal/mcp`: JSON-RPC 2.0 over stdio, tools only | The official Go MCP SDK adds resources, prompts, elicitation and streamable HTTP. |
| Frontmatter | `internal/frontmatter`: the YAML subset that design files use | A full YAML parser. |
| State | `internal/state`: JSON files in `.maid/` with `flock` | SQLite. |
| Tasks | The Beads Go library with embedded Dolt behind the task port | Unchanged. |
| Git | The `git` CLI. Do not use a Go git library. | Unchanged. |
| Tools | Commands configured in `maid.json` | Defaults selected by a design profile. |

Beads can be built without cgo with the `gms_pure_go` tag, but that build opens only a server-mode store. maid links the library with cgo. It opens the store for one operation, so many processes can share one project. Some validators, for example APE for ACE, are external programs.

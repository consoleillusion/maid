---
style: ste
summary: >
  The language, libraries and runtime policy for maid. maid installs as one
  binary and does not need the target project's runtime.
links: [constraints, profiles, overview, coding-style]
---

# Technology stack

## Languages

maid is written in Go. The build produces static binaries for Linux, macOS and Windows with `CGO_ENABLED=0`.

Installing maid in a project shall take one binary and one MCP configuration entry. maid shall not need the runtime of the target project.

Go gives simple concurrency. Beads, Dolt, Forgejo and Windshift are written in Go. The official Go MCP SDK supports stdio, streamable HTTP, elicitation and list-changed notifications.

| Item | Rule |
|---|---|
| Language | Go. maid builds and passes its tests with the two newest Go releases, as Go's release policy supports. |
| Module path | `github.com/consoleillusion/maid` |
| Target runtime | Not required in the project that installs maid. |

## Libraries

maid uses a library when it removes code that maid would otherwise maintain. Each dependency needs a clear reason and a MIT-compatible license. Checksum verification stays on. All shared components stay behind package boundaries, so an adapter can replace them.

| Component | Current library or tool | Target |
|---|---|---|
| MCP | `internal/mcp`: JSON-RPC 2.0 over stdio, tools only | The official Go MCP SDK adds resources, prompts, elicitation and streamable HTTP. |
| Frontmatter | `internal/frontmatter`: the YAML subset that design files use | A full YAML parser. |
| State | `internal/state`: JSON files in `.maid/` with `flock` | SQLite. |
| Tasks | The `bd` CLI with JSON output behind the task port | A Beads library when its embedding API and pure-Go build are stable. |
| Git | The `git` CLI. Do not use a Go git library. | Unchanged. |
| Tools | Commands configured in `maid.json` | Defaults selected by a design profile. |

Beads can be built without cgo with the `gms_pure_go` tag. Its library-embedding surface is still experimental, so the task port calls the `bd` CLI. Some validators, for example APE for ACE, are external programs.

---
style: ste
summary: >
  The language, libraries, coding style and branding that maid uses. These are
  the rules for agents that build maid. They are not the defaults that maid
  applies to other projects; those are in profiles.
links: [constraints, profiles, format, architecture]
---

# Engineering conventions for maid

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

## Coding style

| Item | Rule |
|---|---|
| Formatter | `gofmt` |
| Linter | `golangci-lint` with the configuration in the repository |
| Tests | `go test ./...` |
| Dependencies | Recorded in `go.mod`. Verify checksums and keep licenses compatible with MIT. |

1. Start each function body with a comment line `// Purpose: <one sentence>`.
2. Keep functions small. One function does one thing.
3. Return errors. Do not panic, except for programming errors at start-up.
4. Put each component from the architecture in its own package under `internal/`.
5. Access the task store, git and external tools only through their ports.
6. Name the design section that each test covers in a comment above the test, written as `// design section: <chapter>#<heading slug>`.

Example:

```go
func ReadyItems(ctx context.Context, store TaskPort) ([]WorkItem, error) {
	// Purpose: list work items that have no open blocker.
	return store.Ready(ctx, Filter{})
}
```

## Branding

The name of the tool is `maid`. It is always lowercase in text, file names and commands.

| Item | Light mode | Dark mode |
|---|---|---|
| Page background | `#fafafa` | `#222222` |
| Text | `#000000` | `#eeeeee` |
| Code background | `#f5f5f5` | `#292929` |
| Link | `#1f4e8c` | `#8ab4f8` |
| Border | `luma(180)` | `#555555` |
| Muted text | `luma(90)` | `#aaaaaa` |

The sans font list starts with Inter. The mono font list starts with JetBrains Mono. Fallbacks cover Linux, macOS and Windows.

Syntax highlighting shall use theme colours that are readable on both page backgrounds. The light theme uses dark keywords, strings and numbers. The dark theme uses light keywords, strings and numbers. Comments stay muted in both themes.

The PDF title page places the title at the bottom-left margin. When `design/cover_image.png` exists, the image fills the page width behind the title. The format chapter specifies the layout.

## Commits

Commits follow Conventional Commits.

```text
<type>(<optional scope>): <description>

[optional body]

[optional footer]
```

1. Make each commit atomic. One logical change in each commit.
2. Every commit on the main branch builds and passes its tests.
3. Use the imperative mood: "add", "fix", "update".
4. Keep the subject at 50 characters or less if you can, and never more than 72.
5. Do not end the subject with a period.
6. Put a blank line between the subject and the body.
7. Wrap the body at 72 characters. Explain why the change was made.
8. Mark a breaking change with `!` after the type, or with a `BREAKING CHANGE:` footer.

| Type | Use |
|---|---|
| `feat` | New feature |
| `fix` | Bug fix |
| `docs` | Documentation or design only |
| `style` | Formatting, no change to behaviour |
| `refactor` | Structure change, no change to behaviour |
| `perf` | Performance |
| `test` | Tests |
| `build` / `ci` | Build system or CI |
| `chore` | Maintenance and dependencies |

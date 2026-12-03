---
style: ste
summary: >
  The formatter, linter, tests, package boundaries and commit rules for maid.
  These rules apply to agents that change this repository.
links: [technology, overview, definition-of-done]
---

# Coding style and commits
<!--raw-typst #label("coding-style") -->

## Coding style
<!--raw-typst #label("coding-style:coding-style") -->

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

## Commits
<!--raw-typst #label("coding-style:commits") -->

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

---
style: ears
summary: >
  How maid fills decisions that the user does not make. Profiles are versioned
  sets of recommended defaults for stack, architecture, code style, tools,
  templates and score weights. The design agent can accept, customise or ignore
  a profile. Each choice becomes a decision record that the user can change.
links: [scoring, developer-docs, content-style]
---

# Profiles and default decisions
<!--raw-typst #label("profiles") -->

## Purpose
<!--raw-typst #label("profiles:purpose") -->

A profile is only a hint. The design agent decides every choice with the user, or alone when the user delegates the choice. The agent can use a profile, change it, or ignore it. Each choice is recorded as a decision.

## Layers
<!--raw-typst #label("profiles:layers") -->

Defaults come from three layers. A more specific layer replaces a less specific layer.

1. maid built-in profiles.
2. User or organisation profiles.
3. Decisions in the project design.

## Profile contents
<!--raw-typst #label("profiles:profile-contents") -->

| Area | Examples |
|---|---|
| Kind | web service, CLI tool, library, script |
| Stack | runtime, language, storage, test framework |
| Architecture | style, declared boundaries |
| Code | code style, formatter, linter |
| Metrics | metrics adapter for each language |
| Documentation | depth level, chapter templates, styles for each chapter type, optional `docs/` generator |
| Commits | size budget, message convention |
| Work items | changed-line budget, attempts before escalation, parallel attempts |
| Score | weights, review band |

## Example
<!--raw-typst #label("profiles:example") -->

```yaml
profile: web-local
version: 1
kind: web
stack: { runtime: bun, language: typescript, storage: sqlite, test: bun-test }
architecture: { style: modular-monolith, boundaries: [storage, http, auth] }
code: { style: terse-functional, formatter: biome, linter: biome-recommended }
metrics: { typescript: fta }
docs:
  depth: standard
  styles: { vision: ste, glossary: sbvr-se, requirements: ears, acceptance: gherkin }
work_items: { max_changed_lines: 200, attempts: 2, parallel_attempts: 1 }
score: { weights: balanced, review_band: [50, 70] }
docs_generator: typedoc        # optional
```

The values in this example are illustrations.

## Built-in profiles
<!--raw-typst #label("profiles:built-in-profiles") -->

maid v1 ships several built-in profiles:

| Profile | Kind | Main defaults |
|---|---|---|
| `go-cli` | CLI tool | Go, gofmt, golangci-lint, `go test`, gomarkdoc |
| `web-local` | web service | Bun, TypeScript, SQLite, Biome, `bun test`, TypeDoc |
| `rust-perf` | performance-critical service, library or tool | Rust, rustfmt, clippy, `cargo test`, criterion benchmarks, rustdoc |
| `script-python` | script or tool | Python, uv, pytest, ruff, no docs generator |
| `generic` | any | No stack defaults. The design agent makes every decision. |

A project can override any value in its design. Each profile carries a version, so a project keeps the rules that applied when it chose the profile.

## Requirements
<!--raw-typst #label("profiles:requirements") -->

### Versioned profiles
<!--raw-typst #label("profiles:versioned-profiles") -->

Each profile shall have a name and an integer version, and a project shall reference a profile by name and version.

### Default decision record
<!--raw-typst #label("profiles:default-decision-record") -->

When maid applies a default for a choice that the user did not make, maid shall write a decision record with `origin: default`, the profile name and version, the reason, and the conditions to revisit the decision.

### Origin
<!--raw-typst #label("profiles:origin") -->

Each decision record shall have an `origin` field with one of the values `user`, `default` or `agent`.

### Change of a default
<!--raw-typst #label("profiles:change-of-a-default") -->

When an agent wants to change a decision with `origin: default`, the agent shall write a new decision that supersedes it.

### Ports
<!--raw-typst #label("profiles:ports") -->

Where a decision selects a component that the design marks as replaceable, the decision shall name the port in `design/` that the component implements.

### Revisit conditions
<!--raw-typst #label("profiles:revisit-conditions") -->

When a requirement changes in a way that meets a revisit condition of a decision, maid shall report the decision through `maid_next`.

### Metrics adapter selection
<!--raw-typst #label("profiles:metrics-adapter-selection") -->

The design agent shall select a metrics adapter for each language in the project from the adapters that the profile allows, and shall record the selection as a decision.

### Enforcement
<!--raw-typst #label("profiles:enforcement") -->

maid shall run the formatter and the linter that the decisions select, as checks in the merge queue.

### Recommendation
<!--raw-typst #label("profiles:recommendation") -->

When the user does not give enough information for a decision, maid shall recommend the profile that best matches the project kind, with the reason for the match.

### Agent choice
<!--raw-typst #label("profiles:agent-choice") -->

The design agent shall make each choice freely, with the user or alone when the user delegates it, and shall record each choice as a decision.

### Origin of a customised value
<!--raw-typst #label("profiles:origin-of-a-customised-value") -->

If the design agent changes a profile value, then the decision for that value shall have `origin: agent` and shall name the profile value that it replaces.

### No matching profile
<!--raw-typst #label("profiles:no-matching-profile") -->

If no profile matches the project, then maid shall recommend the `generic` profile.

### Optional docs generator
<!--raw-typst #label("profiles:optional-docs-generator") -->

Where the selected decisions name a `docs/` generator, maid shall run it after each accepted merge; otherwise maid shall not require `docs/`.

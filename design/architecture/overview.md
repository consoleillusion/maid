---
style: ste
summary: >
  The components of maid, the process model, where state is kept, and the task
  store port with its Beads adapter. Read this before you design or implement
  any component.
links: [constraints, definition-of-done, work-breakdown, technology]
---

# Architecture and task store
<!--raw-typst #label("overview") -->

## Context
<!--raw-typst #label("overview:context") -->

```mermaid
flowchart LR
  user([User]) --> client1[MCP client: design agent]
  client1 --> maid1[maid process]
  client2[MCP client: build agent 1] --> maid2[maid process]
  client3[MCP client: build agent 2] --> maid3[maid process]
  maid1 & maid2 & maid3 --> state[(.maid/ state files)]
  maid1 & maid2 & maid3 --> tasks[(task store: Beads)]
  maid1 & maid2 & maid3 --> repo[(git repository: design/, code, worktrees)]
  maid1 & maid2 & maid3 --> tools[project tools: formatter, linter, tests, metrics]
  human([Human]) --> cli[maid CLI and report]
  cli --> state & tasks & repo
```

Each MCP client starts its own maid process over stdio and uses tools. One shared `maid serve` process over streamable HTTP is a target; the modes would use the same shared state.

## Components
<!--raw-typst #label("overview:components") -->

| Component | Responsibility |
|---|---|
| MCP server | Exposes tools and adds the next-step hint to each response. |
| CLI | Gives humans the same operations and reports as the MCP server. |
| Guide | Derives the current phase. Evaluates gates. Builds the `maid_next` response. |
| Design store | Parses `design/`. Resolves section paths. Applies version checks. Regenerates the index. |
| Validator runner | Runs style validators on chapters and code blocks. |
| Task port | Interface to the task store. The v1 adapter is Beads. See the task store port below. |
| Workspace manager | Creates and removes git worktrees and branches for attempts. |
| Context packer | Builds the context packet for a claimed work item. |
| Merge queue | Rebases, checks, tests and merges submissions. See the definition of done chapter. |
| Tool runner | Runs the formatter, linter, test runner and metrics adapters that the profile selects. Parses their results into common formats. |
| Scorer | Calculates the score from the tool runner results. |
| State store | JSON files in `.maid/` with file locks. Holds attempts, test baselines, the queue lock and the activity log. A SQLite adapter can replace it. |
| Reporter | Builds `maid status` output. |

## Pull model
<!--raw-typst #label("overview:pull-model") -->

maid is a pull-based MCP server. Each agent connects, calls `maid_next` and claims work. Parallel work comes from more agents. maid does not start agents.

An MCP client cannot be started by a tool call. Starting agents needs API keys, cost limits and process control. Any MCP client works with the pull model. maid holds no API keys and cannot measure token cost. Agents can report cost when they submit.

A user or a script starts N agents and points each at maid. Push can be added later as a separate component. Each client may start its own maid process, so all shared state must be safe for many processes.

## Process model
<!--raw-typst #label("overview:process-model") -->

- Many maid processes can run in one project at the same time.
- All shared state is in the state store, the task store or git. No process keeps shared state in memory.
- The state store writes each file atomically through a temporary file.
- One process at a time runs the merge queue. The process holds an exclusive file lock. The operating system releases the lock if the process stops.

## Project assets
<!--raw-typst #label("overview:project-assets") -->

maid installs a small set of files in a new project. `design/index.typ` builds the book. `scripts/compile-pdf.sh` builds a light PDF and a dark PDF. `.github/workflows/release-design-pdf.yml` attaches the dark PDF to a major or minor release. `.gitattributes` marks PDFs as generated. maid does not overwrite these files when they already exist.

## State locations
<!--raw-typst #label("overview:state-locations") -->

| State | Location | In git |
|---|---|---|
| Specification, with current and target state | `design/` | yes |
| Generated documentation | `docs/` | yes, where a generator is configured |
| Work items, claims, leases | Beads database in `.beads/` | synced with `bd dolt push`; exported to `.beads/issues.jsonl` and committed |
| Attempts, scores, baselines, queue, log | `.maid/*.json`, `.maid/activity.jsonl` | no |
| Worktrees | `.maid/worktrees/` | no |

## Scope decisions
<!--raw-typst #label("overview:scope-decisions") -->

- In v1, `maid serve` accepts connections only from the same machine. Agents on other machines are out of scope for v1.
- The state store and the task store stay separate, so that the task port can use another adapter.

## Task store choice
<!--raw-typst #label("overview:task-store-choice") -->

The task store shall provide dependency-aware ready work, atomic claims and leases across many processes. maid links the Beads Go library behind the task port. It does not build a task tracker.

The spike showed that Beads supports dependencies, claims, reclaim and metadata, and works with many processes. Embedded Dolt needs cgo and ICU. The build links both. maid opens the store for one operation and closes it, so the embedded file lock stays short.

## Task store port
<!--raw-typst #label("overview:task-store-port") -->

The task port is a Go interface. maid code uses only the port. The adapter is replaceable.

| Operation | Meaning |
|---|---|
| `Create(items, deps)` | Create work items and their dependencies in one operation. |
| `Ready(filter)` | List work items that have no open blocker. |
| `Claim(id, agent, ttl)` | Claim one work item atomically. Return a conflict if another agent holds it. |
| `ClaimNext(filter, agent, ttl)` | Claim the first ready work item that matches the filter, atomically. |
| `Heartbeat(id, agent)` | Renew the lease. |
| `Reclaim(olderThan)` | Return work items with expired leases to ready. |
| `Release(id, agent)` | Give up a claim. |
| `Close(id, reason)` | Close a work item. Dependents become ready. |
| `Get(id)` / `List(filter)` | Read work items. |

maid-specific fields (`implements`, `acceptance_tests`, `owns`, `reads`, `budget`, `kind`) are stored in a namespaced metadata object, `maid.*`.

The `implements` field holds section paths in the design, such as `acceptance#accept`. It names the requirement by what it says, not by an assigned code.

## Beads adapter
<!--raw-typst #label("overview:beads-adapter") -->

The adapter calls the Beads Go API. It does not call the `bd` CLI for task operations. See the task store choice.

| Port operation | Beads API |
|---|---|
| `Create` | `IssueLifecycle.Create`, with edges and `maid.*` metadata |
| `Ready` | `IssueReader.Ready` |
| `Claim` | `IssueClaimer.Claim` |
| `Heartbeat` | `Heartbeater.Heartbeat` |
| `Release` | `Releaser.Release` |
| `Close` | `IssueLifecycle.Close` |
| `Get` / `List` | `IssueReader.Get`, `IssueReader.List` |

Native Beads fields that maid uses: `spec_id` (first linked requirement section), `acceptance_criteria`, `metadata`, `assignee`, dependencies.

### Initialisation and sharing
<!--raw-typst #label("overview:initialisation-and-sharing") -->

maid creates `.beads/metadata.json`, `.beads/config.yaml` and `.beads/.gitignore`. It seeds the project identity with `Bootstrapper.Bootstrap`. It does not write `AGENTS.md` or git hooks, because maid owns those files.

Tasks are part of the project and are shared in two ways:

- Beads syncs its database through the project's git remote with `bd dolt push` and `bd dolt pull`. Any clone with `bd` sees the same tasks.
- maid writes `.beads/issues.jsonl` with `bd export` after each change to the tasks, and commits it. Humans and agents without `bd` can read the tasks in git.

### Tasks in git
<!--raw-typst #label("overview:tasks-in-git") -->

When maid creates, claims, closes or changes a work item, maid shall export the tasks to `.beads/issues.jsonl` and commit the file.

## Spike findings
<!--raw-typst #label("overview:spike-findings") -->

Date: 2026-11-27. bd version 1.3.4, embedded Dolt mode. Reproduce with `spikes/beads/run.sh`.

| Test | Result |
|---|---|
| Create work items with dependencies, spec ID, acceptance text and custom metadata | Pass. All fields round-trip through `bd show --json`. |
| `bd ready` with a dependency graph | Pass. Only items without open blockers are listed. |
| Close an item | Pass. Its dependents become ready. |
| Six processes claim the same item at the same time | Pass. Exactly one claim succeeds. Five receive a conflict with exit code 1. |
| Twenty processes claim twenty different items at the same time | Pass. All succeed. Writes are serialised at about 0.45 seconds each. |
| Eight processes run `bd ready --claim` on a pool of eight items | Pass. Each process gets a different item. |
| Concurrent readers during claims | Pass. No errors. |
| Leases | Present: `heartbeat`, `reclaim`, lease TTL. |

## Concerns
<!--raw-typst #label("overview:concerns") -->

| Concern | Effect | Mitigation |
|---|---|---|
| Embedded Dolt serialises writes | Many agents can queue writes. | The library opens the store for one operation. Measure with server mode if needed. |
| The `bd` CLI is about 150 MB | Users may not want a second tool. | maid needs no `bd` for task operations. Keep `bd` optional for sync and spikes. |
| Embedded Dolt needs cgo and ICU, and the module needs Go 1.27.3 | The binary is not static and needs ICU at run time. | Link ICU in the build. Use Go 1.27.3 or later. |
| Beads refuses a close by an actor who is not the assignee | The merge queue cannot close an item as itself. | The adapter reads the assignee and uses it as the close actor. |
| Beads changes quickly | The library API can change. | Pin an exact Beads version. Run adapter contract tests in CI. |

## Requirements
<!--raw-typst #label("overview:requirements") -->

### stdio in milestone 1
<!--raw-typst #label("overview:stdio-in-milestone-1") -->

The MCP server shall use stdio and tools in milestone 1.

### HTTP target
<!--raw-typst #label("overview:http-target") -->

Where streamable HTTP is added, the MCP server shall accept only loopback connections.

### Current scorer component
<!--raw-typst #label("overview:current-scorer-component") -->

The scorer shall calculate scores in `internal/score`. Merge queue use of the score shall be a target.

### Current reporter component
<!--raw-typst #label("overview:current-reporter-component") -->

The reporter shall build `maid status`.

### Current task store
<!--raw-typst #label("overview:current-task-store") -->

The task store shall use Beads through its Go library. Export to `.beads/issues.jsonl` and commit shall be a target.

---
style: ste
summary: >
  The tools that cover part of maid's problem: Beads for tasks, code context tools, issue trackers, coding agents and spec tools.
links: [vision, constraints, integrations, technology]
---

# Landscape
<!--raw-typst #label("landscape") -->

maid does not replace the tools in this chapter. maid connects them and adds the progression that none of them owns.

## Task stores
<!--raw-typst #label("landscape:task-stores") -->

### Beads
<!--raw-typst #label("landscape:beads") -->

Beads is a dependency-aware issue tracker. It keeps issues and their dependency graph in a local Dolt database. The `bd` CLI creates issues, lists ready work, claims issues and closes them. Beads also stores custom metadata such as `spec_id` and acceptance text.

The Beads spike ran on 27 November 2026. Six processes claimed one issue. One won and five received a conflict. Eight processes claimed eight issues with no duplicates.

`bd ready`, close releases and concurrent readers passed. Leases exist through `bd heartbeat` and `bd reclaim`. The spike did not load-test lease expiry or sync between machines. See `spikes/beads/README.md`.

maid uses Beads as its v1 task store through the CLI. maid does not embed the Beads library. Embedded Dolt needs cgo, and the Beads module needs a newer Go than maid's floor.

Beads does not write the design. Beads does not build context packets or accept submissions. maid adds those steps.

### Issue trackers
<!--raw-typst #label("landscape:issue-trackers") -->

GitHub Issues, GitLab Issues, Jira and Linear track work for people. They hold dependencies, labels and comments. A forge can host the git remote that maid shares between agents. These tools do not give a cheap agent one failing test and one bounded context packet.

## Code context
<!--raw-typst #label("landscape:code-context") -->

### code-review-graph
<!--raw-typst #label("landscape:code-review-graph") -->

code-review-graph exposes a local code graph through MCP tools. It answers questions about call sites, impact radius and execution flows. maid bridges those tools into its own MCP server. An agent does not need a second server in its client.

code-review-graph does not own the design, the tasks or the acceptance rule. maid adds those parts.

## Coding agents
<!--raw-typst #label("landscape:coding-agents") -->

Claude Code, Cursor, Aider, Devin and OpenHands can change code from a prompt. They offer project instructions or memory. They help an agent start work. They do not define the design-to-acceptance progression in this book. An agent can still use maid through MCP tools.

## Spec tools
<!--raw-typst #label("landscape:spec-tools") -->

Spec Kit, Kiro and OpenSpec help a user write a spec and a plan. They cover the early part of the progression. maid keeps the spec as the source of truth through build and acceptance. Importers for these tools can be added later.

## Positioning
<!--raw-typst #label("landscape:positioning") -->

| Tool | Main job | What maid adds |
|---|---|---|
| Beads | Dependency graph, ready work and claims | Design, context packets and mechanical acceptance |
| code-review-graph | Local code graph and impact tools | One MCP server with the whole progression |
| Git and forges | Code history, sharing and review | A local merge queue with owned paths and tests |
| Coding agents | Reason about prompts and change code | Work items that a small agent can complete in one session |
| Spec tools | Write specs and plans | Tests and scores that carry the spec into code |

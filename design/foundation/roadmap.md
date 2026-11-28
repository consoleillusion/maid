---
status: accepted
style: ste
owner: paul
summary: >
  The milestones of maid, what each milestone delivers, and what is implemented
  now. Read this to see where the project is and what comes next.
links: [phases, work-items, acceptance, interfaces, stdlib-only]
---

# Roadmap

Each area shows where the project is now and where it must be. The tasks for an area close the gap between the two columns. The design agent keeps the Now column true after each milestone.

## Milestone 1: design, tasks and merge queue

| Area | Now | Target |
|---|---|---|
| Design store, checks and writes | Done | Agents read, check and change the design through maid |
| Style validators | Length, EARS patterns, SBVR keywords, Gherkin structure | Same |
| Task store | Beads through its CLI in stealth mode | Beads, committed and visible in git |
| Plans and tests items | Done, with stubs | Same |
| Claims, packets and worktree tools | Done | Same |
| Merge queue | Tests decide acceptance; `internal/score` computes a score that the queue does not use | Tests and score decide acceptance |
| Guide | Phases, steps, ready-to-run calls and every ready task; no roles | Same |
| Task list | `maid_next` returns a phase, a step, ready-to-run calls and every ready task | Same |
| Plain prompts | Server instructions tell agents to call `maid_next` whenever the user asks for work | Same |
| MCP server | stdio and tools | Same |
| Approval | Agents accept chapters directly; no approver is recorded | Same |

## Milestone 2: score and trial

| Area | Now | Target |
|---|---|---|
| Score | `internal/score` computes a score; reports and the merge queue do not use it | Score in every report; minimum score rejects |
| Metrics for any language | Go adapter implemented; manifest tests added, their code item open | Language-independent measures for every language; adapters for a few languages |
| Score history | Not built | Score kept for each agent and model |
| Calibration | Not built | Benchmark ranks good solutions above bad ones |
| Trial | Not run | Acceptance rate and cost of cheap agents measured |

## Milestone 3: any project

| Area | Now | Target |
|---|---|---|
| Profiles | Specified only | Profiles offered as hints |
| New and existing projects | Bootstrap step only | Current and target state recorded for any project |
| MCP extras | Not built | Resources, prompts, elicitation, HTTP |
| Generated index and report | `design/index.md` and `design/index.typ` are generated; `maid status` reports state | Generated docs from code are in `docs/` where configured |
| Robustness | Serial merges, parallel attempts, lease renewal and a flaky list exist; automatic flaky detection is open | Lease expiry, parallel attempts, flaky tests |

---
status: accepted
style: ste
owner: paul
summary: >
  The milestones of maid, what each milestone delivers, and what is implemented
  now. It defines the Beads task and Bun test structure for each area.
links: [phases, work-items, acceptance, interfaces, stdlib-only]
---

# Roadmap

Each area shows where the project is now and where it must be. The tasks for an area close the gap between the two columns. The design agent keeps the Now column true after each milestone.

## Work and test structure

The roadmap lists milestones and areas. Each area becomes one or more work units. A work unit has two Beads tasks. The `main` task implements the work unit. The `test` task writes its acceptance tests. The main task depends on the test task.

Put the tests on the main branch before the main task becomes ready. Without tests, the work unit has no metric.

Beads task IDs use the work unit name:

```text
milestone x
  x1-main
  x1-test
  x2-main
  x2-test
milestone y
  y1-main
  y1-test
  y2-main
  y2-test
milestone z
  z1-main
  z1-test
  z2-main
  z2-test
```

A tests task can contain subtests. Put each subtest under its tests task:

```text
milestone x
  x1-test
    x1-a
    x1-b
    x1-c
```

Bun runs tests with JavaScript or TypeScript. Call `bun test`. Import `describe`, `it` and `expect` from `bun:test`. Use nested `describe` blocks for the milestone and the task. Use `it` for each subtest. The name `test` is an alias of `it`.

Each tests task owns one file. The outer `describe` names the milestone. The inner `describe` names the task. Each `it` names a subtest. This shape keeps the Bun hierarchy equal to the roadmap:

```typescript
import { describe, it, expect } from "bun:test";

describe("milestone x", () => {
  describe("x1", () => {
    it("x1-a", () => {
      expect(true).toBe(true);
    });

    it("x1-b", () => {
      expect(true).toBe(true);
    });

    it("x1-c", () => {
      expect(true).toBe(true);
    });
  });

  describe("x2", () => {
    it("x2-a", () => {
      expect(true).toBe(true);
    });
  });
});

describe("milestone y", () => {
  describe("y1", () => {
    it("y1-a", () => {
      expect(true).toBe(true);
    });
  });
});
```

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
| Trial | Not run | Acceptance rate and cost of cheap agents measured |

## Milestone 3: any project

| Area | Now | Target |
|---|---|---|
| Profiles | Specified only | Profiles offered as hints |
| New and existing projects | Bootstrap step only | Current and target state recorded for any project |
| MCP extras | Not built | Resources, prompts, elicitation, HTTP |
| Generated index and report | `design/index.md` and `design/index.typ` are generated; `maid status` reports state | Generated docs from code are in `docs/` where configured |
| Robustness | Serial merges, parallel attempts, lease renewal and a flaky list exist; automatic flaky detection is open | Lease expiry, parallel attempts, flaky tests |

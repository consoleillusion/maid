---
style: ste
summary: >
  The milestones of maid, what each milestone delivers, and what is implemented
  now. It defines the Beads task and nested test structure for each area.
links: [phases, work-breakdown, definition-of-done, interfaces]
---

# Roadmap
<!--raw-typst #label("roadmap") -->

Each area shows where the project is now and where it must be. The tasks for an area close the gap between the two columns. The design agent keeps the Now column true after each milestone.

## Work and test structure
<!--raw-typst #label("roadmap:work-and-test-structure") -->

The roadmap lists milestones and areas. Each area becomes one or more work units. A work unit has two Beads tasks.

The `main` task implements the work unit. The `test` task writes its acceptance tests. The main task depends on the test task.

Put the tests on the main branch before the main task becomes ready. Without tests, the work unit has no metric.

Beads task IDs name the work unit and its role. A work unit `design-store` has the tasks `design-store-main` and `design-store-test`.

```yaml
milestone-1-design-tasks-and-merge-queue:
  design-store-main:
  design-store-test:
  beads-adapter-main:
  beads-adapter-test:
  merge-queue-main:
  merge-queue-test:
milestone-2-score-and-trial:
  score-reporting-main:
  score-reporting-test:
  metrics-adapters-main:
  metrics-adapters-test:
milestone-3-any-project:
  profiles-main:
  profiles-test:
  mcp-extras-main:
  mcp-extras-test:
```

A tests task can contain subtests. Put each subtest under its tests task. Name each subtest for the behaviour that it checks.

```yaml
milestone-1-design-tasks-and-merge-queue:
  design-store-test:
    loads chapters:
    checks frontmatter:
    writes a chapter:
  beads-adapter-test:
    claims one item atomically:
    exports tasks to git:
```

Use the test runner of the project. Give the hierarchy one level for the milestone, one level for the tests task and one level for each subtest. Name each level with the Beads task ID or the subtest name.

Where the runner supports nested groups, use this hierarchy. Where it does not, put the milestone and task names in each test title.

Bun is one example. Bun runs tests with JavaScript or TypeScript. Call `bun test`. Import `describe`, `it` and `expect` from `bun:test`.

Nested `describe` blocks name the milestone and the tests task. Each `it` names a subtest. The name `test` is an alias of `it`.

Each tests task owns one file. The outer block names the milestone. The inner block names the tests task. Each leaf test names a subtest. This example keeps the Bun hierarchy equal to the roadmap:

```typescript
import { describe, it, expect } from "bun:test";

describe("milestone 1: design, tasks and merge queue", () => {
  describe("design-store-test", () => {
    it("loads chapters", () => {
      expect(true).toBe(true);
    });

    it("checks frontmatter", () => {
      expect(true).toBe(true);
    });

    it("writes a chapter", () => {
      expect(true).toBe(true);
    });
  });

  describe("beads-adapter-test", () => {
    it("claims one item atomically", () => {
      expect(true).toBe(true);
    });

    it("exports tasks to git", () => {
      expect(true).toBe(true);
    });
  });
});

describe("milestone 2: score and trial", () => {
  describe("score-reporting-test", () => {
    it("scores a passing attempt", () => {
      expect(true).toBe(true);
    });
  });
});
```

## Milestone 1: design, tasks and merge queue
<!--raw-typst #label("roadmap:milestone-1-design-tasks-and-merge-queue") -->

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
| Chapter edits | Agents change chapters directly; no status or approver is recorded | Same |

## Milestone 2: score and trial
<!--raw-typst #label("roadmap:milestone-2-score-and-trial") -->

| Area | Now | Target |
|---|---|---|
| Score | `internal/score` computes a score; reports and the merge queue do not use it | Score in every report; minimum score rejects |
| Metrics for any language | Go adapter implemented; manifest tests added, their code item open | Language-independent measures for every language; adapters for a few languages |
| Trial | Not run | Acceptance rate and cost of cheap agents measured |

## Milestone 3: any project
<!--raw-typst #label("roadmap:milestone-3-any-project") -->

| Area | Now | Target |
|---|---|---|
| Profiles | Specified only | Profiles offered as hints |
| New and existing projects | Bootstrap step only | Current and target state recorded for any project |
| MCP extras | Not built | Resources, prompts, elicitation, HTTP |
| Generated index and report | `design/index.md` and `design/index.typ` are generated; `maid status` reports state | Generated docs from code are in `docs/` where configured |
| Robustness | Serial merges, parallel attempts, lease renewal and a flaky list exist; automatic flaky detection is open | Lease expiry, parallel attempts, flaky tests |

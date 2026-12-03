---
style: ste
summary: >
  Why maid exists, how it works, what it must achieve, what it must not do,
  and how we measure success. Read this first. Every other chapter must agree
  with it.
links: [goals, landscape, glossary, constraints, phases, overview, definition-of-done, work-breakdown]
---

# Vision and scope
<!--raw-typst #label("vision") -->

## Problem
<!--raw-typst #label("vision:problem") -->

AI agents can write code quickly. But they often:

- Add scope that nobody asked for.
- Add dependencies and code without evidence that the project improved.
- Lose context between sessions, and between agents.
- Guess when information is missing.

Large models are more reliable, but they cost much more. Small models are cheap, but they fail when a task is ambiguous or large.

## Solution
<!--raw-typst #label("vision:solution") -->

maid is an MCP server and a CLI. You install maid in a software project. Then you point an agent at it.

maid guides the agent through a fixed progression:

1. The agent writes the design with the user. The design is in `design/`.
2. A large agent divides the design into small work items. It writes short acceptance criteria for each work item. A separate small agent turns the criteria into failing tests.
3. Small agents take work items and implement them. They can work in parallel.
4. maid accepts each commit automatically when its acceptance tests pass and no other test breaks.

The design is the source of truth. All agents and all humans read the same design. Each agent reads only the sections that its task needs.

## How maid works
<!--raw-typst #label("vision:how-maid-works") -->

maid has two loops and one chain. The agent asks the user for information that only the user has. The agent pulls work from maid. maid does not start agents.

### Agent and user
<!--raw-typst #label("vision:agent-and-user") -->

The agent asks questions in natural language. Where the MCP client supports elicitation, the agent can ask for a structured response. The user answers in natural language or with structured data. The agent records the answer in the design.

### Agent and maid
<!--raw-typst #label("vision:agent-and-maid") -->

maid does not start agents. An agent pulls the next step from maid. The agent sends structured tool calls. maid returns the phase, the next step, the sections to read and any questions.

The agent works in its own worktree. The agent submits a commit through `work_submit`. maid runs the merge queue. The merge queue accepts or rejects the commit.

### Design to acceptance
<!--raw-typst #label("vision:design-to-acceptance") -->

The design is the source of truth. The roadmap shows the current state and the target state for each area. A milestone divides the roadmap into work items. Each code work item has a tests work item.

The agent writes the tests first. The tests must fail before the code work item is ready. The merge queue accepts a commit when its tests pass and no other test fails.

## How maid works
<!--raw-typst #label("vision:how-maid-works-2") -->

maid is an MCP server that guides an agent from a design specification to accepted code. The user talks to the agent. The agent talks to maid. maid holds the design, the work items and the rules for accepting commits.

### Participants
<!--raw-typst #label("vision:participants") -->

```mermaid
flowchart LR
    user([User])
    agent([Agent])

    subgraph maid["maid MCP server"]
        direction TB
        guide["Guide"]
        queue["Merge queue"]
        port["Task port"]
    end

    beads[("Beads: work items, dependencies, claims")]

    user -->|"answers: natural language or structured"| agent
    agent -->|"questions: natural language or elicitation"| user
    agent -->|"structured calls and commits"| maid
    maid -->|"structured response: next step"| agent
    port -->|"Beads library"| beads
```

The agent is the only link between the user and maid. maid never starts agents. An agent calls `maid_next` and maid returns the current phase, the next step and the sections to read. Beads stores the work items behind the task port, so another store can replace it later.

### Pipeline
<!--raw-typst #label("vision:pipeline") -->

```mermaid
flowchart LR
    a["Design spec"] --> b["Roadmap"] --> c["Milestones"] --> d["Areas"]
    d --> e["Work items with acceptance criteria"]
    e --> f["Failing tests"]
    f --> g["Small commits"]
    g --> h(["Accepted by the merge queue"])
```

| Stage | Output |
|---|---|
| Design spec | The source of truth in `design/`: goals, libraries, style, audience and workflows. |
| Roadmap | The current state and target state of each area. |
| Milestones | Groups of areas delivered together. |
| Areas | Rows of the roadmap, each a piece of the project. |
| Work items | Small technical units, each with Gherkin acceptance criteria. Each area becomes a tests item and a code item. |
| Failing tests | Written from the criteria before any implementation. |
| Small commits | One work item implemented per attempt. |

The agent always produces the full chain. A later agent therefore works from a tightly specified plan, whether or not the user took part in earlier stages.

### Decisions at each stage
<!--raw-typst #label("vision:decisions-at-each-stage") -->

```mermaid
flowchart TB
    next["Agent calls maid_next"]
    draft["Agent drafts the stage output"]
    ask{"Does the user want a say?"}
    guide["User guides: answers, edits, approves"]
    delegate["User declines or delegates: agent decides"]
    record["Decision recorded in the design with its origin"]
    gate{"maid checks the gate"}
    done(["Next stage"])

    next --> draft --> ask
    ask -->|"yes"| guide --> record
    ask -->|"no"| delegate --> record
    record --> gate
    gate -->|"gaps remain"| draft
    gate -->|"pass"| done
```

Every stage in the pipeline follows this loop. The user can guide any stage, refuse any stage, or delegate the whole project. Each decision is recorded with an origin of `user`, `agent` or `default`, so any choice can be revisited later. maid checks each gate with deterministic conditions, not with the agent's own statement that work is complete.

### From commit to acceptance
<!--raw-typst #label("vision:from-commit-to-acceptance") -->

```mermaid
sequenceDiagram
    participant A as Agent
    participant M as maid
    participant B as Beads
    participant Q as Merge queue

    A->>M: work_claim
    M->>B: claim a ready work item
    B-->>M: claim and lease granted
    M-->>A: worktree and context packet
    A->>M: work_submit with commit
    M->>Q: rebase, check, score
    alt all checks pass and score meets the minimum
        Q->>Q: apply commit to the maid branch
        Q->>B: close the work item
        B-->>M: dependent work items become ready
        M-->>A: accepted
    else a check fails
        M-->>A: rejection report, branch unchanged
    end
```

The agent submits a commit and maid applies it. The merge queue rebases the submission on the latest main branch. It runs the format check, lint, owned-path check, acceptance-test protection check, the work item's acceptance tests and the full test suite. The commit is accepted only if its acceptance tests pass, no previously passing test fails, and its changes stay inside the work item's owned paths. The score ranks passing attempts and enforces a minimum, but tests decide acceptance. A tests item must be closed before its code item becomes ready, so tests always come first.

## Goals
<!--raw-typst #label("vision:goals") -->

- **Guided progression:** When an agent connects to maid, maid tells the agent the current phase, the next step and the context to read.
- **Design as the source of truth:** The design in `./design` is the single specification of the project. It defines the goals, libraries, code style, audience, use and workflows. The roadmap divides the design into milestones and tasks. Each roadmap task becomes one or more Beads work items. Each work item has acceptance tests in `./spec`. The tests give an objective measure of completion. Tests stay out of the roadmap. Generated docs and diagrams from code can be placed in `./docs`. The flow runs from `./design` to `./src` and `./docs`, with Beads defining the work items and `./spec` defining the tests.
- **Any amount of input:** The user can give as much or as little information as they want. The agent makes decisions the user does not wish to make. Maid presents the agent with the necessary templates and questions to generate the artifacts it needs to create the design spec. which is anything in the `./design` folder. Maid should present to the agent structured decisions. The agent may choose to pass the decision to the user through an elicitation method or it may not. 
- **Cheap parallel implementation:** A large agent does the design and the decomposition. Smaller agents do the implementation, in parallel. The total cost is a fraction of the cost of a large agent alone.
- **Mechanical acceptance:** maid accepts or rejects work by measurement, not by the opinion of an agent. The primary measure is tests. Secondary measures are lines of code, dependencies and benchmarks. 
- **Modular context:** The design is divided into parts, chapters and sections. An agent can read one section without reading the rest.
- **Progress that humans can see:** A human can see the state of the project at any time: what is specified, accepted, implemented, tested and verified.
- **Any agent, any language:** maid works with any agent that can use MCP tools. maid works with projects in any programming language.
- **Reuse existing tools:** maid uses existing tools where they do the job: git, the task store, formatters, linters, test runners and metrics tools.

## Non-goals
<!--raw-typst #label("vision:non-goals") -->

- **No human project management:** maid does not provide boards, sprints, time tracking, comments or customer portals. An optional adapter can copy maid state to such a tool. No adapter is planned for v1.
- **No git hosting:** maid does not host repositories or provide pull requests. maid uses local git. An optional adapter can open pull requests on a forge. No adapter is planned for v1.
- **No formatter, linter or test framework of its own:** maid runs the tools that the project selects.
- **No agent launching in v1:** maid does not start agents in v1. Agents connect to maid and pull work.
- **No multi-user roles in v1:** v1 is for one developer and many agents on one machine. The design must not prevent roles later.

## Success measures
<!--raw-typst #label("vision:success-measures") -->

| Measure | Target |
|---|---|
| Work items accepted on the first or second attempt by a small agent | Set after the calibration benchmark runs. |
| Cost of a project built with maid, compared with a large agent alone | Set after the same benchmark project is built both ways. |
| Accepted commits that break a previously passing test | 0 |
| Time for a new agent to start useful work after it connects | One `maid_next` call |

## How maid feels to use
<!--raw-typst #label("vision:how-maid-feels-to-use") -->

- **Few user prompts:** maid asks the user only for information that only the user has. It asks every question of a phase in one message. The design agent makes all other decisions and records them as decisions that the user can change. Each extra user turn costs the user time and costs an expensive model turn.
- **Plain prompts:** The user asks the agent to work on the project in plain words. maid tells the agent which tasks are available. The user does not need special syntax.
- **Guidance:** Metrics, formatting, tests, documentation and code graphs show agents what a successful commit is. They do not slow development. Code graphs help agents work with small parts of the code.
- **Any language:** maid measures any language with language-independent measures. Adapters add better measures for each language, a few languages first.

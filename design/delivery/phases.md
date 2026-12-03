---
style: ears
summary: >
  The fixed progression that maid guides every project through, from bootstrap
  to verified code. Defines each phase, its outputs, its gate, the depth levels
  and how maid_next tells an agent what to do.
links: [vision, work-breakdown, definition-of-done, interfaces]
---

# Phases and gates
<!--raw-typst #label("phases") -->

## Overview
<!--raw-typst #label("phases:overview") -->

| Phase | Main agent | Outputs | Gate |
|---|---|---|---|
| Bootstrap | design | project mode, depth, profile, `AGENTS.md`, `design/index.md` | Bootstrap gate |
| Intent | design + user | vision, glossary, constraints | Intent gate |
| Requirements | design | requirement chapters | Requirements gate |
| Architecture | design | component chapters and choices | Architecture gate |
| Interfaces | design | contracts and schemas | Interfaces gate |
| Plan | design, then test | work items with acceptance criteria, then acceptance tests | Plan gate |
| Build | build | accepted submissions | Build gate |
| Verify | design | updated item states, generated `docs/` where configured | Verify gate |

Build and verify repeat for each work item. A change to the specification during build goes back to the phase that owns the changed item.

## Requirements
<!--raw-typst #label("phases:requirements") -->

### Single entry point
<!--raw-typst #label("phases:single-entry-point") -->

When an agent calls `maid_next`, maid shall return the current phase, the next step, the reason for the step, the sections to read, the tools to use, the gate conditions and the questions for the user.

### Hints in every response
<!--raw-typst #label("phases:hints-in-every-response") -->

The MCP server shall end the response of each tool with a one-line hint that names the next tool to call.

### Phase state
<!--raw-typst #label("phases:phase-state") -->

The MCP server shall derive the current phase from the design store, the task store and the state store, and shall not depend on memory of a previous session.

### Tool exposure by phase
<!--raw-typst #label("phases:tool-exposure-by-phase") -->

While the project is in a phase before plan, the MCP server shall refuse calls to the work item tools and shall return the step from maid_next.

### Tool list notification
<!--raw-typst #label("phases:tool-list-notification") -->

When the phase changes, the MCP server shall send a `tools/list_changed` notification to each connected client that supports it.

### Deterministic gates
<!--raw-typst #label("phases:deterministic-gates") -->

The MCP server shall evaluate each gate condition with a deterministic check, and shall not accept a statement from an agent as evidence that a condition is met.

### Direct chapter edits
<!--raw-typst #label("phases:direct-chapter-edits") -->

The design store shall let an agent change any chapter directly. maid shall not record an approver or gate an edit on chapter status.

### Plan all work at once
<!--raw-typst #label("phases:plan-all-work-at-once") -->

When the design agent plans, the design agent shall create work items for every accepted requirement that is not implemented, in one plan.

### Current and target state
<!--raw-typst #label("phases:current-and-target-state") -->

The design agent shall record a non-empty current state and a non-empty target state of each area side by side in the roadmap.

### No repeated questions
<!--raw-typst #label("phases:no-repeated-questions") -->

When the user has answered a question, maid shall record the answer in the design, and agents shall not ask it again.

### One message for all questions
<!--raw-typst #label("phases:one-message-for-all-questions") -->

The MCP server shall instruct agents to ask the user every question of a step in one message.

### Project mode
<!--raw-typst #label("phases:project-mode") -->

When maid starts in a project without a design, maid shall detect whether the project is new, has existing code, or has an existing design in another format.

### Existing code
<!--raw-typst #label("phases:existing-code") -->

Where the project has existing code, maid shall instruct the design agent to write draft design sections from the code, and from `docs/` where a generator exists, for human acceptance.

### Bootstrap gate
<!--raw-typst #label("phases:bootstrap-gate") -->

The bootstrap gate shall require a project mode, a depth level and a profile.

### Intent gate
<!--raw-typst #label("phases:intent-gate") -->

The intent gate shall require an accepted vision with at least one goal and at least one non-goal, and a glossary.

### Requirements gate
<!--raw-typst #label("phases:requirements-gate") -->

The requirements gate shall require that each goal links to at least one accepted requirement and that each requirement passes its style validator.

### Architecture gate
<!--raw-typst #label("phases:architecture-gate") -->

The architecture gate shall require that each accepted requirement links to at least one component.

### Interfaces gate
<!--raw-typst #label("phases:interfaces-gate") -->

The interfaces gate shall require a contract for each boundary between components.

### Plan gate
<!--raw-typst #label("phases:plan-gate") -->

The plan gate shall require that each accepted requirement is linked to a work item, and that each work item has acceptance tests that fail on the current main branch.

### Build gate
<!--raw-typst #label("phases:build-gate") -->

The build gate for a work item shall be the acceptance rule of the merge queue.

### Verify gate
<!--raw-typst #label("phases:verify-gate") -->

The verify gate shall require that each requirement in the work item traces to code and to passing tests.

### Ask for missing information
<!--raw-typst #label("phases:ask-for-missing-information") -->

If information is missing, then the agent shall ask the user.

### Continue unblocked work
<!--raw-typst #label("phases:continue-unblocked-work") -->

While an answer is missing, the agent shall continue with work that does not need it.

## Requirements: depth levels
<!--raw-typst #label("phases:requirements-depth-levels") -->

The user selects a depth level during bootstrap. The depth level sets which sections each gate requires.

| Level | For | Requires |
|---|---|---|
| sketch | prototypes | vision with one goal, a few requirements, no non-functional requirements, no contracts |
| standard | most projects | all core chapters, contracts at component boundaries |
| rigorous | high-risk work | standard, plus non-functional requirements and a threat model |

### Raise the depth level
<!--raw-typst #label("phases:raise-the-depth-level") -->

When the user raises the depth level, maid shall report the new gaps through `maid_next` and shall not discard existing items.

## Example: maid_next response
<!--raw-typst #label("phases:example-maid_next-response") -->

```yaml
phase: requirements
step: Define requirements for the area "merge queue"
why: Vision accepted; the goal "mechanical acceptance" has no requirements
read: [vision, glossary, acceptance]
tools: [design_write]
done_when:
  - each goal links to at least one accepted requirement
  - each requirement passes the EARS validator
ask_user:
  - Should a human approve merges in the review band?
```

## Clients that do not reload the tool list
<!--raw-typst #label("phases:clients-that-do-not-reload-the-tool-list") -->

Some MCP clients load the tool list once and ignore `tools/list_changed`. So maid lists every tool in every phase. Tools that the current phase does not allow refuse the call and return the next step.

## Requirements: agents and work items
<!--raw-typst #label("phases:requirements-agents-and-work-items") -->

### Task list
<!--raw-typst #label("phases:task-list") -->

When an agent calls `maid_next`, maid shall list every task that is ready for the agent, which can be none, one or several.

### Plain prompts
<!--raw-typst #label("phases:plain-prompts") -->

The MCP server shall instruct agents to call `maid_next` whenever the user asks them to work on the project.

### Any agent can take work
<!--raw-typst #label("phases:any-agent-can-take-work") -->

The MCP server shall hand tasks to any agent that connects through its tools.

### No role restriction
<!--raw-typst #label("phases:no-role-restriction") -->

The MCP server shall not restrict work items to a role or a named agent.

### Capable agent recommended
<!--raw-typst #label("phases:capable-agent-recommended") -->

When an agent plans work items, maid shall recommend a capable agent for the planning work.

### No requirement for a capable agent
<!--raw-typst #label("phases:no-requirement-for-a-capable-agent") -->

The MCP server shall not require a capable agent to call `work_plan`.

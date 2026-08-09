# Implementation Plan

## Change summary

- Goal: Ignore local Codex artifacts and only the regenerable graphify artifacts, while keeping the persistent graph and human-readable report trackable.
- Non-goals: Do not ignore the versioned `.quality/` baseline or change formatter policy.
- Repository and current-state evidence: `.gitignore` already ignores local reports, caches, and worktree directories; `.codex/` and `graphify-out/` are currently untracked local artifacts.
- Observable behavior or data boundary affected: Git status and formatter input only; tracked files are unaffected.

## Risk and decision analysis

- Primary risks: Accidentally hiding a versioned quality artifact or ignoring source files.
- Design uncertainty: Settled; `graph.json` and `GRAPH_REPORT.md` are retained as durable graph artifacts, while visualizations, caches, and metadata are regenerable.
- Compatibility and rollback considerations: Reversible two-line `.gitignore` change.
- Active workflow state: No implementation workflow state found.
- Applicable repository instructions and precedence: AGENTS.md and repository quality baseline; preserve `.quality/`.

## Change size and staging

- Estimated changed lines (additions + deletions): 2
- Change type: mechanical
- Applicable limit: 800
- Actual diff and affected call sites inspected: `.gitignore`, `git status`, and quality-gate failures inspected.
- Split required: no
- Smallest coherent first stage: Add both generated-directory patterns.
- Branch/PR sequence and dependencies: None.

## Selected skills

| Order | Skill | Why it is needed | Expected output |
| ----- | ----- | ---------------- | --------------- |
| 1 | implementation-orchestrator | Route and verify this small repository configuration change. | Direct implementation and validation evidence |

## Acceptance and validation

| ID | Criterion | Validation command/check | Expected oracle |
| ------ | --------- | ------------------------ | --------------- |
| AC-001 | `.codex/` and regenerable `graphify-out/` artifacts are ignored while `graph.json`, `GRAPH_REPORT.md`, and `.quality/` remain visible to Git. | `git check-ignore` and `git status --short` | Local artifacts are ignored; durable graph/report and quality baseline remain unignored. |
| AC-002 | The ignore-file change has valid whitespace and no unrelated source changes. | `git diff --check`, `git diff -- .gitignore` | Clean diff containing only the intended patterns. |

## Implementation steps

1. Add `.codex/` and `graphify-out/` to `.gitignore`.
2. Run the focused validation commands and inspect the final diff.

## Decision gates

- [x] Change is limited to local generated artifacts.
- [x] Focused validation passes.

## Completion evidence

- Required commands: `git check-ignore`, `git diff --check`.
- Files or artifacts to inspect: `.gitignore`, `git status --short`.
- Residual risks: Existing files already tracked by Git would remain tracked; no such tracked paths were found.

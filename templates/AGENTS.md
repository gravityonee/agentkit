# Agent instructions

## Before changing code
- Read the repository guidance, nearby code, and relevant tests/configuration first.
- Confirm the task's scope and acceptance criteria. For substantial changes, write or update a durable spec before implementation.
- Prefer the smallest coherent change and follow established project conventions.

## Parallel work
- Parallelize only independent tasks with explicit file ownership and deliverables.
- Give each worker an isolated Git worktree/branch when the host supports it. Do not let multiple workers edit the same files concurrently.
- The coordinating agent owns integration, conflict resolution, and final summary. A worktree is isolation, not a merge-conflict guarantee.
- If no parallel runner is available, execute sequentially and say so.

## Quality and safety
- Never claim a command or test passed unless it was run and its result observed.
- Do not expose credentials. Use environment variables or the project's secret manager; do not commit secret values.
- Preserve unrelated user changes. Ask before destructive operations or irreversible external actions.
- Review the final diff for correctness, scope, and accidental generated/secrets files.

## Memory
- Treat repository files as authoritative for current behavior. Shared memory is a hint, not proof.
- Store only concise, reusable, verified facts in Memora; include project scope and date/source where useful.
- Never store credentials, tokens, private keys, or raw sensitive logs. If Memora is unavailable, continue from repository context and report that limitation.

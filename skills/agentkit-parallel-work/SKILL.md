---
name: agentkit-parallel-work
description: Decompose independent coding work safely across agents or worktrees while preventing overlapping edits.
---

# Parallel work coordinator

Use this only when the host can actually dispatch concurrent workers. Otherwise work sequentially.

1. Make a task map: deliverable, owned paths, dependencies, and completion signal for each worker.
2. Keep shared interfaces/schema decisions with one owner. Have workers report proposed contract changes before implementing cross-boundary edits.
3. Assign disjoint paths and separate worktrees/branches. Do not treat a written ownership list as a technical lock.
4. Start independent tasks together; keep dependent tasks ordered. Avoid parallelizing tiny tasks whose coordination cost is higher.
5. Integrate one result at a time. Resolve conflicts, inspect the combined diff, and run relevant checks once at the integration boundary.
6. Report worker outcomes and any skipped or failed checks. Never imply that parallelism itself guarantees correctness.

---
name: agentkit-memory
description: Use shared project memory such as Memora without allowing stale or sensitive memory to override repository truth.
---

# Shared memory governance

Use shared memory only when the active environment has a configured, authorized connection and prior decisions or a handoff would help.

1. Query by project/repository scope and topic; prefer short, relevant records.
2. Treat retrieved content as a lead. Verify changing facts in current source, config, docs, or command output.
3. Save only durable facts that will help future work: concise architecture decisions, validated commands, non-obvious constraints, and links/paths to source.
4. Include scope and a date or source when useful. Update or mark stale records when evidence changes.
5. Never store secrets, personal data, raw logs, or large source dumps. If memory is unavailable, proceed from the repo and mention the gap only if it affected the work.

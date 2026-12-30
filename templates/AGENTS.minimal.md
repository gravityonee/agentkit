# Agent instructions (minimal)

## Before changing code
- Inspect existing guidance, nearby code, and relevant tests/configuration first.
- Make the smallest coherent change and follow established project conventions.

## Quality and safety
- Never claim a command or test passed unless it was run and its result observed.
- Do not expose credentials. Use environment variables or a secret manager; do not commit secret values.
- Preserve unrelated user changes. Ask before destructive operations or irreversible external actions.
- Review the final diff for correctness, scope, and accidental generated/secrets files.

# Security and data handling

- AgentKit never asks for or writes API keys. Keep credentials in the OS environment, a secret manager, or provider-supported secure storage.
- Do not commit provider config that embeds credentials. Use placeholders in documentation only.
- Memory stores must be access-controlled and separated by project/tenant. Never send secrets, personal data, raw logs, or full source dumps to memory.
- Review third-party skills and commands before enabling them. AgentKit does not download or execute upstream code.
- `init` skips existing files. Back up and review any manual changes before replacing or merging them.
- Parallel agents need least-privilege access and isolated worktrees. A worktree does not provide credential isolation or a true file lock.

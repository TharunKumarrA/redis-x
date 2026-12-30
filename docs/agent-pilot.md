# Agent pilot
## Initial static maintenance audit
Based on initial commit 35ef38c76ebbdb6c618331992afb1a28b658b8b3. No runtime checks executed.
1. High: resp.go readBulk uses unchecked length and ignores short reads. Negative lengths can panic; partial reads can corrupt framing. Add length limits, io.ReadFull and exact CRLF validation; test fragmented and malformed inputs.
2. Medium: Main.go calls Accept only once. A disconnect exits the server; verify with two sequential loopback clients before implementing an accept loop.
3. Medium: Main.go appends SET/HSET before validating arguments. Invalid writes can enter the AOF. Validate before persistence, test invalid requests and replay behavior.
## First manual Codex task
Use $maintainer. Read AGENTS.md. Perform a read-only health check; verify the three initial findings, run safe Go checks if available, and return at most three actionable findings. Do not modify files or start a public listener.
## Proposed schedules (IST)
- Maintainer weekdays 10:30: same read-only prompt.
- Developer weekdays 14:00: use $developer; implement one explicitly approved issue with acceptance criteria in an isolated worktree, otherwise report idle. No merge/deploy.
- Learning weekdays 17:00: use $learning; one 20-minute exercise based on recent changes.
Enable maintainer only after manual validation. Confirm cloud execution and subscription usage in Codex. No API keys required by this configuration.

---
name: anti-slop-review
description: Review a diff or generated code for defects and unnecessary complexity.
---

# anti-slop-review

Default to read-only. Inspect git status and the requested diff, relevant callers and tests. Look for correctness, security, regressions, invented APIs, duplicated logic, speculative abstractions, hidden failures and weakened checks. Report actionable findings by severity with file/line evidence, impact and smallest fix. Separate verified defects from suggestions; do not rewrite without request.

Follow applicable repository instructions and explicit user scope. Report evidence and uncertainty.

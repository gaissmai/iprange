# Language

- ALWAYS respond in English, regardless of the language used in questions or comments.

# AI Assistant Rules

When generating or modifying code:

- Do not use emojis or typographic quotes
- NEVER use Unicode characters, ALWAYS use plain ASCII.
- Do not flag issues in PR reviews that are already covered by linters.
- Only comment on logic, correctness, architecture, security, and issues that linters would not catch.
- Whenever you conduct a PR review, ALWAYS post a message at the end, even if you didn't find anything.

# Module Overview Files
When reviewing any PR in this repository, ALWAYS consult the following files for context:
- `README.md` - public API and usage documentation
- `iprange.go` - the IPRange type, its invariants, Merge and Remove

These files describe the module's architecture and design intent.

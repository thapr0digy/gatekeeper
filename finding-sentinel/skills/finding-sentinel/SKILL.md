---
name: finding-sentinel
description: >
  Use when validating security findings from threat model skills against actual code,
  verifying finding accuracy before publication, maintaining a cumulative threat model
  document, or when the user asks to "validate these findings", "check if these
  vulnerabilities are real", "verify threat model", "validate security report",
  or when chaining after openai-security-threat-model, security-threat-model,
  differential-review, openai-security-best-practices, or security-pen-tester output.
allowed-tools:
  - Read
  - Write
  - Grep
  - Glob
  - Bash
---

# Finding Sentinel

Two-phase validation of security findings against actual source code. Validates accuracy,
reclassifies severity based on exploitability evidence, and maintains a cumulative living
threat model document.

## When to Use

- After a threat model skill has produced findings — validate before acting on them
- Reviewing a security report file for accuracy against the current codebase
- Maintaining a cumulative threat model that evolves across releases
- Autonomous pipeline: threat model → validate → update cumulative doc

## When NOT to Use

- Producing threat models from scratch (use openai-security-threat-model or security-threat-model)
- Reviewing code changes for security regressions (use differential-review)
- Verifying that commits fix known findings (use fix-review)
- General code review without security findings to validate

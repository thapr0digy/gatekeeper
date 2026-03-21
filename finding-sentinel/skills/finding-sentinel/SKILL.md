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

---

## Rationalizations (Do Not Skip)

| Rationalization | Why It's Wrong | Required Action |
|-----------------|----------------|-----------------|
| "The finding looks legitimate, skip validation" | LLM-generated findings hallucinate file paths and code patterns | Run Phase 1 existence check on every finding |
| "It's only a Low severity, not worth validating" | Low findings can be misclassified; validation may upgrade them | Validate all findings — depth varies by severity, but none are skipped |
| "Phase 1 passed, the finding is real" | Existence ≠ exploitability; the code may exist but be unreachable | Phase 2 semantic/adversarial analysis is mandatory for surviving findings |
| "Too many findings, I'll validate the important ones" | Selection bias misses misclassified findings | Follow scaling behavior: Phase 1 on all, Phase 2 in severity order |
| "The cumulative doc is fine, I'll skip the update" | Stale cumulative docs erode trust in the whole system | Always update the cumulative doc with changelog |
| "I already know this codebase" | Familiarity causes confirmation bias toward existing findings | Validate against code, not memory |

---

## Quick Reference

### Invocation

| Mode | Command |
|------|---------|
| Report file | `/finding-sentinel <path-to-report.md>` |
| Report + cumulative | `/finding-sentinel <path-to-report.md> --cumulative <path-to-doc.md>` |
| Full options | `/finding-sentinel <path-to-report.md> --repo <path> --cumulative <path>` |
| Inline (after threat model) | `/finding-sentinel` |
| Inline + cumulative | `/finding-sentinel --cumulative <path-to-doc.md>` |

### Phase 1 Verdicts

| Verdict | Meaning | Next Step |
|---------|---------|-----------|
| `VERIFIED_EXISTS` | All references check out | Proceed to Phase 2 |
| `STALE_REFERENCE` | File exists, location shifted | Correct location, proceed to Phase 2 |
| `NOT_FOUND` | File/function/pattern missing | Mark as false positive, exclude from Phase 2 |

### Phase 2 Depth by Severity

| Severity | Depth | What's Checked |
|----------|-------|----------------|
| Critical / High | Full adversarial challenge | Data flow trace, upstream mitigations, counter-argument, exploitability |
| Medium | Semantic validation | Code context, pattern confirmation, obvious mitigations |
| Low | Contextual check | Pattern match, redundancy check |
| Informational | Skipped | Pass through as-is |

### Validation Confidence

| Level | Meaning |
|-------|---------|
| HIGH | Full code path traced end-to-end |
| MEDIUM | Pattern confirmed, data flow trace incomplete |
| LOW | Code exists but analysis inconclusive |
| UNVERIFIABLE | Code cannot be meaningfully analyzed |

### Finding Statuses

| Status | Meaning |
|--------|---------|
| CONFIRMED | Finding validated, severity unchanged |
| RECLASSIFIED | Finding validated, severity changed (see evidence) |
| REJECTED | Finding is a false positive |
| NOT_VALIDATED | Deferred due to scaling limits |
| PASS_THROUGH | Informational finding, skipped Phase 2 |

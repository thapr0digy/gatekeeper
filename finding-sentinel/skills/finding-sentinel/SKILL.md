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

---

## Workflow

### Input Resolution

1. **Report file mode** (argument provided): Read the file at the given path
2. **Inline mode** (no argument): Scan preceding conversation messages for the most recent skill output containing finding blocks. Use the same parsing heuristics from `references/finding-parser.md`. If no findings detected, prompt: "No findings detected in conversation. Provide a report file path."
3. **Repo validation**: If `--repo` not specified, verify CWD is a code repository by checking for project markers (`.git/`, `go.mod`, `package.json`, `Cargo.toml`, `pyproject.toml`, `pom.xml`, `src/` directory, or similar). If none found, abort: "CWD does not appear to be a code repository. Use `--repo <path>` to specify the code path."
4. **Cumulative doc**: If `--cumulative` specified, read and validate the existing doc (check `Format version: 1`). If file doesn't exist, will create after validation. If malformed or incompatible version, abort with error.

### Phase 1: Quick Scan

Run on ALL findings regardless of severity. Goal: eliminate false positives before deep analysis.

For each parsed finding:

1. **File existence** — `Glob` for the referenced file path. If not found, check for renames:
   - Try `git log --follow --diff-filter=R -- <file-path>` to detect renames
   - If git unavailable, `Grep` for the function name across the codebase
   - If found in exactly one new location → update reference, mark `STALE_REFERENCE`
   - If not found → verdict `NOT_FOUND`

2. **Symbol existence** — `Grep` for the function/symbol name within the file

3. **Line range check** — `Read` the file at the referenced line range. Verify lines are within bounds.

4. **Code snippet match** — If the finding quotes code, compare against actual file content. Allow minor whitespace differences. If snippet doesn't match but function exists:
   - `Grep` for distinctive tokens from the snippet within the file
   - If found at a different line → update reference, mark `STALE_REFERENCE`
   - If not found → verdict `NOT_FOUND`

5. **Assign verdict**: `VERIFIED_EXISTS`, `STALE_REFERENCE`, or `NOT_FOUND`

**Phase 1 output:** Display triage table:

| # | Original ID | Title | Severity | File | Verdict | Notes |
|---|-------------|-------|----------|------|---------|-------|

Findings marked `NOT_FOUND` are excluded from Phase 2 and marked as false positives in the final report.

### Phase 2: Deep Validation

Process surviving findings in severity order: Critical → High → Medium → Low. Informational findings skip Phase 2 entirely — they pass through as-is with status `PASS_THROUGH` and appear in the validation report summary table with their original severity unchanged.

**Scaling:** If >30 findings survived Phase 1, Phase 2 may not complete all. Process in severity order. Findings not reached get status `NOT_VALIDATED`.

#### Critical / High — Full Adversarial Challenge

For each finding:

1. **Read context** — `Read` 50 lines above and below the referenced code. Identify the enclosing function, class, and module.

2. **Trace entry points** — `Grep` for callers of the vulnerable function. Follow the call chain toward public entry points (HTTP handlers, CLI parsers, event listeners). Document the path.

3. **Identify mitigations** — Along the traced path, look for:
   - Input sanitization or validation
   - Authentication/authorization checks
   - Rate limiting or size constraints
   - Type checking that prevents the described attack vector
   - Framework-level protections (CSRF tokens, parameterized queries, etc.)

4. **Adversarial counter-argument** — Explicitly construct: "This is a false positive because [mitigations found]." Then challenge the counter-argument: "The counter-argument fails because [reason]" or "The counter-argument holds because [reason]."

5. **Classify exploitability** — Using `references/exploitability-model.md`:
   - Determine attacker model (who can reach this code?)
   - Determine attack order (1st/2nd/3rd order)
   - Assign composite rating

6. **Assign confidence** — Based on how far the trace got:
   - Full path traced → HIGH
   - Trace crossed into opaque boundary → MEDIUM
   - Analysis inconclusive → LOW
   - Cannot analyze → UNVERIFIABLE

7. **Verdict:** CONFIRMED, RECLASSIFIED, or REJECTED with evidence

#### Medium — Semantic Validation

1. **Read context** — `Read` 30 lines above and below
2. **Pattern confirmation** — Verify the described vulnerability pattern is present in the code
3. **Mitigation check** — Look for obvious upstream protections (no full trace)
4. **Classify exploitability** — Determine attacker model and attack order
5. **Assign confidence** — MEDIUM minimum (no full trace by design)
6. **Verdict** with evidence

#### Low — Contextual Check

1. **Read context** — `Read` the referenced function
2. **Pattern match** — Verify the code pattern matches the described issue
3. **Redundancy check** — Is this a subset of a higher-severity finding?
4. **Verdict** with brief evidence

#### Gap Detection (Passive)

While reading code during the steps above, note obvious vulnerability patterns NOT covered by existing findings:
- Unsanitized user input reaching a dangerous sink
- Missing authentication on a handler
- Hardcoded credentials or secrets
- Insecure cryptographic usage

Capture each gap as: file path, pattern observed, why it's concerning. Do NOT produce full findings — these are signals for the Potential Gaps section.

### Finding Matching (Cumulative Doc Updates)

When a cumulative doc exists, match incoming findings against existing entries before updating.

**Matching algorithm:**

1. **Exact match** — Same file path + same function name + same vulnerability pattern → same finding (update existing entry)
2. **Fuzzy match** — Same file + same vulnerability pattern but different function/line:
   - `Read` code at both locations
   - Same data flow, same sink, same root cause → same finding (update with new location)
   - Distinct instances of same pattern → separate findings
3. **No match** — New finding → assign next `TM-XXX` ID from cumulative doc sequence

**ID assignment timing:**
- New findings receive their `TM-XXX` ID during cumulative doc update (not during Phase 2 analysis)
- The validation report uses the **original producing skill ID** for new findings (since the `TM-XXX` hasn't been assigned yet during report generation)
- The Cumulative Doc Changelog section in the validation report shows the mapping: `[original-ID] → [assigned TM-XXX]`
- For existing findings that already have a `TM-XXX` in the cumulative doc, the validation report uses the `TM-XXX` ID

**File rename detection:**
- Try: `git log --follow --diff-filter=R -- <old-file-path>`
- If git unavailable: `Grep` for function name across codebase. Exactly one match → treat as rename.
- Multiple matches or no match → treat old finding as unresolved, new location as new finding.

**Reclassification:** After matching, apply reclassification using `references/reclassification-table.md`. Compare new exploitability rating against current severity. Update if the table dictates a change.

---

### Output Generation

After Phase 2 completes, generate two artifacts:

#### 1. Validation Report

**Filename:** `FINDING_VALIDATION_YYYY-MM-DD.md` in CWD. If exists, append sequence number (`-2`, `-3`).

Use the template from `references/output-templates.md`. See `examples/sample-validation-report.md` for a concrete example.

Write the report using the `Write` tool.

**Required sections:**
- Header with source, repo, cumulative doc path, date, counts
- Executive summary (2-3 sentences)
- Summary table (compact: ID, Original ID, Title, Original Sev, Validated Sev, Exploitability, Confidence, Status)
- Phase 1 triage results
- Phase 2 detailed validation (one subsection per finding)
- Reclassifications summary
- Rejected findings with reasoning
- Potential gaps
- Cumulative doc changelog (Added, Reclassified, Resolved → Archived, Unchanged count)
- **Not-re-reported findings**: Findings that exist in the cumulative doc but were NOT present in the latest producing skill report must appear in the validation report under a "Not Re-Reported" section. For each: show the `TM-XXX` ID, title, location, and whether the code still exists (active) or has changed (archived).
- **Informational findings**: Include in the summary table and Phase 1 triage with status `PASS_THROUGH`. They appear in the report but skip Phase 2 entirely.

#### 2. Cumulative Threat Model Document

If `--cumulative` was specified:

**New document (file doesn't exist):**
- Create with `Format version: 1` header
- Set `Last validated commit` to current `git rev-parse --short HEAD` (or `unknown` if git unavailable)
- Add all CONFIRMED and RECLASSIFIED findings as active entries
- Add any potential gaps to the Gaps section
- No archive section on first run

**Existing document (file exists):**
1. Parse existing entries and match against validated findings (see Finding Matching)
2. **Update matched findings:** Refresh evidence, exploitability, confidence, and `Code snapshot` (re-read the current vulnerable code for change detection). Update `Last validated` date. Append to validation history. Apply reclassification if applicable.
3. **Add new findings:** Assign next `TM-XXX` ID. Add to Active Findings with `First reported` = today.
4. **Archive check:** For existing findings NOT in the latest report:
   - Run `git diff <last-validated-commit>..HEAD -- <file-path>` (or compare code snapshot if git unavailable)
   - If code in the referenced function changed → move to Archive with reason
   - If code unchanged → keep active, add "not re-reported" note
   - Whitespace-only changes do not trigger archival
5. **Gap lifecycle:**
   - Add new gaps to Potential Gaps section
   - Gaps promoted by producing skill → tracked by finding matcher (they'll become active findings)
   - Gaps present 3+ runs without promotion → mark stale, move to Dismissed Gaps in Archive
   - Gaps with dismissal marker → move to Dismissed Gaps in Archive. Parse permissively: any line starting with `Dismissed` (case-insensitive) followed by a colon and any text. Examples: `**Dismissed:** 2026-03-21 — accepted risk`, `Dismissed: not applicable`, `dismissed: false positive`
6. Update header: `Last validated` date, commit hash, active/archived counts

See `examples/sample-cumulative-doc.md` for a concrete example.

Write (or overwrite) the cumulative doc using the `Write` tool.

---

## Error Handling

| Condition | Action |
|-----------|--------|
| No parseable findings in input | Abort: "No parseable findings found in input. Expected at least one finding block with a severity indicator and code reference." |
| Cumulative doc malformed or incompatible version | Abort: "Cumulative doc at [path] has format version [X], expected 1. Resolve manually." |
| Referenced file is binary or >10k lines | Skip finding, verdict `UNVERIFIABLE`, log warning |
| Phase 2 analysis inconclusive | Confidence `LOW`, preserve original severity, note "manual review recommended" |
| Git unavailable | Degrade: skip rename detection and commit-based archive triggers. Use code snapshot comparison. Set `Last validated commit` to `unknown (git unavailable)` and retain the previous commit hash in a `Previous known commit` field for recovery when git becomes available. |
| Cumulative doc path specified, file missing | Create new doc (bootstrap mode) |
| Code repo path missing or empty | Abort: "Code repository at [path] does not exist or is empty." |
| CWD has no source files (default repo) | Abort: "CWD does not appear to be a code repository. Use `--repo <path>` to specify the code path." |

## Scaling Behavior

Process findings in severity order: Critical → High → Medium → Low (Informational pass through as-is).

- Phase 1 runs on ALL findings (cheap)
- Phase 2 processes in severity order until complete or approaching context limits
- Unfinished findings get status `NOT_VALIDATED` with note: "Deferred — finding count exceeded practical analysis limits."
- `NOT_VALIDATED` findings do not trigger cumulative doc changes

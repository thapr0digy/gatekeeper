# Output Templates

Templates for the two artifacts produced by Finding Sentinel: the **Validation Report** and the **Cumulative Threat Model Document**.

---

## Validation Report Template

**Filename:** `FINDING_VALIDATION_YYYY-MM-DD.md` in CWD.

**Collision logic:** If the filename already exists, append a sequence number: `-2`, `-3`, etc. Check sequentially until an unused name is found.

```
FINDING_VALIDATION_2026-03-21.md     ← first run today
FINDING_VALIDATION_2026-03-21-2.md   ← second run today
FINDING_VALIDATION_2026-03-21-3.md   ← third run today
```

### Template

````markdown
# Finding Validation Report

| Field | Value |
|-------|-------|
| **Source Report** | `<path or "inline from conversation">` |
| **Producing Skill** | `<skill name that generated the findings>` |
| **Repository** | `<repo root path>` |
| **Cumulative Doc** | `<path or "N/A — not provided">` |
| **Validation Date** | YYYY-MM-DD |
| **Findings Received** | <total count from source> |
| **Confirmed** | <count> |
| **Reclassified** | <count> |
| **Rejected** | <count> |
| **Not Validated** | <count> |
| **Pass-Through** | <count> |

## Executive Summary

<2-3 sentences summarizing: how many findings were validated, key severity changes, overall posture assessment. Example: "Of 8 findings received, 5 were confirmed, 1 was reclassified from High to Low due to upstream sanitization, and 2 were rejected as false positives. The application has one confirmed Critical SQL injection that requires immediate remediation.">

## Summary Table

| # | Original ID | Title | Original Sev | Validated Sev | Exploitability | Confidence | Status |
|---|-------------|-------|--------------|---------------|----------------|------------|--------|
| 1 | <source-id> | <title> | <severity> | <severity> | <rating> | <HIGH/MEDIUM/LOW/UNVERIFIABLE> | <CONFIRMED/RECLASSIFIED/REJECTED/NOT_VALIDATED/PASS_THROUGH> |

## Phase 1: Triage Results

| # | Original ID | Title | Severity | File | Verdict | Notes |
|---|-------------|-------|----------|------|---------|-------|
| 1 | <source-id> | <title> | <severity> | `<file-path>` | VERIFIED_EXISTS / STALE_REFERENCE / NOT_FOUND | <brief note> |

**Excluded from Phase 2:** <list of NOT_FOUND IDs, or "None">

## Phase 2: Detailed Validation

### <#>. <Title> — <STATUS>

| Field | Value |
|-------|-------|
| **Original ID** | <source-id> |
| **Cumulative ID** | <TM-XXX or "New — pending cumulative doc update"> |
| **Original Severity** | <severity> |
| **Validated Severity** | <severity> |
| **Exploitability** | <composite rating from exploitability model> |
| **Attacker Model** | <who can reach this code> |
| **Attack Order** | <1st / 2nd / 3rd order> |
| **Confidence** | <HIGH / MEDIUM / LOW / UNVERIFIABLE> |
| **Location** | `<file-path>:<line-range>` |

**Evidence:**
<What was found in the code. Trace summary, relevant code snippets, data flow path.>

**Counter-Argument (Critical/High only):**
<"This is a false positive because..." → "The counter-argument fails/holds because...">

**Verdict:** <CONFIRMED / RECLASSIFIED / REJECTED> — <one-sentence rationale>

---

<Repeat for each finding processed in Phase 2>

## Reclassifications

| Original ID | Title | Original Sev | Validated Sev | Reason |
|-------------|-------|--------------|---------------|--------|
| <id> | <title> | <sev> | <sev> | <brief reason> |

<If none: "No findings were reclassified.">

## Rejected Findings

| Original ID | Title | Original Sev | Rejection Reason |
|-------------|-------|--------------|------------------|
| <id> | <title> | <sev> | <reason> |

<If none: "No findings were rejected.">

## Not Re-Reported Findings

Findings present in the cumulative doc but absent from the latest source report.

| TM ID | Title | Location | Code Status | Action |
|-------|-------|----------|-------------|--------|
| <TM-XXX> | <title> | `<file:line>` | Active (code unchanged) / Archived (code removed/changed) | Remains active / Moved to archive |

<If no cumulative doc: "N/A — no cumulative doc provided.">
<If all cumulative findings re-reported: "All cumulative findings were present in the latest report.">

## Potential Gaps

| # | File | Pattern Observed | Concern |
|---|------|------------------|---------|
| 1 | `<file-path>` | <what was noticed> | <why it matters> |

<If none: "No additional gaps detected during validation.">

## Cumulative Doc Changelog

| Action | Details |
|--------|---------|
| **Added** | <original-ID> → <TM-XXX>, <original-ID> → <TM-XXX> |
| **Reclassified** | <TM-XXX>: <old-sev> → <new-sev> |
| **Resolved → Archived** | <TM-XXX>: <reason> |
| **Unchanged** | <count> findings unchanged |

<If no cumulative doc: "N/A — no cumulative doc provided. Provide `--cumulative <path>` to enable tracking.">
````

### Field Descriptions

| Field | Description |
|-------|-------------|
| **Source Report** | Path to the input report file, or "inline from conversation" for inline mode |
| **Producing Skill** | The skill that generated the original findings (detected from report header or conversation context) |
| **Repository** | Absolute path to the repository root used for code validation |
| **Cumulative Doc** | Path to the cumulative threat model document, or "N/A" if not provided |
| **Validation Date** | Date the validation was performed (YYYY-MM-DD) |
| **Findings Received** | Total count of findings parsed from the source report |
| **Confirmed** | Count of findings validated with severity unchanged |
| **Reclassified** | Count of findings where severity was changed based on evidence |
| **Rejected** | Count of findings determined to be false positives |
| **Not Validated** | Count of findings deferred due to scaling limits (>30 findings) |
| **Pass-Through** | Count of Informational findings that skipped Phase 2 |
| **Original ID** | The finding ID from the producing skill's report (e.g., `THREAT-01`, `F-003`) |
| **Cumulative ID** | The `TM-XXX` ID in the cumulative doc; "New" if not yet assigned |
| **Exploitability** | Composite rating from `references/exploitability-model.md` |
| **Attacker Model** | Who can reach the vulnerable code (external unauthenticated, authenticated user, internal service, etc.) |
| **Attack Order** | How many steps from attacker-controlled input to the vulnerability (1st = direct, 2nd = one hop, 3rd = multi-hop) |
| **Confidence** | How complete the validation analysis was (HIGH/MEDIUM/LOW/UNVERIFIABLE) |
| **Code Status** (Not Re-Reported) | Whether the code referenced by the cumulative finding still exists unchanged ("Active") or has been removed/modified ("Archived") |

---

## Cumulative Threat Model Document Template

**Filename:** User-specified via `--cumulative <path>`. If the file doesn't exist, create it after validation completes. If it exists, update in place.

### Template

````markdown
# Cumulative Threat Model

| Field | Value |
|-------|-------|
| **Format Version** | 1 |
| **Repository** | `<repo root path>` |
| **Last Validated Date** | YYYY-MM-DD |
| **Last Validated Commit** | `<short SHA or "unknown">` |
| **Total Active Findings** | <count> |
| **Total Archived Findings** | <count> |

---

## Active Findings

### TM-001: <Title>

| Field | Value |
|-------|-------|
| **Severity** | <current validated severity> |
| **Original Severity** | <severity from first report> |
| **Exploitability** | <composite rating> |
| **Attack Order** | <1st / 2nd / 3rd order> |
| **Attacker Model** | <who can reach this code> |
| **Location** | `<file-path>:<line-range>` |
| **First Reported** | YYYY-MM-DD (by `<producing-skill>`) |
| **Last Validated** | YYYY-MM-DD |

**Code Snapshot:**
```<language>
<relevant code at time of last validation, 5-15 lines>
```

**Description:**
<What the vulnerability is, how it can be exploited, what the impact is.>

**Evidence:**
<Key evidence from the most recent validation — trace summary, mitigation status, exploitability reasoning.>

**Validation History:**
- YYYY-MM-DD: Initial validation — <status> (<producing-skill> <original-id>)
- YYYY-MM-DD: Re-validated — <status>, <notes>

---

<Repeat for each active finding, incrementing TM-XXX>

## Potential Gaps (Unconfirmed)

Patterns observed during validation that may warrant dedicated analysis but have not been confirmed as findings.

### GAP-001: <Brief Description>

| Field | Value |
|-------|-------|
| **Location** | `<file-path>:<line>` |
| **Pattern** | <what was observed> |
| **First Observed** | YYYY-MM-DD |
| **Status** | Open / Dismissed |

---

<Repeat for each gap>

## Archive

Findings that have been resolved, are no longer present in the codebase, or were dismissed.

### TM-005: <Title> — RESOLVED

| Field | Value |
|-------|-------|
| **Original Severity** | <severity when active> |
| **Resolved Date** | YYYY-MM-DD |
| **Reason** | <Code removed / Mitigated / False positive on re-review> |
| **Active Period** | YYYY-MM-DD → YYYY-MM-DD |

---

### Dismissed Gaps

| GAP ID | Description | Dismissed Date | Reason |
|--------|-------------|----------------|--------|
| GAP-002 | <description> | YYYY-MM-DD | <reason> |
````

### Field Descriptions (Cumulative Doc)

| Field | Description |
|-------|-------------|
| **Format Version** | Schema version for compatibility checks. Current: `1`. The skill checks this on load and aborts if incompatible. |
| **Last Validated Date** | Date of the most recent validation run against this cumulative doc |
| **Last Validated Commit** | Git short SHA at the time of last validation (from `git rev-parse --short HEAD`). "unknown" if not a git repo. |
| **Total Active / Archived** | Running counts updated on each validation |
| **Severity** | Current validated severity — may differ from original if reclassified |
| **Original Severity** | Severity from the first report that introduced this finding. Never changes. |
| **Code Snapshot** | A short snippet of the vulnerable code at last validation. Used for drift detection on future runs. |
| **First Reported** | Date and producing skill when the finding first appeared |
| **Last Validated** | Date of the most recent validation that confirmed this finding still exists |
| **Validation History** | Append-only log of each validation run that touched this finding. Shows status changes and reclassifications. |
| **Active Period** (Archive) | Date range from first reported to resolved. Shows how long the finding was active. |
| **Reason** (Archive) | Why the finding was archived: code removed, mitigated, or reclassified as false positive on re-review |

# Finding Parser Reference

Parsing heuristics for extracting structured findings from security skill output. Each format
section defines the recognition pattern, extracted fields, and concrete examples.

## Extracted Fields

Every parser attempts to extract these fields from each finding block:

| Field | Required | Description |
|-------|----------|-------------|
| `id` | No | Finding identifier (e.g., `TOB-AUTH-001`, `TM-003`, or positional `#1`) |
| `title` | Yes | Short description of the finding |
| `severity` | Yes | One of: Critical, High, Medium, Low, Informational |
| `file_path` | No | Referenced source file |
| `line_number` | No | Line or line range in the file |
| `code_snippet` | No | Quoted code from the finding |

If `id` is absent, assign a positional ID (`F-1`, `F-2`, ...) based on parse order.

---

## Format: Trail of Bits (`TOB-*`)

**Produced by:** `fix-review`

**Recognition pattern:**

```
/^###?\s+(TOB-[A-Z]+-\d+)[:\s]/m
```

Matches H2/H3 headings starting with a TOB-prefixed identifier like `TOB-AUTH-001`.

**Field extraction:**
- `id`: The `TOB-*` token from the heading
- `title`: Remainder of the heading after the ID
- `severity`: Look for `Severity: <level>` or `**Severity:** <level>` within the block (text between this heading and the next heading of equal or higher level)
- `file_path`: Match `File:\s*\x60?([^\x60\s]+)\x60?` or path-like tokens ending in known extensions (`.go`, `.ts`, `.tsx`, `.py`, `.rs`, `.java`, etc.)
- `line_number`: Match `:(\d+)` suffix on file path, or `Line[s]?\s*(\d+[-–]\d+|\d+)`
- `code_snippet`: Contents of fenced code blocks (` ``` `) within the block

**Example — raw input:**

```markdown
### TOB-AUTH-003: Missing CSRF Token Validation

**Severity:** High

The `/api/v1/users/update` endpoint accepts state-changing POST requests without
validating a CSRF token.

**File:** `backend/internal/handlers/user_handler.go:142`

​```go
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
    // No CSRF check
    var req UpdateUserRequest
​```
```

**Extracted fields:**

| Field | Value |
|-------|-------|
| `id` | `TOB-AUTH-003` |
| `title` | Missing CSRF Token Validation |
| `severity` | High |
| `file_path` | `backend/internal/handlers/user_handler.go` |
| `line_number` | `142` |
| `code_snippet` | `func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) { ...` |

---

## Format: STRIDE Threat Model (`TM-*`)

**Produced by:** `thinking-frameworks-skills:security-threat-model`

**Recognition pattern:**

```
/^###?\s+(TM-\d+)[:\s]/m
```

Matches headings with `TM-001` style identifiers.

**Field extraction:**
- `id`: The `TM-*` token
- `title`: Remainder of heading after ID
- `severity`: Look for `Risk:\s*(Critical|High|Medium|Low)` or `Severity:\s*<level>` or `Impact:\s*<level>` within the block
- `file_path` / `line_number` / `code_snippet`: Same heuristics as TOB format

**Example — raw input:**

```markdown
### TM-005: SQL Injection via Unsanitized Filter Parameter

**Category:** Tampering
**Risk:** High

The `ListAuditLogs` handler passes user-supplied `resource_type` directly into a
SQL query without parameterization.

**Location:** `backend/internal/handlers/audit_handler.go:89`

​```go
query := fmt.Sprintf("SELECT * FROM audit_logs WHERE resource_type = '%s'", resourceType)
​```
```

**Extracted fields:**

| Field | Value |
|-------|-------|
| `id` | `TM-005` |
| `title` | SQL Injection via Unsanitized Filter Parameter |
| `severity` | High |
| `file_path` | `backend/internal/handlers/audit_handler.go` |
| `line_number` | `89` |
| `code_snippet` | `query := fmt.Sprintf("SELECT * FROM audit_logs WHERE resource_type = '%s'", resourceType)` |

---

## Format: Differential Review (Severity-Prefixed Sections)

**Produced by:** `differential-review`

**Recognition pattern:**

```
/^##\s*(?:🔴\s*)?CRITICAL|(?:🟠\s*)?HIGH|(?:🟡\s*)?MEDIUM|(?:🟢\s*)?LOW/mi
```

Sections are grouped under severity headings. Individual findings are sub-items within each section, typically as H3 headings or bold-prefixed paragraphs.

**Field extraction:**
- `severity`: Derived from the parent section heading (the emoji + keyword)
- `id`: Assign positional IDs (`F-1`, `F-2`, ...) unless the finding has an explicit identifier
- `title`: The H3 heading or bold text introducing the finding
- `file_path`: Match `File:\s*\x60?([^\x60:\s]+)\x60?` or inline path references with known extensions
- `line_number`: Match `:(\d+)` after file path, or standalone `line\s+(\d+)` references
- `code_snippet`: Fenced code blocks within the finding sub-section

**Example — raw input:**

```markdown
## 🔴 CRITICAL

### Hardcoded JWT Secret in Configuration

**File:** `backend/internal/config/config.go:23`

The JWT signing key is hardcoded as a string literal rather than loaded from
an environment variable.

​```go
var jwtSecret = []byte("super-secret-key-change-me")
​```

## 🟡 MEDIUM

### Verbose Error Messages Expose Stack Traces

**File:** `backend/internal/middleware/error.go:45`
```

**Extracted fields (first finding):**

| Field | Value |
|-------|-------|
| `id` | `F-1` (positional) |
| `title` | Hardcoded JWT Secret in Configuration |
| `severity` | Critical |
| `file_path` | `backend/internal/config/config.go` |
| `line_number` | `23` |
| `code_snippet` | `var jwtSecret = []byte("super-secret-key-change-me")` |

---

## Format: Security Best Practices (Numeric IDs)

**Produced by:** `openai-security-best-practices`

**Recognition pattern:**

```
/^###?\s*(\d+)[\.\):\s]/m
```

Findings are numbered items (1, 2, 3...) typically nested under severity section headings or
presented as a flat numbered list with inline severity.

**Field extraction:**
- `id`: Numeric identifier, normalized to `BP-<number>` (e.g., `BP-1`, `BP-2`)
- `title`: Text following the number on the heading line
- `severity`: From parent severity section heading, or inline `Severity:\s*<level>`, or `\[<level>\]` tag
- `file_path` / `line_number` / `code_snippet`: Same heuristics as other formats

**Example — raw input:**

```markdown
## High Severity

### 1. Insecure Direct Object Reference in Role Assignment

**File:** `backend/internal/handlers/role_handler.go:67`

Users can modify role assignments by changing the `role_id` parameter without
ownership verification.

### 2. Missing Rate Limiting on Authentication Endpoint

**File:** `backend/internal/handlers/auth_handler.go:31`
```

**Extracted fields (first finding):**

| Field | Value |
|-------|-------|
| `id` | `BP-1` |
| `title` | Insecure Direct Object Reference in Role Assignment |
| `severity` | High |
| `file_path` | `backend/internal/handlers/role_handler.go` |
| `line_number` | `67` |
| `code_snippet` | (none) |

---

## Format: Freeform Markdown (Structural Signals)

**Produced by:** `openai-security-threat-model` and other unstructured output

**Recognition rules:**

A finding block is detected when an H2 or H3 heading contains:
- A severity keyword: `Critical`, `High`, `Medium`, `Low` (case-insensitive), OR
- A threat terminology keyword: `vulnerability`, `injection`, `bypass`, `exposure`,
  `overflow`, `traversal`, `escalation`, `deserialization`, `SSRF`, `XSS`, `CSRF`,
  `RCE`, `SQLi`, `XXE`, `IDOR`

AND the block body (text until the next heading of equal or higher level) contains at least one:
- File path reference: a token matching `[\w./-]+\.(go|ts|tsx|js|jsx|py|rs|java|rb|php|c|cpp|h|yml|yaml|json|toml|sql)`
- OR a code reference: a fenced code block (` ``` `)

**Field extraction:**
- `id`: Positional (`F-1`, `F-2`, ...)
- `title`: The heading text (minus any severity keyword prefix if present)
- `severity`: Extracted from heading keyword. If only a threat keyword is present (no severity), default to `Medium`
- `file_path` / `line_number` / `code_snippet`: Same heuristics as other formats

---

## Shared Heuristics

### File Path Extraction

Try patterns in order:
1. `File:\s*\x60?([^\x60\s]+)\x60?` — explicit "File:" label
2. `Location:\s*\x60?([^\x60\s]+)\x60?` — explicit "Location:" label
3. `\x60([\w./-]+\.(go|ts|tsx|js|jsx|py|rs|java|rb|php|c|cpp|h|yml|yaml|json|toml|sql))(:\d+)?\x60` — backtick-quoted path
4. Bare path token matching the extension pattern above, preceded by whitespace or start-of-line

### Line Number Extraction

Try patterns in order:
1. `:(\d+)` suffix immediately after a file path
2. `Lines?\s+(\d+)(?:\s*[-–]\s*(\d+))?` — explicit "Line 42" or "Lines 42-50"
3. `L(\d+)(?:-L?(\d+))?` — compact `L42` or `L42-L50` format

### Code Snippet Extraction

1. Fenced code blocks: ` ```[language]\n...\n``` `
2. Indented code blocks: 4+ spaces or tab-indented lines following a blank line
3. Inline code longer than 30 characters within backticks (fallback, low confidence)

### Severity Normalization

Map variant labels to canonical values:

| Input variants | Canonical |
|---------------|-----------|
| `critical`, `p0`, `sev-0`, `🔴 critical` | Critical |
| `high`, `p1`, `sev-1`, `important`, `🟠 high` | High |
| `medium`, `moderate`, `p2`, `sev-2`, `🟡 medium` | Medium |
| `low`, `minor`, `p3`, `sev-3`, `🟢 low` | Low |
| `informational`, `info`, `note`, `🔵 info` | Informational |

---

## Error Case: No Parseable Findings

If none of the above formats match any blocks in the input — that is, zero finding blocks are
extracted after attempting all parsers — abort with this message:

```
No parseable findings found in input. Expected at least one finding block with a severity
indicator and code reference.
```

Do not attempt Phase 1 validation with zero findings. Prompt the user to provide a valid
report file or re-run the producing skill.

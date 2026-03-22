# Cumulative Threat Model — acme-api

| Field | Value |
|-------|-------|
| **Format version** | 1 |
| **Last validated** | 2026-03-21 |
| **Last validated commit** | `e7a2f03` |
| **Active findings** | 4 |
| **Potential gaps** | 2 |
| **Archived findings** | 2 |
| **Dismissed gaps** | 1 |

---

## Active Findings

### TM-001 — Path Traversal in File Download

| Field | Value |
|-------|-------|
| **Severity** | High |
| **Exploitability** | High |
| **Attacker Model** | External authenticated user |
| **Attack Order** | 1st order |
| **Confidence** | HIGH |
| **Location** | `src/handlers/files.go:89-104` |
| **First reported** | 2026-02-10 |
| **Last validated** | 2026-03-21 |

**Description:**
The `DownloadFile` handler takes a `filename` query parameter and joins it directly with the uploads directory using `filepath.Join`. No path traversal sanitization (e.g., rejecting `..` sequences) is applied, allowing an authenticated user to read arbitrary files from the server filesystem.

**Code snapshot:**
```go
func (h *FileHandler) DownloadFile(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("filename")
    path := filepath.Join(h.uploadsDir, name)
    http.ServeFile(w, r, path)
}
```

**Validation history:**
- 2026-02-10 — CONFIRMED (initial discovery, severity High)
- 2026-02-28 — CONFIRMED (code unchanged, still exploitable)
- 2026-03-21 — CONFIRMED (code unchanged)

---

### TM-004 — Reflected XSS in Error Page

| Field | Value |
|-------|-------|
| **Severity** | Low |
| **Exploitability** | Low |
| **Attacker Model** | External unauthenticated |
| **Attack Order** | 1st order |
| **Confidence** | HIGH |
| **Location** | `src/handlers/errors.go:58-72` |
| **First reported** | 2026-01-15 |
| **Last validated** | 2026-03-21 |
| **Reclassified** | High → Low (2026-03-21) |

**Description:**
The `RenderError` function reflects the request path into the error page template. The pattern is a textbook reflected XSS vector, but Go's `html/template` package contextually escapes all interpolated values, preventing script injection. The vulnerability is theoretical — the code smell persists but is fully mitigated by the framework.

**Code snapshot:**
```go
func RenderError(w http.ResponseWriter, r *http.Request, code int) {
    data := ErrorPageData{
        Code:    code,
        Message: http.StatusText(code),
        Path:    r.URL.Path,
    }
    errorTemplate.Execute(w, data)
}
```

**Validation history:**
- 2026-01-15 — CONFIRMED (severity High, no template engine review)
- 2026-02-10 — CONFIRMED (severity High, carried forward)
- 2026-03-21 — RECLASSIFIED High → Low (html/template auto-escaping confirmed)

---

### TM-006 — SQL Injection in User Search

| Field | Value |
|-------|-------|
| **Severity** | Critical |
| **Exploitability** | High |
| **Attacker Model** | External authenticated user (any logged-in user with search access) |
| **Attack Order** | 1st order |
| **Confidence** | HIGH |
| **Location** | `src/handlers/users.go:142-158` |
| **First reported** | 2026-03-21 |
| **Last validated** | 2026-03-21 |

**Description:**
The `SearchUsers` handler reads the `q` query parameter and interpolates it directly into a SQL query string without parameterization or escaping. Any authenticated user with access to the search endpoint can inject arbitrary SQL.

**Code snapshot:**
```go
func (h *UserHandler) SearchUsers(w http.ResponseWriter, r *http.Request) {
    query := r.URL.Query().Get("q")
    // ...
    rows, err := h.db.Query("SELECT id, name, email FROM users WHERE name LIKE '%" + query + "%'")
```

**Validation history:**
- 2026-03-21 — CONFIRMED (initial discovery, severity Critical)

---

### TM-007 — Insecure Deserialization in Webhook

| Field | Value |
|-------|-------|
| **Severity** | Medium |
| **Exploitability** | Medium |
| **Attacker Model** | External service (webhook sender with knowledge of endpoint URL) |
| **Attack Order** | 1st order |
| **Confidence** | MEDIUM |
| **Location** | `src/handlers/webhooks.go:87-105` |
| **First reported** | 2026-03-21 |
| **Last validated** | 2026-03-21 |

**Description:**
The `HandleIncoming` function deserializes the request body using `encoding/gob` with no `MaxBytesReader` wrapper and no HMAC signature verification. The endpoint is publicly accessible with no authentication middleware. A malicious payload could cause excessive memory allocation via deeply nested structures.

**Code snapshot:**
```go
func (h *WebhookHandler) HandleIncoming(w http.ResponseWriter, r *http.Request) {
    dec := gob.NewDecoder(r.Body)
    var event WebhookEvent
    if err := dec.Decode(&event); err != nil {
        // ...
    }
```

**Validation history:**
- 2026-03-21 — CONFIRMED (initial discovery, severity Medium)

---

## Potential Gaps

### GAP-001 — Hardcoded Production API Key

| Field | Value |
|-------|-------|
| **Location** | `src/config/app.go:23` |
| **First observed** | 2026-03-21 |
| **Runs observed** | 1 |

**Pattern:** Hardcoded API key `StripeKey = "sk_live_4eC39Hq..."` committed to source code. Production secret should be loaded from an environment variable or secrets manager.

---

### GAP-002 — Missing Authorization Check on Admin Endpoint

| Field | Value |
|-------|-------|
| **Location** | `src/handlers/admin.go:45` |
| **First observed** | 2026-02-28 |
| **Runs observed** | 2 |

**Pattern:** The `ListAllUsers` handler is registered under `/api/v1/admin/users` but only passes through `AuthMiddleware` (JWT validation). No role or permission check ensures the caller has admin privileges. Any authenticated user may be able to list all users.

---

## Archive

### Resolved Findings

#### TM-003 — Missing CSRF on State-Changing GET *(Resolved)*

| Field | Value |
|-------|-------|
| **Original Severity** | Medium |
| **Location** | `src/handlers/admin.go:112` |
| **First reported** | 2026-01-15 |
| **Archived** | 2026-03-21 |
| **Resolution** | Code changed — handler refactored to POST-only in commit `d92f1ab`; CSRF via GET is no longer possible |

**Validation history:**
- 2026-01-15 — CONFIRMED (initial discovery, severity Medium)
- 2026-02-10 — CONFIRMED (code unchanged)
- 2026-03-21 — Archived (code changed, vulnerability resolved)

---

#### TM-005 — Cleartext Password Logging *(Resolved)*

| Field | Value |
|-------|-------|
| **Original Severity** | Low |
| **Location** | `src/auth/legacy_login.go:34` |
| **First reported** | 2026-02-10 |
| **Archived** | 2026-03-21 |
| **Resolution** | Code removed — `legacy_login.go` was deleted in commit `a3f8c21` (auth refactor); the logging call no longer exists |

**Validation history:**
- 2026-02-10 — CONFIRMED (initial discovery, severity Low)
- 2026-02-28 — CONFIRMED (code unchanged)
- 2026-03-21 — Archived (file removed)

---

### Dismissed Gaps

#### GAP-003 — Verbose Error Messages in Debug Mode *(Dismissed)*

| Field | Value |
|-------|-------|
| **Location** | `src/middleware/recovery.go:18` |
| **First observed** | 2026-01-15 |
| **Runs observed** | 3 |

**Pattern:** Recovery middleware returns full stack traces in HTTP 500 responses when `DEBUG=true`. Debug mode is off in production by default.

**Dismissed:** 2026-03-21 — accepted risk; debug mode is gated by environment variable and never enabled in production deployments

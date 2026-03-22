# Finding Validation Report

| Field | Value |
|-------|-------|
| **Source Report** | `security-reports/threat-model-2026-03-20.md` |
| **Producing Skill** | `openai-security-threat-model` |
| **Repository** | `/home/dev/acme-api` |
| **Cumulative Doc** | `CUMULATIVE_THREAT_MODEL.md` |
| **Validation Date** | 2026-03-21 |
| **Findings Received** | 6 |
| **Confirmed** | 2 |
| **Reclassified** | 1 |
| **Rejected** | 1 |
| **Not Validated** | 0 |
| **Pass-Through** | 1 |

## Executive Summary

Of 6 findings received from the threat model report, 5 survived Phase 1 triage and 1 was eliminated as a false positive (referencing a file that no longer exists). Phase 2 confirmed a Critical SQL injection in the user search endpoint and a Medium insecure deserialization in the webhook handler. One High-severity XSS finding was reclassified to Low due to framework-level HTML escaping applied upstream. A reported race condition was rejected after confirming mutex protection on the shared resource.

## Summary Table

| # | Original ID | Title | Original Sev | Validated Sev | Exploitability | Confidence | Status |
|---|-------------|-------|--------------|---------------|----------------|------------|--------|
| 1 | THREAT-01 | SQL Injection in User Search | Critical | Critical | High | HIGH | CONFIRMED |
| 2 | THREAT-02 | Reflected XSS in Error Page | High | Low | Low | HIGH | RECLASSIFIED |
| 3 | THREAT-03 | Race Condition in Balance Update | Medium | — | — | HIGH | REJECTED |
| 4 | THREAT-04 | Insecure Deserialization in Webhook | Medium | Medium | Medium | MEDIUM | CONFIRMED |
| 5 | THREAT-05 | Cleartext Password Logging | Low | — | — | — | NOT_FOUND |
| 6 | THREAT-06 | Missing Rate Limit on Health Check | Informational | Informational | — | — | PASS_THROUGH |

## Phase 1: Triage Results

| # | Original ID | Title | Severity | File | Verdict | Notes |
|---|-------------|-------|----------|------|---------|-------|
| 1 | THREAT-01 | SQL Injection in User Search | Critical | `src/handlers/users.go` | VERIFIED_EXISTS | Function `SearchUsers` at L142 matches |
| 2 | THREAT-02 | Reflected XSS in Error Page | High | `src/handlers/errors.go` | STALE_REFERENCE | Moved from `src/web/errors.go`; function `RenderError` found at L58 |
| 3 | THREAT-03 | Race Condition in Balance Update | Medium | `src/services/billing.go` | VERIFIED_EXISTS | Function `UpdateBalance` at L203 matches |
| 4 | THREAT-04 | Insecure Deserialization in Webhook | Medium | `src/handlers/webhooks.go` | VERIFIED_EXISTS | Function `HandleIncoming` at L87 matches |
| 5 | THREAT-05 | Cleartext Password Logging | Low | `src/auth/legacy_login.go` | NOT_FOUND | File does not exist; `legacy_login.go` was removed in commit `a3f8c21` (auth refactor) |
| 6 | THREAT-06 | Missing Rate Limit on Health Check | Informational | `src/handlers/health.go` | VERIFIED_EXISTS | Pass-through, no Phase 2 |

**Excluded from Phase 2:** THREAT-05 (NOT_FOUND — file removed)

## Phase 2: Detailed Validation

### 1. SQL Injection in User Search — CONFIRMED

| Field | Value |
|-------|-------|
| **Original ID** | THREAT-01 |
| **Cumulative ID** | New — pending cumulative doc update |
| **Original Severity** | Critical |
| **Validated Severity** | Critical |
| **Exploitability** | High |
| **Attacker Model** | External authenticated user (any logged-in user with search access) |
| **Attack Order** | 1st order (user input flows directly to SQL query) |
| **Confidence** | HIGH |
| **Location** | `src/handlers/users.go:142-158` |

**Evidence:**
The `SearchUsers` handler reads `q` from the query string and interpolates it directly into a SQL query:

```go
func (h *UserHandler) SearchUsers(w http.ResponseWriter, r *http.Request) {
    query := r.URL.Query().Get("q")
    // ...
    rows, err := h.db.Query("SELECT id, name, email FROM users WHERE name LIKE '%" + query + "%'")
```

Traced the call chain: `main.go:89` registers `GET /api/v1/users/search` → `AuthMiddleware` (checks JWT, no input sanitization) → `SearchUsers`. No parameterized query, no input escaping anywhere in the path. The `AuthMiddleware` validates the JWT token but does not inspect or sanitize query parameters.

**Counter-Argument:**
"This is a false positive because the endpoint requires authentication, limiting access to logged-in users." The counter-argument fails because any authenticated user (including those with minimal privileges) can exploit this. Authentication restricts who can reach the endpoint but does not sanitize the input. The attack surface includes every user with a valid session.

**Verdict:** CONFIRMED — Direct SQL string concatenation with user input, no parameterization or escaping. Exploitable by any authenticated user.

---

### 2. Reflected XSS in Error Page — RECLASSIFIED

| Field | Value |
|-------|-------|
| **Original ID** | THREAT-02 |
| **Cumulative ID** | TM-004 (existing in cumulative doc) |
| **Original Severity** | High |
| **Validated Severity** | Low |
| **Exploitability** | Low |
| **Attacker Model** | External unauthenticated (error pages are public) |
| **Attack Order** | 1st order (error message reflected in response) |
| **Confidence** | HIGH |
| **Location** | `src/handlers/errors.go:58-72` |

**Evidence:**
The `RenderError` function does include the request path in the error page:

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

However, tracing upstream: `errorTemplate` is parsed from `templates/error.html` which uses Go's `html/template` package. The `{{.Path}}` reference in the template is automatically HTML-escaped by Go's template engine. Verified the template import at `src/handlers/errors.go:12`:

```go
import "html/template"
```

Go's `html/template` contextually escapes all interpolated values, preventing script injection. The finding would only be valid if `text/template` were used instead. The vulnerability is theoretical — the pattern exists but is fully mitigated by the framework.

**Counter-Argument:**
"This is a false positive because Go's html/template auto-escapes all output." The counter-argument holds — `html/template` provides contextual escaping that covers this exact scenario. The path value cannot break out of the HTML context. However, the pattern of reflecting request paths in error pages is still a code smell. Reclassifying to Low rather than rejecting.

**Verdict:** RECLASSIFIED (High → Low) — Vulnerable pattern exists but is fully mitigated by `html/template` auto-escaping. Theoretical risk only.

---

### 3. Race Condition in Balance Update — REJECTED

| Field | Value |
|-------|-------|
| **Original ID** | THREAT-03 |
| **Cumulative ID** | New — not added to cumulative doc (rejected) |
| **Original Severity** | Medium |
| **Validated Severity** | — |
| **Exploitability** | — |
| **Attacker Model** | — |
| **Attack Order** | — |
| **Confidence** | HIGH |
| **Location** | `src/services/billing.go:203-230` |

**Evidence:**
The `UpdateBalance` function does modify shared state, but the finding missed the mutex acquired at the top of the function:

```go
func (s *BillingService) UpdateBalance(ctx context.Context, userID string, amount int64) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    current, err := s.repo.GetBalance(ctx, userID)
    // ... read-modify-write within lock
```

The `s.mu` field is a `sync.Mutex` initialized in `NewBillingService()` at `src/services/billing.go:35`. The read-modify-write cycle is fully protected. Additionally, the database call uses `SELECT ... FOR UPDATE` within a transaction (`src/repositories/billing.go:67`), providing a second layer of protection at the database level.

**Verdict:** REJECTED — The race condition described in the finding does not exist. The shared resource is protected by both an application-level mutex and a database-level row lock.

---

### 4. Insecure Deserialization in Webhook — CONFIRMED

| Field | Value |
|-------|-------|
| **Original ID** | THREAT-04 |
| **Cumulative ID** | New — pending cumulative doc update |
| **Original Severity** | Medium |
| **Validated Severity** | Medium |
| **Exploitability** | Medium |
| **Attacker Model** | External service (webhook sender with knowledge of endpoint URL) |
| **Attack Order** | 1st order (POST body deserialized directly) |
| **Confidence** | MEDIUM |
| **Location** | `src/handlers/webhooks.go:87-105` |

**Evidence:**
The `HandleIncoming` function reads the request body and deserializes it using `encoding/gob`:

```go
func (h *WebhookHandler) HandleIncoming(w http.ResponseWriter, r *http.Request) {
    dec := gob.NewDecoder(r.Body)
    var event WebhookEvent
    if err := dec.Decode(&event); err != nil {
        // ...
    }
```

`encoding/gob` can deserialize arbitrary Go types if they are registered. While the `WebhookEvent` struct limits the shape, a malicious payload could cause excessive memory allocation via deeply nested structures. The handler has no `MaxBytesReader` wrapper on `r.Body` and no HMAC signature verification.

The webhook endpoint is registered at `main.go:102` as `POST /api/v1/webhooks/incoming` with no authentication middleware — it is publicly accessible.

**Verdict:** CONFIRMED — Public endpoint deserializes untrusted input via `encoding/gob` with no size limits or signature verification. Medium severity is appropriate given the limited exploitability (DoS via memory exhaustion, not RCE).

---

## Reclassifications

| Original ID | Title | Original Sev | Validated Sev | Reason |
|-------------|-------|--------------|---------------|--------|
| THREAT-02 | Reflected XSS in Error Page | High | Low | Go `html/template` auto-escapes all interpolated values; vulnerability is theoretical only |

## Rejected Findings

| Original ID | Title | Original Sev | Rejection Reason |
|-------------|-------|--------------|------------------|
| THREAT-03 | Race Condition in Balance Update | Medium | Shared resource protected by `sync.Mutex` and database `SELECT FOR UPDATE`; race condition does not exist |

## Not Re-Reported Findings

Findings present in the cumulative doc but absent from the latest source report.

| TM ID | Title | Location | Code Status | Action |
|-------|-------|----------|-------------|--------|
| TM-002 | Weak Session Token Entropy | `src/auth/session.go:45` | Active (code unchanged) | Remains active |
| TM-003 | Missing CSRF on State-Changing GET | `src/handlers/admin.go:112` | Archived (handler refactored to POST-only in `d92f1ab`) | Moved to archive |

## Potential Gaps

| # | File | Pattern Observed | Concern |
|---|------|------------------|---------|
| 1 | `src/config/app.go:23` | Hardcoded API key: `StripeKey = "sk_live_4eC39Hq..."` | Production API key committed to source code; should use environment variable |

## Cumulative Doc Changelog

| Action | Details |
|--------|---------|
| **Added** | THREAT-01 → TM-006, THREAT-04 → TM-007 |
| **Reclassified** | TM-004: High → Low (XSS mitigated by html/template) |
| **Resolved → Archived** | TM-003: Handler refactored to POST-only, CSRF no longer applicable |
| **Unchanged** | 2 findings unchanged (TM-001, TM-002) |

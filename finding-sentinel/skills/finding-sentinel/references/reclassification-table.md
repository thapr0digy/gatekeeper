# Reclassification Table

Maps original severity × exploitability rating to reclassified severity.

| Original Severity | Exploitability Rating | Reclassified Severity | Action |
|---|---|---|---|
| Critical | CONFIRMED EXPLOITABLE | Critical | No change |
| Critical | LIKELY EXPLOITABLE | High | Downgrade — partial mitigations reduce impact |
| Critical | CONDITIONALLY EXPLOITABLE | Medium | Downgrade — requires specific preconditions |
| Critical | THEORETICAL | Low | Downgrade — mitigations neutralize the threat |
| High | CONFIRMED EXPLOITABLE | Critical | Upgrade — more exploitable than originally assessed |
| High | LIKELY EXPLOITABLE | High | No change |
| High | CONDITIONALLY EXPLOITABLE | Medium | Downgrade |
| High | THEORETICAL | Low | Downgrade |
| Medium | CONFIRMED EXPLOITABLE | High | Upgrade |
| Medium | LIKELY EXPLOITABLE | Medium | No change |
| Medium | CONDITIONALLY EXPLOITABLE | Medium | No change |
| Medium | THEORETICAL | Low | Downgrade |
| Low | CONFIRMED EXPLOITABLE | High | Upgrade — unexpectedly exploitable |
| Low | LIKELY EXPLOITABLE | Medium | Upgrade |
| Low | CONDITIONALLY EXPLOITABLE | Low | No change |
| Low | THEORETICAL | Low | No change |
| Informational | Any | Informational | Never reclassified — pass through as-is, Phase 2 skipped |

## Reclassification Rule

Reclassification requires explicit evidence — the validation report must cite specific code paths,
mitigations, or entry points that justify the change. Original severity is always preserved alongside
reclassified severity for audit trail.

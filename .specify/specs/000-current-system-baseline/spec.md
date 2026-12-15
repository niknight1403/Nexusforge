# Current System Baseline: NexusForge

**Status**: Observed baseline, not a feature proposal or a release acceptance.
**Reference**: NexusForge development commit `2521a5764ad7ad5faaaadfc4f458f824805fac13`.

## Actors and workflows

| ID | Actor and goal | Observed behavior and limits |
|---|---|---|
| NX-01 | Operator opens Hub in a browser | Root serves the embedded app; `/healthz` confirms process status only. When configured, the session token unlocks API actions; invalidated access clears private UI state. |
| NX-02 | Operator evaluates a model route and uses chat | Provider status distinguishes configuration from a live result. Chat accepts one bounded JSON request and rejects malformed/trailing values, sends bounded history, and does not persist conversations on the server. Remote routes require the operator flag. |
| NX-03 | Maintainer inspects the GitHub portfolio | A configured read token lists authorized repositories; the search spans repository pages. Inspection displays source evidence or an explicit empty/error state; a selected target is required to request an integration candidate. |
| NX-04 | Maintainer accepts an integration candidate | A confirmed source, target, category and revision produces one locally stored roadmap task, not a patch, branch, PR, deploy or job dispatch. Exact retries may reuse the accepted receipt during upstream failure. The browser only offers explicit retries of unconfirmed saves and checks the receipt against the requested revision. |
| NX-05 | Maintainer views stored plans | Roadmap lists newest first with a stable ID tie-break, search across stored tasks and pages of 20. Transient errors and malformed success responses leave the last valid list visible. Auth loss clears stored view data. |
| NX-06 | Android user opens the same service | The Java shell requires an HTTPS URL and opens the served UI in a WebView. It does not include Go, a hosting service or provider keys. Unsupported/unreachable service paths must not be presented as working. |
| NX-07 | Operator audits the repository portfolio | The separate Go portfolio CLI operates on classifications, findings, policy and verified state; it is not the browser roadmap worker. |

## Storage and acceptance boundaries

- The production HTTP server limits total request-read time to 30 seconds,
  in addition to its existing header and idle timeouts. Chat request bodies
  remain size-bounded and authenticated routes retain their existing contracts.
- Roadmap persists on a shared local volume with file locks, verified exact retries
  and a maximum of 1,000 distinct tasks. Capacity is explicit HTTP 409, not eviction.
- Local HTTP, Chromium and restart evidence exist. The production endpoint,
  physical Android behavior and real model availability require separate verification.
- Integration suggestions are grounded in repository evidence. No automatic external
  installation, autonomous multi-repo write or release is established by this baseline.

The capability comparison can be downloaded on explicit request as a local,
versioned, allowlisted JSON report. It is not uploaded or persisted by the API.

Capability comparisons also disclose omitted-config counts by reason, without
exporting paths or inferring feature absence.

GitHub inventory errors distinguish the local access token from the configured
GitHub credential. Only fixed diagnostic codes are emitted for upstream failures.

The nexus-scan CLI also supports a separately versioned private GitHub batch
export using explicit repository or owner selection and the read-only inventory.
Remote partial coverage stays visible and failed scans preserve existing output.
The original local checkout export and single-repository API contracts remain.

The Orbit Atlas interface embeds its static artwork and CSS in the Go binary.
Android uses matching native colors and launcher artwork but loads the current
interface from its configured server. Installing a new APK alone does not
update the server-supplied interface.

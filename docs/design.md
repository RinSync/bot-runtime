# Build independently hosted applications

Status: draft / 0.1.0

One application identity may serve many community installations. Persist dispatch deduplication keyed by origin and event ID; lease workers with fencing tokens; retry with backoff; community authority rechecks scopes. No global gateway; worker failover does not imply application state replication.

## Acceptance criteria

- Component follows the versioned protocol and fails closed on unsupported versions.
- Unit and integration tests cover invalid inputs and authorization failures.
- Cross-instance behavior is verified with independent authorities before claiming compatibility.
- No secrets in Git; document known limitations and deployment requirements.

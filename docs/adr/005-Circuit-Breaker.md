### 📄 ADR 005: Circuit Breaker + Local Cache for Entitlement Checks

**Date**: February 24, 2026  
**Status**: Approved

#### Context

UC-3 (playback ≤2s) and UC-8 (4K quality) require real-time entitlement checks via gRPC to `user-service`. If `user-service` is down:

- Playback fails → violates UC-3
- Poor UX during partial outages

Options:

- Retry only → increases latency
- Cache + fallback → maintains UX

#### Decision

In `playback-service` (or gateway):

- Add **circuit breaker** (e.g., `sony/gobreaker`)
- On success, cache `{user_uuid → max_resolution_allowed}` in **local Redis** (TTL=5m)
- On circuit open, fallback to cached value or block 4K

#### Consequences

##### Positive

- ✅ Maintains UC-3/UC-8 SLAs during partial outages
- ✅ Reduces load on `user-service`

##### Negative / Risks

- ⚠️ Risk of stale entitlements (mitigated by short TTL)
- ⚠️ Adds caching layer complexity

##### Trade-offs

We accept **bounded staleness** to ensure **resilient playback** — critical for user retention.

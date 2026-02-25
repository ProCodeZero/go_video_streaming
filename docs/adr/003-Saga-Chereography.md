### 📄 ADR 003: Saga Choreography for Distributed Transactions

**Date**: February 24, 2026  
**Status**: Approved

#### Context

Critical workflows span multiple services:

- **UC-9/11**: Video upload → transcode → publish
- **UC-8**: User subscribes → unlock 4K entitlement

Distributed transactions (2PC) are **not viable** in microservices (per Baeldung). We need a way to:

- Roll back on failure (e.g., transcoding error)
- Ensure idempotency
- Avoid blocking user experience

#### Decision

We will implement **Saga pattern via choreography**:

- Each step publishes an event (`VideoUploaded`, `TranscodeStarted`)
- On failure, compensating event is published (`TranscodeFailed` → `UploadCancelled`)
- All consumers are idempotent
- Global `trace_id` enables tracing

#### Consequences

##### Positive

- ✅ No central orchestrator → decentralized, scalable
- ✅ Aligns with Netflix’s event-driven model
- ✅ Supports UC recovery requirements

##### Negative / Risks

- ⚠️ Harder to debug end-to-end flow
- ⚠️ Requires dead-letter topics and retry logic

##### Trade-offs

We trade **transactional simplicity** for **resilience and scalability**, accepting eventual consistency where strong consistency isn’t required by UCs.

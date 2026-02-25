### 📄 ADR 006: Data Retention Policy per Use Case

**Date**: February 24, 2026  
**Status**: Approved

#### Context

Use cases define explicit retention:

- UC-6: Watch history retained **180 days**
- UC-14: Raw viewing logs kept **90 days**
- UC-10: Soft-deleted videos recoverable for **30 days**

Default Kafka retention (7 days) and no DB cleanup violate these.

#### Decision

Enforce retention at two layers:

1. **Kafka topics**: Set `retention.ms` per topic:
   - `watched.event.v1`: 15552000000 ms (180d)
   - `playback.started.v1`: 7776000000 ms (90d)
2. **Databases**:
   - `history-service`: `expires_at` column + daily cleanup job
   - `content-mgmt`: `deleted_at` + 30d purge job

#### Consequences

##### Positive

- ✅ Compliant with UC + GDPR
- ✅ Prevents unbounded storage growth

##### Negative / Risks

- ⚠️ Requires scheduled cleanup jobs
- ⚠️ Topic config must be version-controlled

##### Trade-offs

We add **operational jobs** to guarantee **regulatory compliance and cost control**.

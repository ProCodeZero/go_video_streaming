## 📄 **Service Communication Specification**

_Version 1.1 — Updated for Kafka, Saga, CQRS, and GDPR compliance_

### 1. **Purpose**

Define all inter-service communication patterns to ensure:

- Compliance with **microservices principles** (loose coupling, independent deployability)
- Alignment with **use case SLAs** (e.g., UC-1 ≤1.5s, UC-3 ≤2s)
- Support for **observability**, **resilience**, **data consistency**, and **GDPR**
- Full traceability of **admin actions** and **user entitlements**

---

### 2. **Architectural Principles**

| Principle                     | Enforcement                                                             |
| ----------------------------- | ----------------------------------------------------------------------- |
| **Database per Service**      | No cross-service DB access; all data shared via APIs/events             |
| **Event-Driven Choreography** | Async updates via **Kafka only**; no central orchestrator               |
| **Sync Only When User Waits** | gRPC used only for user-facing real-time paths (e.g., playback, search) |
| **Idempotency**               | All event consumers are idempotent                                      |
| **Polyglot Protocol**         | gRPC (sync), Avro over Kafka (async)                                    |
| **Saga Pattern**              | Used for distributed workflows (video upload, subscription activation)  |
| **CQRS**                      | Applied in `catalog-service`: PG (write), ES (read)                     |

> All async communication uses Kafka with Schema Registry + Avro.

---

### 3. **Communication Matrix**

| Producer Service | Consumer Service        | Trigger Event / API           | Pattern  | Protocol | Payload Contract           | Latency SLO  | Use Case(s)           |
| ---------------- | ----------------------- | ----------------------------- | -------- | -------- | -------------------------- | ------------ | --------------------- |
| `content-mgmt`   | `transcoder`            | `VideoUploaded`               | 🔁 Async | Kafka    | `video_uploaded.v1.avsc`   | ≤10s         | UC-9                  |
| `transcoder`     | `content-mgmt`          | `TranscodeFailed`             | 🔁 Async | Kafka    | `transcode_failed.v1.avsc` | ≤30s         | UC-9 (rollback)       |
| `content-mgmt`   | `catalog`               | `VideoPublished`              | 🔁 Async | Kafka    | `video_published.v1.avsc`  | ≤5s eventual | UC-9                  |
| `content-mgmt`   | `catalog`               | `VideoMetadataUpdated`        | 🔁 Async | Kafka    | `video_updated.v1.avsc`    | ≤5s          | UC-11                 |
| `content-mgmt`   | `interaction`           | `VideoDeleted`                | 🔁 Async | Kafka    | `video_deleted.v1.avsc`    | ≤10s         | Admin.Access.Recovery |
| `content-mgmt`   | `history`               | `VideoDeleted`                | 🔁 Async | Kafka    | `video_deleted.v1.avsc`    | ≤10s         | Admin.Access.Recovery |
| `user`           | `playback` _(implicit)_ | `CheckEntitlement(user_uuid)` | 🔄 Sync  | gRPC     | `entitlement.proto`        | ≤200ms       | UC-3, UC-8            |
| `interaction`    | `catalog`               | `RatingSubmitted`             | 🔁 Async | Kafka    | `rating_submitted.v1.avsc` | ≤3s          | UC-4                  |
| `history`        | `catalog`               | `PlaybackStarted`             | 🔁 Async | Kafka    | `playback_started.v1.avsc` | ≤5s          | UC-2                  |
| `history`        | `analytics`             | `WatchedEvent`                | 🔁 Async | Kafka    | `watched_event.v1.avsc`    | ≤1h batch OK | UC-14                 |
| `user`           | `analytics`             | `UserSubscribed`              | 🔁 Async | Kafka    | `user_subscribed.v1.avsc`  | ≤1h          | UC-13                 |
| `catalog`        | `gateway`               | `SearchVideos(query)`         | 🔄 Sync  | gRPC     | `catalog.proto`            | ≤1.5s        | UC-1                  |
| `catalog`        | `gateway`               | `GetVideo(video_uuid)`        | 🔄 Sync  | gRPC     | `catalog.proto`            | ≤800ms       | UC-2                  |

> **New rows reflect Saga choreography** (`VideoUploaded` → `TranscodeFailed`) and **CQRS separation** (`catalog` read model = ES).

---

### 4. **Protocol & Contract Management**

#### 4.1. Sync APIs (gRPC)

- **Location**: `/events/*.proto`
- **Versioning**: Semantic versioning (`v1`, `v2`)
- **Example**:
  ```protobuf
  // events/entitlement.proto
  service EntitlementService {
    rpc Check(EntitlementRequest) returns (EntitlementResponse);
  }
  ```

#### 4.2. Async Events (Kafka)

- **Format**: **Avro** with **Confluent Schema Registry**
- **Naming**: `{domain}.{action}.v1` (e.g., `video.published.v1`)
- **Retention**:
  - `*.published`, `*.updated`: **7 days**
  - `watched.event.v1`: **90 days** (UC-14 raw logs)
  - `playback.started.v1`: **180 days** (UC-6 history)
- **Schema Location**: `/events/*.avsc`

---

### 5. **Failure Handling Strategy**

| Failure Type               | Strategy                                        | Tooling                                    |
| -------------------------- | ----------------------------------------------- | ------------------------------------------ |
| **gRPC timeout**           | Retry (max 2x) + circuit breaker + local cache  | Go `grpc-go` + `sony/gobreaker`            |
| **Event processing error** | Dead-letter topic (DLT) + alert                 | Kafka DLT (`topic.DLT`)                    |
| **Consumer down**          | Offset replay on restart                        | Kafka consumer groups                      |
| **Data conflict**          | Optimistic locking (`version` field)            | DB-level `UPDATE ... WHERE version = ?`    |
| **Saga rollback**          | Compensating transaction (e.g., `UploadFailed`) | Idempotent event handler in `content-mgmt` |

---

### 6. **Data Consistency Model**

| Operation                      | Consistency Model                 | Rationale                                      |
| ------------------------------ | --------------------------------- | ---------------------------------------------- |
| Video search after upload      | **Eventual** (≤5s)                | User doesn’t wait; async indexing OK           |
| Rating update in UI            | **Optimistic UI + eventual sync** | Immediate feedback; backend sync in background |
| Subscription check at playback | **Strong** (real-time)            | User must not see 4K if not entitled           |
| Watch history retention        | **TTL-based deletion**            | GDPR compliance (180 days per UC-6)            |
| Video soft-delete              | **30-day recovery window**        | Admin.Access.Recovery (UC-10)                  |

> Eventual consistency + compensating transactions via Saga.

---

### 7. **Observability Requirements**

Each service must emit:

- **Metrics**: request rate, error rate, latency (Prometheus)
- **Logs**: structured JSON with `trace_id`, `span_id`, `user_uuid`
- **Traces**: OpenTelemetry-compatible spans for all sync calls
- **Event ACKs**: log successful event consumption with `kafka.offset`
- **Saga tracking**: log saga ID in all related events

---

### 8. **Security & Compliance**

- All gRPC calls: **mTLS + JWT context propagation**
- All Kafka topics: **encrypted at rest + in transit (TLS)**
- PII in events: **anonymized or hashed** (e.g., `user_uuid` instead of email)
- Audit log: all admin actions recorded in `content-mgmt` with:
  - `admin_uuid`
  - `action` (`upload`, `edit`, `delete`)
  - `target_uuid`
  - `timestamp`
- GDPR: raw logs retained **90d (UC-14)**, watch history **180d (UC-6)**, soft-deleted videos **30d (UC-10)**

---

### 9. **Appendices**

#### A. **Event Schema Examples**

```avro
// video_uploaded.v1.avsc
{
  "type": "record",
  "name": "VideoUploaded",
  "fields": [
    {"name": "video_uuid", "type": "string"},
    {"name": "title", "type": "string"},
    {"name": "uploaded_by_uuid", "type": "string"},
    {"name": "saga_id", "type": "string"}
  ]
}
```

```avro
// transcode_failed.v1.avsc
{
  "type": "record",
  "name": "TranscodeFailed",
  "fields": [
    {"name": "video_uuid", "type": "string"},
    {"name": "error_code", "type": "string"},
    {"name": "saga_id", "type": "string"}
  ]
}
```

#### B. **Kafka Topic Retention Policy**

| Topic                 | Retention | Purpose                    |
| --------------------- | --------- | -------------------------- |
| `video.published.v1`  | 7d        | Reindexing, recovery       |
| `video.updated.v1`    | 7d        | Metadata sync              |
| `watched.event.v1`    | 90d       | UC-14 analytics (raw logs) |
| `playback.started.v1` | 180d      | UC-6 watch history         |
| `video.deleted.v1`    | 30d       | Admin recovery (UC-10)     |

#### C. **References**

- [Baeldung: Microservices DB Design](https://www.baeldung.com/cs/microservices-db-design)
- [Netflix Microservices Architecture](https://coderfacts.com/case-studies/netflix-microservices-architecture/)
- Internal: `USE_CASE_SCENARIOS.md`, `ADR/00X-saga-pattern.md`

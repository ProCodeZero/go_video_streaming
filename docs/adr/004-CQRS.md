### 📄 ADR 004: CQRS in Catalog Service (PostgreSQL + Elasticsearch)

**Date**: February 24, 2026  
**Status**: Approved

#### Context

UC-1 requires **≤1.5s search response** with filters (genre, rating, views). A single PostgreSQL model cannot efficiently support:

- Admin writes (normalized, ACID)
- User reads (denormalized, full-text, aggregations)

Options:

- Single DB with complex indexing → risks write/read contention
- CQRS → separate write and read models

#### Decision

Apply **CQRS** in `catalog-service`:

- **Write model**: PostgreSQL (for admin edits)
- **Read model**: Elasticsearch (for UC-1 search)
- Sync via Kafka: `VideoMetadataUpdated` → reindex ES

#### Consequences

##### Positive

- ✅ Meets UC-1 latency SLA
- ✅ Decouples admin vs. user workloads
- ✅ Enables complex faceted search

##### Negative / Risks

- ⚠️ Eventual consistency between write/read models
- ⚠️ Adds Elasticsearch as operational dependency

##### Trade-offs

We accept **eventual consistency** (≤5s delay) to achieve **sub-second search performance** — a core user requirement.

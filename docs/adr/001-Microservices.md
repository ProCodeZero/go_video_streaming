# 001-Application-of-Microservices-Architecture-with-Database-per-Service-Principle

**Date**: February 24, 2026  
**Status**: Approved

## Context

The project starts as a new video platform with the following requirements:

- Support for 14 use cases (from search to analytics)
- Scalability to accommodate audience growth (similar to Netflix)
- Independent development and deployment of features (e.g., video upload vs. viewing history)
- Strict data isolation (GDPR, soft-delete, audit)

Two approaches were considered:

| Criterion          | Monolithic                                        | Microservices with "Database per Service"                                                                      |
| ------------------ | ------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| MVP Release Time   | + Faster (one database, one deployment)           | – Requires more infrastructure                                                                                 |
| Scalability        | – Entire stack scales together                    | + Only overloaded services (e.g., `history-service`)                                                           |
| Failure Isolation  | – Error in one module = failure of the entire app | + Failure in `analytics` does not affect `playback`                                                            |
| Team Independence  | – Everyone works in the same codebase             | + Each service is an independent product                                                                       |
| Netflix Compliance | – No                                              | + Yes (according to [coderfacts.com](https://coderfacts.com/case-studies/netflix-microservices-architecture/)) |
| Data Complexity    | + Single transaction (ACID)                       | – Requires event-driven consistency (Saga, Kafka)                                                              |

> **Key Assumption**: The project will develop in the long term, and flexibility is more important than the speed of the initial release.

## Decision

We will implement **microservices architecture** with the **"database per service"** principle, as recommended in [Baeldung](https://www.baeldung.com/cs/microservices-db-design) and realized in Netflix.

## Consequences

### Positive

- ✅ Compliance with Netflix architecture: fault isolation, targeted scaling
- ✅ Possibility to use **polyglot persistence** (PostgreSQL for subscriptions, Cassandra for history, ClickHouse for analytics)
- ✅ Clear boundaries of responsibility: each service is an independent module

### Negative / Risks

- ⚠️ Complexity in ensuring data consistency → requires Kafka + Saga
- ⚠️ Increased complexity in local development → mitigated by `docker-compose.yml`
- ⚠️ Inability to perform JOINs between services → resolved by data duplication through events

### Trade-offs

We are **sacrificing the simplicity of a monolith** for the sake of **scalability and long-term support**, which aligns with the business goals of the platform (growth, reliability, GDPR compliance).

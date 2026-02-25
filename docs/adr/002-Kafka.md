# 002-Selection-of-Kafka-as-the-Event-Bus-System

**Date**: February 24, 2026  
**Status**: Approved

---

## Context

To implement **asynchronous, event-driven communication between microservices** (e.g., video indexing after upload, updating statistics during playback, cascading deletions), a reliable messaging system is required. Key requirements include:

- Support for **high throughput** (thousands of events per second at peak load)
- **Reliable delivery with ordering guarantees** within a key (e.g., by `video_uuid`)
- **Long-term event storage** (up to 90 days for reprocessing analytics and data recovery)
- **Horizontal scalability** without downtime
- **Support for stream processing** to aggregate metrics in real-time
- **Compatibility with cloud infrastructure** (AWS/GCP/Azure or on-prem)

Two main options were considered: **Apache Kafka** and **RabbitMQ**.

| Criterion                  | Apache Kafka                                       | RabbitMQ                                                     |
| -------------------------- | -------------------------------------------------- | ------------------------------------------------------------ |
| **Data Model**             | Log — events are stored as an immutable sequence   | Queue/exchange — messages are consumed and deleted           |
| **Throughput**             | Very high (100K+ msg/s per node)                   | Moderate (10–50K msg/s per node)                             |
| **Event Storage**          | Built-in, long-term (days/weeks), with compaction  | Temporary; requires external storage for long-term retention |
| **Order Guarantees**       | Global per partition (key)                         | Only FIFO within a single queue                              |
| **Stream Processing**      | Native support via Kafka Streams, ksqlDB, Flink    | Requires external systems (e.g., Apache Spark)               |
| **Ecosystem**              | Rich (Schema Registry, Connect, MirrorMaker, UI)   | Moderate (Shovel, Federation, Prometheus plugin)             |
| **Operational Complexity** | Higher (requires ZooKeeper/KRaft, disk monitoring) | Lower (easier to deploy and debug)                           |
| **Usage in Netflix**       | Yes (primary backbone of event bus)                | No                                                           |

> **Key Assumption**: The project follows Netflix architecture, where **long-term event storage**, **reprocessing**, and **stream analytics** are critical (UC-13, UC-14, Admin.Access.Recovery).

---

## Decision

We will use **Apache Kafka** as the sole event bus system for all asynchronous interactions between microservices.

---

## Consequences

### Positive

- ✅ **Full compatibility with use cases UC-13/UC-14**: raw events (`watched.event`) are stored for up to 90 days and can be reprocessed to correct analytics errors.
- ✅ **Support for data recovery**: when deleting a video (UC-10), all related services can reprocess the `video.deleted` event even after a week.
- ✅ **Native integration with Flink/DuckDB**: allows building stream aggregates for administrator dashboards without additional ETL processes.
- ✅ **Consistency with Netflix architecture**: a proven pattern for scalable media platforms.

### Negative / Risks

- ⚠️ **Higher deployment complexity**: requires managing a Kafka cluster (can be mitigated by using managed services: Confluent Cloud, AWS MSK).
- ⚠️ **Disk space consumption**: events are stored for an extended period → monitoring disk usage and configuring retention policies is necessary.
- ⚠️ **Overhead for simple scenarios**: for one-time notifications (e.g., email), Kafka may be "heavy" — but this is offset by stack unification.

### Trade-offs

- We are **sacrificing the simplicity of RabbitMQ** for the **long-term flexibility of Kafka**, justified by the requirements for analytics and auditing.
- For synchronous calls (gRPC) and administrative tasks (email), Kafka is not used — only for **interservice data requiring reliability and reprocessing**.

---

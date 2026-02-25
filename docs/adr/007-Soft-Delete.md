### 📄 ADR 007: Soft-Delete with 30-Day Recovery Window

**Date**: February 24, 2026  
**Status**: Approved

#### Context

UC-10 requires admins to recover accidentally deleted videos within **30 days**. Hard delete violates this.

Options:

- Hard delete → simple but non-compliant
- Soft-delete → recoverable but requires cleanup

#### Decision

All deletions are **soft-delete**:

- `videos.status = 'deleted'`
- `videos.deleted_at = NOW()`
- `videos.deleted_by_uuid = admin_id`
- Background job purges records where `deleted_at < NOW() - INTERVAL '30 days'`
- Full audit log of all admin actions

#### Consequences

##### Positive

- ✅ Meets UC-10 recovery requirement
- ✅ Full audit trail for compliance

##### Negative / Risks

- ⚠️ Requires storage for "deleted" data
- ⚠️ Queries must filter `status != 'deleted'` by default

##### Trade-offs

We accept **temporary storage overhead** to enable **admin safety and auditability** — non-negotiable for content platforms.

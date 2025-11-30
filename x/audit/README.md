# Audit Module

Provides a tamper-evident log of module events so precinct operators and the public can trace the lifecycle of contests, ballots, tallies, and transmissions.

## State & Schemas
- **AuditRecord** (KV prefix: `audit/`)
  - `id`: unique hash or ULID for the record.
  - `module`: originating module (voting, precinct, tally, transmission).
  - `reference_id`: business identifier such as contest ID or transmission session.
  - `action`: normalized verb describing the event.
  - `actor`: device, validator, or operator initiating the action.
  - `timestamp`: block time in seconds.
  - `hash`: payload hash anchoring off-chain details.
  - `metadata`: JSON blob for structured context.

Defined in `proto/votantis/v1/audit.proto` for RPC access and client code generation.

## Messages & Services
- `RecordAudit` — persist a new audit record.
- `QueryAuditTrail` — retrieve a filtered slice of audit records for a module or reference.

# Precinct Module

Tracks registered polling locations, their operators, and cryptographic identity used when submitting ballots or tallies.

## State & Schemas
- **Precinct** (KV prefix: `precinct/`)
  - `id`: canonical precinct identifier.
  - `name`, `jurisdiction`: location metadata.
  - `registrar`: authority that enrolled the precinct.
  - `public_key`: key used to verify signed payloads from the site.

Represented by `Precinct` in `proto/votantis/v1/precinct.proto`.

## Messages & Services
- `RegisterPrecinct` — add a precinct and return its on-chain identifier.

Future CRUD endpoints (disable, rotate keys) can extend `PrecinctService` while reusing the same schema.

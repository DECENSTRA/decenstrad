# Tally Module

Aggregates precinct-level tallies for each contest and anchors receipts for transparency.

## State & Schemas
- **BallotTally** (KV prefix: `tally/`)
  - `contest_id`: contest identifier.
  - `yes_count`, `no_count`, `abstain_count`: aggregated counts.
  - `precinct_id`: origin of the tally report.

- **ContestTallySummary** (KV prefix: `summary/`)
  - `contest_id`: contest identifier.
  - `total_precincts`: number of precincts expected.
  - `submitted_precincts`: number of precincts that have reported.

The protobuf representation lives in `proto/votantis/v1/tally.proto`.

## Messages & Services
- `SubmitTally` — precinct devices send their aggregated counts.

Additional messages can extend `TallyService` to finalize totals or publish proofs, building on the same schemas.

# Testing

This directory contains test tooling and documentation that can be run independently from the main application directories.

## Test Areas

- [perf/backend/README.md](perf/backend/README.md): k6 performance testing for backend upload/download flows, scenario profiles, metric tags, and results.
- [../frontend/tests/perf/README.md](../frontend/tests/perf/README.md): Playwright browser benchmark for frontend crypto encryption/decryption timing.

## Quick Start

Run backend performance commands from [perf/backend/Makefile](perf/backend/Makefile).

Run frontend crypto benchmark commands from [../frontend/Makefile](../frontend/Makefile) using the `test-perf-crypto` target.

For backend k6 profile details (upload/download-only targets, history cleanup, fixtures, and optional execution modes), see [perf/backend/README.md](perf/backend/README.md).

For frontend benchmark configuration and output details, see [../frontend/tests/perf/README.md](../frontend/tests/perf/README.md).

## Observability

All `perf-run-*` commands write metrics to InfluxDB and are viewable in Grafana.

Grafana is available at [http://localhost:3000](http://localhost:3000) (default: admin/admin).

## Compose Stack

Performance make targets use the application stack in [../compose.yml](../compose.yml) together with the backend performance overlay in [perf/backend/compose.yml](perf/backend/compose.yml).

Grafana provisioning files are scoped under [perf/backend/observability](perf/backend/observability).

# Testing

This directory contains test tooling and documentation that can be run independently from the main application directories.

## Test Areas

- [perf/backend/README.md](perf/backend/README.md): k6 performance testing for backend upload/download flows, scenario profiles, metric tags, and results.

## Quick Start

Run performance commands from [perf/backend/Makefile](perf/backend/Makefile).

For the full command matrix (profiles, upload/download-only targets, history cleanup, fixtures, and optional execution modes), see [perf/backend/README.md](perf/backend/README.md).

## Observability

All `perf-run-*` commands write metrics to InfluxDB and are viewable in Grafana.

Grafana is available at [http://localhost:3000](http://localhost:3000) (default: admin/admin).

## Compose Stack

Performance make targets use the application stack in [../compose.yml](../compose.yml) together with the backend performance overlay in [perf/backend/compose.yml](perf/backend/compose.yml).

Grafana provisioning files are scoped under [perf/backend/observability](perf/backend/observability).

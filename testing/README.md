# Testing

This directory contains test tooling and documentation that can be run independently from the main application directories.

## Test Areas

- [perf/README.md](perf/README.md): k6 performance testing for backend upload/download flows, scenario profiles, metric tags, and results.

## Quick Start

This directory has its own [Makefile](Makefile) with performance workflow commands.

For the full command matrix (profiles, upload/download-only targets, history cleanup, fixtures, and optional execution modes), see [perf/README.md](perf/README.md).

## Observability

All `perf-run-*` commands write metrics to InfluxDB and are viewable in Grafana.

Grafana is available at [http://localhost:3000](http://localhost:3000) (default: admin/admin).

## Compose Stack

The testing Makefile uses the application stack in [../compose.yml](../compose.yml) together with the testing overlay in [compose.yml](compose.yml).

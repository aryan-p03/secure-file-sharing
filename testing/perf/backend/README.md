# k6 Performance Tests

This directory contains flow-based performance tests for the backend API.

The performance stack runs with the root application compose file in [../../../compose.yml](../../../compose.yml) plus the backend performance overlay in [compose.yml](compose.yml).

## Covered Flows

Setup-time flow (runs once before scenarios):

- Seed flow: POST /api/v1/auth/login -> POST /api/v1/files (per size) -> GET /api/v1/files (resolve seeded file IDs)

Runtime scenario flows (run continuously during each profile):

- Upload scenario flow: POST /api/v1/auth/login (cached per VU) -> POST /api/v1/files
- Download scenario flow: POST /api/v1/auth/login (cached per VU) -> GET /api/v1/files/{fileId} -> GET /api/v1/files/{fileId}/content

## File Size Matrix

- 256KB (small)
- 1MB (medium)
- 5MB (large)

## Size-User Matrix Strategy

Instead of one blended upload/download scenario, each run creates dedicated scenarios per size:

- `upload_256kb`, `upload_1mb`, `upload_5mb`
- `download_256kb`, `download_1mb`, `download_5mb`

Each scenario has its own VU target by profile so you can isolate whether regressions are caused by:

- payload size pressure (1MB and 5MB for larger-file behavior)
- concurrency pressure (higher VUs on the same size)
- endpoint-specific behavior (upload vs download)

Metrics are tagged for slice-and-compare dashboards as follows:

- Flow metrics (`flow_duration_ms`, `flow_error_rate`) include `profile`, `file_size_label`, `flow`, `user_target`, and `test_run_id`.
- Endpoint metrics (`endpoint_latency`, `endpoint_error_rate`, `endpoint_requests`) include `profile`, `file_size_label`, `endpoint`, and `test_run_id`.
- Transfer metrics (`transfer_throughput_mb_s`, `transfer_time_per_mb_s`) include the endpoint metric tags plus `direction`.

## Load Profiles

- smoke: ramp 5s, hold 20s, ramp down 5s (total 30s). Per flow by size: 256KB=1 VU, 1MB=1 VU, 5MB=1 VU.
- low: ramp 10s, hold 40s, ramp down 10s (total 1m). Upload by size: 256KB=1 VU, 1MB=1 VU, 5MB=1 VU. Download by size: 256KB=1 VU, 1MB=1 VU, 5MB=1 VU.
- moderate: ramp 15s, hold 75s, ramp down 15s (total 1m45s). Upload by size: 256KB=2 VUs, 1MB=1 VU, 5MB=1 VU. Download by size: 256KB=2 VUs, 1MB=1 VU, 5MB=1 VU.
- stress: ramp 20s, hold 120s, ramp down 20s (total 2m40s). Upload by size: 256KB=3 VUs, 1MB=2 VUs, 5MB=2 VUs. Download by size: 256KB=3 VUs, 1MB=2 VUs, 5MB=2 VUs.

Primary execution mode:

- Default runs use `ramping-vus` for predictable local resource usage and staged concurrency analysis.

Optional stable-load mode:

- Set `PERF_EXECUTOR=constant-arrival-rate` to run constant-arrival scenarios when you need fixed-rate comparisons.

Each run also seeds one file per size during setup so download flows have deterministic file IDs available.

## Auth Behavior

- Each VU authenticates once and reuses the cached auth session for the remainder of the test.
- With the longest profile at 2m40s, this stays well within the 15 minute token validity window.

## Run Commands

From the `testing/perf/backend` directory:

- make perf-run-smoke
- make perf-run-low
- make perf-run-moderate
- make perf-run-stress
- make perf-run-low-upload
- make perf-run-moderate-upload
- make perf-run-stress-upload

Download-only targets:

- make perf-run-low-download
- make perf-run-moderate-download
- make perf-run-stress-download

Observability and run history commands:

- make perf-observability-up
- make perf-observability-down
- make perf-reset
- make perf-reset-hard
- make perf-history-list
- make perf-history-delete-run RUN_NAME=smoke-YYYYMMDDHHMMSS
- make perf-history-clear
- make perf-generate-fixtures
- make perf-verify-data

Grafana URL: [http://localhost:3000](http://localhost:3000) (default credentials: admin/admin)

Each `perf-run-*` target performs `perf-reset` first to ensure a deterministic baseline before seeding and execution.
Each `perf-run-*` target also writes metrics to InfluxDB (`k6` database), so all runs appear in Grafana history.

## Results

Run metadata is written to `results/run-matrix.json` so you can inspect the exact user allocation per file size and profile.

Results are written to `results/summary.json`.

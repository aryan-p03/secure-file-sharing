# Frontend Crypto Benchmark (Playwright)

This benchmark measures browser-side timing for frontend crypto helpers only.

Measured functions:

- `buildEncryptedUploadRequest`
- `buildDecryptedDownload`

The benchmark does not call backend APIs and does not require auth.

By default, it runs on Chromium, Firefox, and WebKit.

## Run

From the `frontend` directory:

- `npm run test:perf:crypto`

Or via Make targets:

- `make test-perf-crypto`

## Output

Results are written to:

- `frontend/test-results/frontend-crypto-summary-chromium.json`
- `frontend/test-results/frontend-crypto-summary-firefox.json`
- `frontend/test-results/frontend-crypto-summary-webkit.json`

The output includes:

- run metadata (`timestamp`, `browser`, `headless`, `iterations`, `sizesMB`)
- summary stats (`avg`, `p50`, `p95`, `min`, `max`)
- raw iteration samples per size

## Configuration

Environment variables:

- `PERF_FRONTEND_ITERATIONS` (default: `10`)
- `PERF_FRONTEND_SIZES_MB` (default: `1,5,20,50,95`)
- `PERF_FRONTEND_OUTPUT_PATH` (default: `test-results/frontend-crypto-summary.json`)

export type PerfConfig = {
  iterations: number
  sizeMatrixMB: number[]
  outputPath: string
}

const DEFAULT_ITERATIONS = 10
const DEFAULT_SIZES_MB = [1, 5, 20, 50, 95]
const DEFAULT_OUTPUT_PATH = "test-results/frontend-crypto-summary.json"

function parsePositiveInt(name: string, raw: string | undefined, fallback: number): number {
  if (!raw) {
    return fallback
  }

  const value = Number.parseInt(raw, 10)
  if (!Number.isFinite(value) || value < 0) {
    throw new Error(`${name} must be a non-negative integer, received: ${raw}`)
  }

  return value
}

function parseSizeMatrix(raw: string | undefined): number[] {
  if (!raw) {
    return DEFAULT_SIZES_MB
  }

  const parsed = raw
    .split(",")
    .map((token) => token.trim())
    .filter(Boolean)
    .map((token) => Number.parseInt(token, 10))

  if (parsed.length === 0 || parsed.some((value) => !Number.isFinite(value) || value <= 0)) {
    throw new Error(
      `PERF_FRONTEND_SIZES_MB must be a comma-separated list of positive integers, received: ${raw}`
    )
  }

  return parsed
}

export function loadPerfConfig(env: NodeJS.ProcessEnv = process.env): PerfConfig {
  return {
    iterations: parsePositiveInt(
      "PERF_FRONTEND_ITERATIONS",
      env.PERF_FRONTEND_ITERATIONS,
      DEFAULT_ITERATIONS
    ),
    sizeMatrixMB: parseSizeMatrix(env.PERF_FRONTEND_SIZES_MB),
    outputPath: env.PERF_FRONTEND_OUTPUT_PATH ?? DEFAULT_OUTPUT_PATH,
  }
}

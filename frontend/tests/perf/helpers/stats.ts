export type MetricSummary = {
  avg: number
  p50: number
  p95: number
  min: number
  max: number
}

function percentile(sorted: number[], percentileValue: number): number {
  if (sorted.length === 0) {
    throw new Error("Cannot compute percentile for empty sample set")
  }

  const position = (percentileValue / 100) * (sorted.length - 1)
  const base = Math.floor(position)
  const remainder = position - base

  if (base + 1 >= sorted.length) {
    return sorted[base]
  }

  return sorted[base] + remainder * (sorted[base + 1] - sorted[base])
}

export function summarize(samplesMs: number[]): MetricSummary {
  if (samplesMs.length === 0) {
    throw new Error("Cannot summarize empty sample set")
  }

  const sorted = [...samplesMs].sort((a, b) => a - b)
  const total = samplesMs.reduce((sum, value) => sum + value, 0)

  return {
    avg: total / samplesMs.length,
    p50: percentile(sorted, 50),
    p95: percentile(sorted, 95),
    min: sorted[0],
    max: sorted[sorted.length - 1],
  }
}

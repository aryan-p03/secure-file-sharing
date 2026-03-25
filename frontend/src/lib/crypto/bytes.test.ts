import { describe, expect, it } from "vitest"
import { concatBytes, normalizeBytes, randomBytes } from "@/lib/crypto/bytes"

describe("bytes", () => {
  it("creates random bytes of requested length", () => {
    const bytes = randomBytes(16)
    expect(bytes).toBeInstanceOf(Uint8Array)
    expect(bytes.length).toBe(16)
  })

  it("normalizes bytes into a new buffer", () => {
    const input = new Uint8Array([1, 2, 3])
    const normalized = normalizeBytes(input)
    expect(normalized).toEqual(input)
    expect(normalized).not.toBe(input)
  })

  it("concatenates byte arrays", () => {
    const a = new Uint8Array([1, 2])
    const b = new Uint8Array([3, 4, 5])
    const merged = concatBytes(a, b)
    expect(merged).toEqual(new Uint8Array([1, 2, 3, 4, 5]))
  })
})

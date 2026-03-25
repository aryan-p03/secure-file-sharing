import { describe, expect, it } from "vitest"
import {
  base64ToBytes,
  base64ToString,
  bytesToBase64,
  bytesToString,
  stringToBase64,
} from "@/lib/crypto/encoding"

describe("encoding", () => {
  it("roundtrips strings via base64", () => {
    const input = "hello world"
    const encoded = stringToBase64(input)
    const decoded = base64ToString(encoded)
    expect(decoded).toBe(input)
  })

  it("roundtrips bytes via base64", () => {
    const input = new TextEncoder().encode("binary data")
    const encoded = bytesToBase64(input)
    const decoded = base64ToBytes(encoded)
    expect(Array.from(decoded)).toEqual(Array.from(input))
  })

  it("decodes bytes to string", () => {
    const input = new TextEncoder().encode("hello")
    expect(bytesToString(input)).toBe("hello")
  })
})

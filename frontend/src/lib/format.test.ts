import { describe, expect, it } from "vitest"
import { formatBytes, formatDate } from "@/lib/format"

describe("format", () => {
  it("formats zero or empty bytes", () => {
    expect(formatBytes(0)).toBe("-")
  })

  it("formats byte sizes with units", () => {
    expect(formatBytes(512)).toBe("512 B")
    expect(formatBytes(1024)).toBe("1.0 KB")
    expect(formatBytes(1536)).toBe("1.5 KB")
    expect(formatBytes(10 * 1024)).toBe("10 KB")
    expect(formatBytes(1024 * 1024)).toBe("1.0 MB")
  })

  it("formats invalid dates as dash", () => {
    expect(formatDate("invalid")).toBe("-")
  })

  it("formats valid dates", () => {
    const value = "2024-01-02T00:00:00Z"
    const expected = new Intl.DateTimeFormat("en-GB", {
      day: "2-digit",
      month: "short",
      year: "numeric",
    }).format(new Date(value))
    expect(formatDate(value)).toBe(expected)
  })
})

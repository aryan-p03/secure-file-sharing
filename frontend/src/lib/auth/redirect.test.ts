import { describe, expect, it } from "vitest"
import { getSafeRedirectPath } from "@/lib/auth/redirect"

describe("redirect", () => {
  it("falls back when value is empty", () => {
    expect(getSafeRedirectPath(undefined)).toBe("/files")
    expect(getSafeRedirectPath("")).toBe("/files")
  })

  it("falls back when path is not allowed", () => {
    expect(getSafeRedirectPath("/admin")).toBe("/files")
  })

  it("keeps allowed paths with query/hash", () => {
    expect(getSafeRedirectPath("/files?tab=all")).toBe("/files?tab=all")
    expect(getSafeRedirectPath("/files/shared#recent")).toBe("/files/shared#recent")
  })
})

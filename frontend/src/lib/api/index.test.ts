import { describe, expect, it } from "vitest"
import { del, get, post, put, request } from "@/lib/api"

describe("api index", () => {
  it("re-exports api helpers", () => {
    expect(typeof get).toBe("function")
    expect(typeof post).toBe("function")
    expect(typeof put).toBe("function")
    expect(typeof del).toBe("function")
    expect(typeof request).toBe("function")
  })
})

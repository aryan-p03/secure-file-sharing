import { describe, expect, it, vi } from "vitest"
import { toAPIError } from "@/lib/api/errors"

vi.mock("axios", () => {
  return {
    isAxiosError: (err: unknown) => Boolean((err as { isAxiosError?: boolean })?.isAxiosError),
  }
})

describe("api errors", () => {
  it("returns api error payload for axios client errors", () => {
    const error = {
      isAxiosError: true,
      response: {
        status: 400,
        data: { code: "bad_request", description: "Bad" },
      },
    }

    expect(toAPIError(error)).toEqual({ code: "bad_request", description: "Bad" })
  })

  it("falls back for unknown errors", () => {
    const error = new Error("boom")
    expect(toAPIError(error)).toEqual({
      code: "internal_error",
      description: "Something went wrong. Please try again.",
    })
  })

  it("falls back for server errors", () => {
    const error = {
      isAxiosError: true,
      response: {
        status: 500,
        data: { code: "internal_error", description: "Nope" },
      },
    }

    expect(toAPIError(error)).toEqual({
      code: "internal_error",
      description: "Something went wrong. Please try again.",
    })
  })
})

import { describe, expect, it, vi } from "vitest"
import { request } from "@/lib/api/request"

const requestMock = vi.fn()
const toAPIErrorMock = vi.fn()

vi.mock("@/lib/api/client", () => ({
  apiClient: {
    request: (config: unknown) => requestMock(config),
  },
}))

vi.mock("@/lib/api/errors", () => ({
  toAPIError: (err: unknown) => toAPIErrorMock(err),
}))

describe("api request", () => {
  it("returns response data", async () => {
    requestMock.mockResolvedValueOnce({ data: { ok: true } })

    await expect(request<{ ok: boolean }>({ url: "/files" })).resolves.toEqual({ ok: true })
  })

  it("throws mapped api errors", async () => {
    const err = new Error("boom")
    const mapped = { code: "internal_error", description: "mapped" }
    requestMock.mockRejectedValueOnce(err)
    toAPIErrorMock.mockReturnValueOnce(mapped)

    await expect(request({ url: "/files" })).rejects.toEqual(mapped)
    expect(toAPIErrorMock).toHaveBeenCalledWith(err)
  })
})

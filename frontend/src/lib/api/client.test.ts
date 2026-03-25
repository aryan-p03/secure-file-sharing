import { describe, expect, it, vi } from "vitest"

async function setupClientTest() {
  vi.resetModules()

  let onRejected: ((error: unknown) => Promise<unknown>) | undefined

  const apiClientMock = Object.assign(vi.fn(), {
    defaults: { withCredentials: true },
    interceptors: {
      response: {
        use: vi.fn((_onFulfilled: unknown, rejected: (error: unknown) => Promise<unknown>) => {
          onRejected = rejected
        }),
      },
    },
    request: vi.fn(),
  })

  const createMock = vi.fn(() => apiClientMock)
  vi.doMock("axios", () => ({
    default: { create: createMock },
    create: createMock,
    AxiosError: class AxiosError extends Error {},
  }))

  const refreshAccessToken = vi.fn()
  vi.doMock("@/features/auth/api/auth.api", () => ({ refreshAccessToken }))

  await import("@/lib/api/client")

  if (!onRejected) {
    throw new Error("Interceptor not registered")
  }

  return { apiClientMock, refreshAccessToken, onRejected }
}

describe("api client", () => {
  it("does not retry auth endpoints", async () => {
    const { onRejected, refreshAccessToken } = await setupClientTest()
    const error = { response: { status: 401 }, config: { url: "/auth/login" } }

    await expect(onRejected(error)).rejects.toBe(error)
    expect(refreshAccessToken).not.toHaveBeenCalled()
  })

  it("retries after refresh", async () => {
    const { onRejected, refreshAccessToken, apiClientMock } = await setupClientTest()
    refreshAccessToken.mockResolvedValueOnce(undefined)
    apiClientMock.mockResolvedValueOnce({ data: "ok" })

    const error = { response: { status: 401 }, config: { url: "/files" } }
    await expect(onRejected(error)).resolves.toEqual({ data: "ok" })
    expect(refreshAccessToken).toHaveBeenCalledTimes(1)
    expect(apiClientMock).toHaveBeenCalledTimes(1)
  })

  it("queues requests during refresh", async () => {
    const { onRejected, refreshAccessToken, apiClientMock } = await setupClientTest()
    let resolveRefresh: () => void = () => {}
    const refreshPromise = new Promise<void>((resolve) => {
      resolveRefresh = resolve
    })
    refreshAccessToken.mockReturnValueOnce(refreshPromise)
    apiClientMock.mockResolvedValue({ data: "ok" })

    const error1 = { response: { status: 401 }, config: { url: "/files" } }
    const error2 = { response: { status: 401 }, config: { url: "/files/1" } }

    const pending = onRejected(error1)
    const queued = onRejected(error2)

    resolveRefresh()

    await expect(Promise.all([pending, queued])).resolves.toEqual([{ data: "ok" }, { data: "ok" }])
    expect(refreshAccessToken).toHaveBeenCalledTimes(1)
    expect(apiClientMock).toHaveBeenCalledTimes(2)
  })
})

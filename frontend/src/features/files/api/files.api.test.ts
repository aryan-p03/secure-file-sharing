import { describe, expect, it, vi } from "vitest"
import { renameFile } from "@/features/files/api/files.api"

const requestMock = vi.fn()

vi.mock("@/lib/api", () => ({
  del: vi.fn(),
  get: vi.fn(),
  post: vi.fn(),
  request: (config: unknown) => requestMock(config),
}))

describe("files api", () => {
  it("calls PATCH rename endpoint", async () => {
    requestMock.mockResolvedValueOnce(undefined)

    await renameFile("file-123", { encryptedFileName: "enc-name" })

    expect(requestMock).toHaveBeenCalledWith({
      method: "PATCH",
      url: "/files/file-123",
      data: { encryptedFileName: "enc-name" },
    })
  })
})

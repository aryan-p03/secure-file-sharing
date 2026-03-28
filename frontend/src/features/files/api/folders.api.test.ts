import { describe, expect, it, vi } from "vitest"
import { renameFolder } from "@/features/files/api/folders.api"

const requestMock = vi.fn()

vi.mock("@/lib/api", () => ({
  get: vi.fn(),
  post: vi.fn(),
  request: (config: unknown) => requestMock(config),
}))

describe("folders api", () => {
  it("calls PATCH rename endpoint", async () => {
    requestMock.mockResolvedValueOnce(undefined)

    await renameFolder("folder-123", { encryptedFolderName: "enc-folder" })

    expect(requestMock).toHaveBeenCalledWith({
      method: "PATCH",
      url: "/folders/folder-123",
      data: { encryptedFolderName: "enc-folder" },
    })
  })
})

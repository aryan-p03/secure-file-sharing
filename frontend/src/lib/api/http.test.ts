import { describe, expect, it, vi } from "vitest"
import { del, get, post, put } from "@/lib/api/http"

const requestMock = vi.fn()

vi.mock("@/lib/api/request", () => ({
  request: (config: unknown) => requestMock(config),
}))

describe("api http", () => {
  it("builds get requests", () => {
    get("/files")
    expect(requestMock).toHaveBeenCalledWith({ method: "GET", url: "/files" })
  })

  it("builds post requests", () => {
    post("/files", { name: "doc" })
    expect(requestMock).toHaveBeenCalledWith({
      method: "POST",
      url: "/files",
      data: { name: "doc" },
    })
  })

  it("builds put requests", () => {
    put("/files/1", { name: "doc" })
    expect(requestMock).toHaveBeenCalledWith({
      method: "PUT",
      url: "/files/1",
      data: { name: "doc" },
    })
  })

  it("builds delete requests", () => {
    del("/files/1")
    expect(requestMock).toHaveBeenCalledWith({ method: "DELETE", url: "/files/1" })
  })
})

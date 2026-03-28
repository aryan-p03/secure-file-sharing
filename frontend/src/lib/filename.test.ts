import { describe, expect, it } from "vitest"

import { splitFileNameAndExtension } from "./filename"

describe("splitFileNameAndExtension", () => {
  it("returns basename and extension for a normal file", () => {
    expect(splitFileNameAndExtension("report.pdf")).toEqual({
      baseName: "report",
      extension: ".pdf",
    })
  })

  it("returns basename with empty extension when there is no extension", () => {
    expect(splitFileNameAndExtension("README")).toEqual({
      baseName: "README",
      extension: "",
    })
  })

  it("keeps dotfiles as basename only", () => {
    expect(splitFileNameAndExtension(".env")).toEqual({
      baseName: ".env",
      extension: "",
    })
  })

  it("splits on the last dot for multi-dot names", () => {
    expect(splitFileNameAndExtension("archive.tar.gz")).toEqual({
      baseName: "archive.tar",
      extension: ".gz",
    })
  })

  it("treats trailing dot as no extension", () => {
    expect(splitFileNameAndExtension("report.")).toEqual({
      baseName: "report.",
      extension: "",
    })
  })

  it("handles empty strings", () => {
    expect(splitFileNameAndExtension("")).toEqual({
      baseName: "",
      extension: "",
    })
  })
})

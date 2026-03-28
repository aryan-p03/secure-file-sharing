export type SplitFileNameResult = {
  baseName: string
  extension: string
}

export function splitFileNameAndExtension(fileName: string): SplitFileNameResult {
  if (!fileName || (fileName.startsWith(".") && fileName.indexOf(".", 1) === -1)) {
    return { baseName: fileName, extension: "" }
  }

  const lastDotIndex = fileName.lastIndexOf(".")
  if (lastDotIndex <= 0 || lastDotIndex === fileName.length - 1) {
    return { baseName: fileName, extension: "" }
  }

  return {
    baseName: fileName.slice(0, lastDotIndex),
    extension: fileName.slice(lastDotIndex),
  }
}

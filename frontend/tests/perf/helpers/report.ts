import { mkdir, writeFile } from "node:fs/promises"
import path from "node:path"

export async function writeJsonReport(outputPath: string, data: unknown) {
  const absolutePath = path.resolve(process.cwd(), outputPath)
  const outputDirectory = path.dirname(absolutePath)

  await mkdir(outputDirectory, { recursive: true })
  await writeFile(absolutePath, JSON.stringify(data, null, 2), "utf-8")

  return absolutePath
}

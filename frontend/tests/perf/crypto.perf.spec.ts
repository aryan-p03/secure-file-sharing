import { expect, test } from "@playwright/test"

import { loadPerfConfig } from "./helpers/config"
import { writeJsonReport } from "./helpers/report"
import { summarize } from "./helpers/stats"

type BrowserRunResult = {
  encryptionMsBySize: Record<string, number[]>
  decryptionMsBySize: Record<string, number[]>
}

type SummaryBySize = Record<
  string,
  {
    avg: number
    p50: number
    p95: number
    min: number
    max: number
    samples: number[]
  }
>

test.describe("frontend crypto performance", () => {
  test("benchmarks encryption and decryption helper timings", async ({
    page,
    browserName,
  }, testInfo) => {
    const config = loadPerfConfig()

    await page.goto("/login")

    const run = await page.evaluate(
      async ({ iterations, sizeMatrixMB }): Promise<BrowserRunResult> => {
        const rsaModulePath = "/src/lib/crypto/rsa-oaep.ts"
        const fileEncryptionModulePath = "/src/lib/crypto/file-encryption.ts"
        const { generateRsaKeyPair } = await import(rsaModulePath)
        const { buildEncryptedUploadRequest, buildDecryptedDownload } = await import(
          fileEncryptionModulePath
        )

        const encryptionMsBySize: Record<string, number[]> = {}
        const decryptionMsBySize: Record<string, number[]> = {}

        const buildDeterministicBytes = (sizeInBytes: number) => {
          const bytes = new Uint8Array(sizeInBytes)
          for (let index = 0; index < bytes.length; index += 1) {
            bytes[index] = index % 251
          }
          return bytes
        }

        const measure = async (fn: () => Promise<unknown>) => {
          const start = performance.now()
          await fn()
          return performance.now() - start
        }

        for (const sizeMB of sizeMatrixMB) {
          const sizeLabel = `${sizeMB}MB`
          const sizeBytes = sizeMB * 1024 * 1024
          const sourceBytes = buildDeterministicBytes(sizeBytes)
          const file = new File([sourceBytes], `fixture-${sizeMB}mb.bin`, {
            type: "application/octet-stream",
          })

          const { publicKey, privateKey } = await generateRsaKeyPair()
          const encryptedFileFixture = await buildEncryptedUploadRequest(file, publicKey)
          const encryptionSamples: number[] = []
          const decryptionSamples: number[] = []

          for (let runIndex = 0; runIndex < iterations; runIndex += 1) {
            const encryptedDuration = await measure(async () => {
              await buildEncryptedUploadRequest(file, publicKey)
            })

            const decryptDuration = await measure(async () => {
              await buildDecryptedDownload(
                encryptedFileFixture.file,
                encryptedFileFixture.encryptedFileName,
                encryptedFileFixture.encryptedFileKey,
                encryptedFileFixture.fileHash,
                privateKey
              )
            })

            encryptionSamples.push(encryptedDuration)
            decryptionSamples.push(decryptDuration)
          }

          encryptionMsBySize[sizeLabel] = encryptionSamples
          decryptionMsBySize[sizeLabel] = decryptionSamples
        }

        return {
          encryptionMsBySize,
          decryptionMsBySize,
        }
      },
      {
        iterations: config.iterations,
        sizeMatrixMB: config.sizeMatrixMB,
      }
    )

    const encryption: SummaryBySize = {}
    const decryption: SummaryBySize = {}

    for (const [sizeLabel, samples] of Object.entries(run.encryptionMsBySize)) {
      expect(samples.length).toBe(config.iterations)
      expect(samples.every((value) => value > 0)).toBe(true)
      encryption[sizeLabel] = {
        ...summarize(samples),
        samples,
      }
    }

    for (const [sizeLabel, samples] of Object.entries(run.decryptionMsBySize)) {
      expect(samples.length).toBe(config.iterations)
      expect(samples.every((value) => value > 0)).toBe(true)
      decryption[sizeLabel] = {
        ...summarize(samples),
        samples,
      }
    }

    const report = {
      metadata: {
        timestamp: new Date().toISOString(),
        browser: browserName,
        headless: true,
        iterations: config.iterations,
        sizesMB: config.sizeMatrixMB,
      },
      encryption,
      decryption,
    }

    const browserOutputPath = config.outputPath.endsWith(".json")
      ? config.outputPath.replace(/\.json$/, `-${browserName}.json`)
      : `${config.outputPath}-${browserName}.json`

    const reportPath = await writeJsonReport(browserOutputPath, report)
    await testInfo.attach("frontend-crypto-summary", {
      body: JSON.stringify(report, null, 2),
      contentType: "application/json",
    })

    console.log(`[perf] Frontend crypto summary written to ${reportPath}`)
  })
})

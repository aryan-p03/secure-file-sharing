import { describe, expect, it } from "vitest"
import {
  AES_GCM_IV_LENGTH,
  decryptAesGcm,
  encryptAesGcm,
  generateAesKey,
} from "@/lib/crypto/aes-gcm"
import { randomBytes } from "@/lib/crypto/bytes"

describe("aes-gcm", () => {
  it("encrypts and decrypts payloads", async () => {
    const key = await generateAesKey()
    const plaintext = new TextEncoder().encode("secret payload")
    const iv = randomBytes(AES_GCM_IV_LENGTH)

    const { ciphertext } = await encryptAesGcm(key, plaintext, iv)
    const decrypted = await decryptAesGcm(key, iv, ciphertext)

    expect(Array.from(decrypted)).toEqual(Array.from(plaintext))
  })

  it("generates an iv when omitted", async () => {
    const key = await generateAesKey()
    const plaintext = new TextEncoder().encode("auto iv")
    const { iv } = await encryptAesGcm(key, plaintext)
    expect(iv.length).toBe(AES_GCM_IV_LENGTH)
  })
})

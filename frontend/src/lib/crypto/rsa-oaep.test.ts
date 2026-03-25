import { describe, expect, it } from "vitest"
import { decryptRsaOaep, encryptRsaOaep, generateRsaKeyPair } from "@/lib/crypto/rsa-oaep"

describe("rsa-oaep", () => {
  it("encrypts and decrypts payloads", async () => {
    const { publicKey, privateKey } = await generateRsaKeyPair()
    const plaintext = new TextEncoder().encode("rsa secret")

    const ciphertext = await encryptRsaOaep(publicKey, plaintext)
    const decrypted = await decryptRsaOaep(privateKey, ciphertext)

    expect(Array.from(decrypted)).toEqual(Array.from(plaintext))
  })
})

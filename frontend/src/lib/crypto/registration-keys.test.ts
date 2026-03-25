import { describe, expect, it } from "vitest"
import { decryptRsaOaep, encryptRsaOaep } from "@/lib/crypto/rsa-oaep"
import {
  decryptPrivateKeyJwk,
  generateRegistrationKeys,
  importPublicKeyFromBase64Jwk,
} from "@/lib/crypto/registration-keys"

describe("registration-keys", () => {
  it("roundtrips encrypted private keys with the password", async () => {
    const password = "correct horse"
    const payload = await generateRegistrationKeys(password)

    const privateKey = await decryptPrivateKeyJwk(
      password,
      payload.encryptedPrivateKey,
      payload.privateKeySalt,
      payload.privateKeyIV
    )
    const publicKey = await importPublicKeyFromBase64Jwk(payload.publicKey)

    const plaintext = new TextEncoder().encode("registration secret")
    const ciphertext = await encryptRsaOaep(publicKey, plaintext)
    const decrypted = await decryptRsaOaep(privateKey, ciphertext)

    expect(Array.from(decrypted)).toEqual(Array.from(plaintext))
  })

  it("rejects an invalid password", async () => {
    const payload = await generateRegistrationKeys("right password")

    await expect(
      decryptPrivateKeyJwk(
        "wrong password",
        payload.encryptedPrivateKey,
        payload.privateKeySalt,
        payload.privateKeyIV
      )
    ).rejects.toThrow()
  })
})

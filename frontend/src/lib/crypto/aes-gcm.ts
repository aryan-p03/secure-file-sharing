import { ensureWebCrypto } from "@/lib/crypto/web-crypto"
import { normalizeBytes, randomBytes } from "@/lib/crypto/bytes"

export const AES_KEY_LENGTH = 256
export const AES_GCM_IV_LENGTH = 12

export async function generateAesKey(extractable = true): Promise<CryptoKey> {
  const subtle = ensureWebCrypto()
  return subtle.generateKey({ name: "AES-GCM", length: AES_KEY_LENGTH }, extractable, [
    "encrypt",
    "decrypt",
  ])
}

export async function importAesKey(rawKey: ArrayBuffer, extractable = false): Promise<CryptoKey> {
  const subtle = ensureWebCrypto()
  return subtle.importKey("raw", rawKey, { name: "AES-GCM" }, extractable, ["encrypt", "decrypt"])
}

export async function encryptAesGcm(aesKey: CryptoKey, plaintext: Uint8Array, iv?: Uint8Array) {
  const subtle = ensureWebCrypto()
  const ivBytes = iv ? normalizeBytes(iv) : normalizeBytes(randomBytes(AES_GCM_IV_LENGTH))
  const plaintextBytes = normalizeBytes(plaintext)
  const ciphertextBuffer = await subtle.encrypt(
    { name: "AES-GCM", iv: ivBytes },
    aesKey,
    plaintextBytes
  )

  return {
    iv: ivBytes,
    ciphertext: new Uint8Array(ciphertextBuffer),
  }
}

export async function decryptAesGcm(aesKey: CryptoKey, iv: Uint8Array, ciphertext: Uint8Array) {
  const subtle = ensureWebCrypto()
  const ivBytes = normalizeBytes(iv)
  const ciphertextBytes = normalizeBytes(ciphertext)
  const plaintextBuffer = await subtle.decrypt(
    { name: "AES-GCM", iv: ivBytes },
    aesKey,
    ciphertextBytes
  )

  return new Uint8Array(plaintextBuffer)
}

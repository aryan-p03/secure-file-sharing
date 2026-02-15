import { ensureWebCrypto } from "@/lib/crypto/web-crypto"
import { normalizeBytes } from "@/lib/crypto/bytes"

export const RSA_OAEP_MODULUS_LENGTH = 4096
export const RSA_OAEP_HASH = "SHA-256"

export async function generateRsaKeyPair(): Promise<CryptoKeyPair> {
  const subtle = ensureWebCrypto()
  return subtle.generateKey(
    {
      name: "RSA-OAEP",
      modulusLength: RSA_OAEP_MODULUS_LENGTH,
      publicExponent: new Uint8Array([1, 0, 1]),
      hash: RSA_OAEP_HASH,
    },
    true,
    ["encrypt", "decrypt"]
  )
}

export async function importPrivateKeyFromJwk(jwkJson: string): Promise<CryptoKey> {
  const subtle = ensureWebCrypto()
  const jwk = JSON.parse(jwkJson) as JsonWebKey
  return subtle.importKey(
    "jwk",
    jwk,
    {
      name: "RSA-OAEP",
      hash: RSA_OAEP_HASH,
    },
    false,
    ["decrypt"]
  )
}

export async function importPublicKeyFromJwk(jwkJson: string): Promise<CryptoKey> {
  const subtle = ensureWebCrypto()
  const jwk = JSON.parse(jwkJson) as JsonWebKey
  return subtle.importKey(
    "jwk",
    jwk,
    {
      name: "RSA-OAEP",
      hash: RSA_OAEP_HASH,
    },
    true,
    ["encrypt"]
  )
}

export async function encryptRsaOaep(publicKey: CryptoKey, plaintext: Uint8Array) {
  const subtle = ensureWebCrypto()
  const plaintextBytes = normalizeBytes(plaintext)
  const ciphertext = await subtle.encrypt({ name: "RSA-OAEP" }, publicKey, plaintextBytes)
  return new Uint8Array(ciphertext)
}

export async function decryptRsaOaep(privateKey: CryptoKey, ciphertext: Uint8Array) {
  const subtle = ensureWebCrypto()
  const ciphertextBytes = normalizeBytes(ciphertext)
  const plaintext = await subtle.decrypt({ name: "RSA-OAEP" }, privateKey, ciphertextBytes)
  return new Uint8Array(plaintext)
}

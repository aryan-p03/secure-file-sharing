import { base64ToBytes, base64ToString, bytesToBase64, stringToBase64 } from "@/lib/crypto/encoding"
import { randomBytes } from "@/lib/crypto/bytes"
import {
  AES_GCM_IV_LENGTH,
  AES_KEY_LENGTH,
  decryptAesGcm,
  encryptAesGcm,
} from "@/lib/crypto/aes-gcm"
import {
  generateRsaKeyPair,
  importPrivateKeyFromJwk,
  importPublicKeyFromJwk,
} from "@/lib/crypto/rsa-oaep"
import { ensureWebCrypto } from "@/lib/crypto/web-crypto"

const PBKDF2_ITERATIONS = 310000
const PBKDF2_HASH = "SHA-256"
const SALT_LENGTH = 16

async function exportKeyAsBase64Jwk(key: CryptoKey): Promise<string> {
  const subtle = ensureWebCrypto()
  const jwk = await subtle.exportKey("jwk", key)
  return stringToBase64(JSON.stringify(jwk))
}

async function deriveAesKey(password: string, salt: Uint8Array): Promise<CryptoKey> {
  const subtle = ensureWebCrypto()
  const baseKey = await subtle.importKey(
    "raw",
    new TextEncoder().encode(password),
    "PBKDF2",
    false,
    ["deriveKey"]
  )

  // Normalize salt to a plain ArrayBuffer to satisfy WebCrypto typings.
  // Node's Uint8Array type can include SharedArrayBuffer, which WebCrypto overloads reject.
  const saltBytes: Uint8Array<ArrayBuffer> = Uint8Array.from(salt)

  return subtle.deriveKey(
    {
      name: "PBKDF2",
      hash: PBKDF2_HASH,
      salt: saltBytes,
      iterations: PBKDF2_ITERATIONS,
    },
    baseKey,
    {
      name: "AES-GCM",
      length: AES_KEY_LENGTH,
    },
    false,
    ["encrypt", "decrypt"]
  )
}

async function encryptPrivateKeyJwk(privateKey: CryptoKey, aesKey: CryptoKey, iv: Uint8Array) {
  const subtle = ensureWebCrypto()
  const jwkJson = JSON.stringify(await subtle.exportKey("jwk", privateKey))
  const plaintext = new TextEncoder().encode(jwkJson)

  try {
    const { ciphertext } = await encryptAesGcm(aesKey, plaintext, iv)
    return ciphertext
  } finally {
    plaintext.fill(0)
  }
}

export interface RegistrationKeyPayload {
  publicKey: string
  encryptedPrivateKey: string
  privateKeySalt: string
  privateKeyIV: string
}

export async function generateRegistrationKeys(password: string): Promise<RegistrationKeyPayload> {
  const { publicKey, privateKey } = await generateRsaKeyPair()
  const salt = randomBytes(SALT_LENGTH)
  const iv = randomBytes(AES_GCM_IV_LENGTH)
  const aesKey = await deriveAesKey(password, salt)
  const encryptedPrivateKeyBytes = await encryptPrivateKeyJwk(privateKey, aesKey, iv)

  return {
    publicKey: await exportKeyAsBase64Jwk(publicKey),
    encryptedPrivateKey: bytesToBase64(encryptedPrivateKeyBytes),
    privateKeySalt: bytesToBase64(salt),
    privateKeyIV: bytesToBase64(iv),
  }
}

export async function decryptPrivateKeyJwk(
  password: string,
  encryptedPrivateKey: string,
  privateKeySalt: string,
  privateKeyIV: string
): Promise<CryptoKey> {
  const saltBytes = base64ToBytes(privateKeySalt)
  const ivBytesRaw = base64ToBytes(privateKeyIV)
  const encryptedBytesRaw = base64ToBytes(encryptedPrivateKey)
  const aesKey = await deriveAesKey(password, saltBytes)

  let plaintext: Uint8Array | null = null

  try {
    plaintext = await decryptAesGcm(aesKey, ivBytesRaw, encryptedBytesRaw)
    const jwkJson = new TextDecoder().decode(plaintext)

    return await importPrivateKeyFromJwk(jwkJson)
  } finally {
    plaintext?.fill(0)
  }
}

export async function importPublicKeyFromBase64Jwk(publicKey: string): Promise<CryptoKey> {
  const jwkJson = base64ToString(publicKey)
  return importPublicKeyFromJwk(jwkJson)
}

const RSA_MODULUS_LENGTH = 4096
const PBKDF2_ITERATIONS = 310000
const PBKDF2_HASH = "SHA-256"
const AES_KEY_LENGTH = 256
const AES_GCM_IV_LENGTH = 12
const SALT_LENGTH = 16

function ensureWebCrypto(): SubtleCrypto {
  if (!crypto?.subtle) {
    throw new Error("Web Crypto API is not available in this environment")
  }
  return crypto.subtle
}

function randomBytes(length: number): Uint8Array {
  const bytes = new Uint8Array(length)
  crypto.getRandomValues(bytes)
  return bytes
}

function bytesToBase64(bytes: Uint8Array): string {
  let binary = ""
  const chunkSize = 0x8000
  for (let i = 0; i < bytes.length; i += chunkSize) {
    binary += String.fromCharCode(...bytes.subarray(i, i + chunkSize))
  }
  return btoa(binary)
}

function base64ToBytes(base64: string): Uint8Array {
  const binary = atob(base64)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i)
  }
  return bytes
}

function base64ToString(base64: string): string {
  const bytes = base64ToBytes(base64)
  return new TextDecoder().decode(bytes)
}

function stringToBase64(value: string): string {
  const bytes = new TextEncoder().encode(value)
  return bytesToBase64(bytes)
}

async function exportKeyAsBase64Jwk(key: CryptoKey): Promise<string> {
  const subtle = ensureWebCrypto()
  const jwk = await subtle.exportKey("jwk", key)
  return stringToBase64(JSON.stringify(jwk))
}

async function importPrivateKeyFromJwk(jwkJson: string): Promise<CryptoKey> {
  const subtle = ensureWebCrypto()
  const jwk = JSON.parse(jwkJson) as JsonWebKey
  return subtle.importKey(
    "jwk",
    jwk,
    {
      name: "RSA-OAEP",
      hash: "SHA-256",
    },
    false,
    ["decrypt"]
  )
}

async function importPublicKeyFromJwk(jwkJson: string): Promise<CryptoKey> {
  const subtle = ensureWebCrypto()
  const jwk = JSON.parse(jwkJson) as JsonWebKey
  return subtle.importKey(
    "jwk",
    jwk,
    {
      name: "RSA-OAEP",
      hash: "SHA-256",
    },
    true,
    ["encrypt"]
  )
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

// extractable = true only so we can export & encrypt during registration
async function generateRsaKeyPair(): Promise<CryptoKeyPair> {
  const subtle = ensureWebCrypto()
  return subtle.generateKey(
    {
      name: "RSA-OAEP",
      modulusLength: RSA_MODULUS_LENGTH,
      publicExponent: new Uint8Array([1, 0, 1]),
      hash: "SHA-256",
    },
    true,
    ["encrypt", "decrypt"]
  )
}

async function encryptPrivateKeyJwk(privateKey: CryptoKey, aesKey: CryptoKey, iv: Uint8Array) {
  const subtle = ensureWebCrypto()
  const jwkJson = JSON.stringify(await subtle.exportKey("jwk", privateKey))
  const plaintext = new TextEncoder().encode(jwkJson)

  // Normalize iv to a plain ArrayBuffer to satisfy WebCrypto typings.
  // Node's Uint8Array type can include SharedArrayBuffer, which WebCrypto overloads reject.
  const ivBytes: Uint8Array<ArrayBuffer> = Uint8Array.from(iv)

  try {
    const encrypted = await subtle.encrypt({ name: "AES-GCM", iv: ivBytes }, aesKey, plaintext)
    return new Uint8Array(encrypted)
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
  const subtle = ensureWebCrypto()
  const saltBytes = base64ToBytes(privateKeySalt)
  const ivBytesRaw = base64ToBytes(privateKeyIV)
  const encryptedBytesRaw = base64ToBytes(encryptedPrivateKey)
  const aesKey = await deriveAesKey(password, saltBytes)

  const ivBytes: Uint8Array<ArrayBuffer> = Uint8Array.from(ivBytesRaw)
  const encryptedBytes: Uint8Array<ArrayBuffer> = Uint8Array.from(encryptedBytesRaw)

  let plaintext: Uint8Array | null = null

  try {
    const decrypted = await subtle.decrypt({ name: "AES-GCM", iv: ivBytes }, aesKey, encryptedBytes)

    plaintext = new Uint8Array(decrypted)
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

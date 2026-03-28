import type { UploadFileRequest } from "@/features/files/types/files"
import { base64ToBytes, bytesToBase64, bytesToString } from "@/lib/crypto/encoding"
import { concatBytes, normalizeBytes } from "@/lib/crypto/bytes"
import {
  AES_GCM_IV_LENGTH,
  decryptAesGcm,
  encryptAesGcm,
  generateAesKey,
  importAesKey,
} from "@/lib/crypto/aes-gcm"
import { decryptRsaOaep, encryptRsaOaep } from "@/lib/crypto/rsa-oaep"
import { ensureWebCrypto } from "@/lib/crypto/web-crypto"

async function hashBytes(plaintext: Uint8Array): Promise<string> {
  const subtle = ensureWebCrypto()
  const plaintextBytes = normalizeBytes(plaintext)
  const hashBuffer = await subtle.digest("SHA-256", plaintextBytes)
  return bytesToBase64(new Uint8Array(hashBuffer))
}

async function encryptAesKeyForUpload(aesKey: CryptoKey, publicKey: CryptoKey): Promise<string> {
  const subtle = ensureWebCrypto()
  const rawKey = await subtle.exportKey("raw", aesKey)
  const encryptedKey = await encryptRsaOaep(publicKey, new Uint8Array(rawKey))
  return bytesToBase64(encryptedKey)
}

function packEncryptedPayload(iv: Uint8Array, ciphertext: Uint8Array): Uint8Array<ArrayBuffer> {
  return concatBytes(iv, ciphertext)
}

function unpackEncryptedPayload(payload: Uint8Array) {
  const iv = Uint8Array.from(payload.slice(0, AES_GCM_IV_LENGTH))
  const ciphertext = Uint8Array.from(payload.slice(AES_GCM_IV_LENGTH))
  return { iv, ciphertext }
}

async function decryptBytes(aesKey: CryptoKey, iv: Uint8Array, ciphertext: Uint8Array) {
  return decryptAesGcm(aesKey, iv, ciphertext)
}

async function decryptAesKeyForDownload(encryptedKey: string, privateKey: CryptoKey) {
  const rawKey = await decryptRsaOaep(privateKey, base64ToBytes(encryptedKey))
  return importAesKey(rawKey.buffer, false)
}

async function encryptNameWithAesKey(name: string, aesKey: CryptoKey): Promise<string> {
  const nameBytes = new TextEncoder().encode(name)
  const { iv, ciphertext } = await encryptAesGcm(aesKey, nameBytes)
  return bytesToBase64(packEncryptedPayload(iv, ciphertext))
}

export async function decryptFileName(encryptedFileName: string, aesKey: CryptoKey) {
  const payload = base64ToBytes(encryptedFileName)
  const { iv, ciphertext } = unpackEncryptedPayload(payload)
  const plaintextBytes = await decryptBytes(aesKey, iv, ciphertext)
  return bytesToString(plaintextBytes)
}

export async function decryptFileNameForListing(
  encryptedFileName: string,
  encryptedFileKey: string,
  privateKey: CryptoKey
) {
  const aesKey = await decryptAesKeyForDownload(encryptedFileKey, privateKey)
  return decryptFileName(encryptedFileName, aesKey)
}

export async function decryptFolderNameForListing(
  encryptedFolderName: string,
  encryptedFolderKey: string,
  privateKey: CryptoKey
) {
  const aesKey = await decryptAesKeyForDownload(encryptedFolderKey, privateKey)
  return decryptFileName(encryptedFolderName, aesKey)
}

export async function decryptFileContent(encryptedFile: Blob, aesKey: CryptoKey) {
  const payload = new Uint8Array(await encryptedFile.arrayBuffer())
  const { iv, ciphertext } = unpackEncryptedPayload(payload)
  return decryptBytes(aesKey, iv, ciphertext)
}

export async function buildDecryptedDownload(
  encryptedFile: Blob,
  encryptedFileName: string,
  encryptedFileKey: string,
  fileHash: string,
  privateKey: CryptoKey
) {
  const aesKey = await decryptAesKeyForDownload(encryptedFileKey, privateKey)
  const [fileName, fileBytes] = await Promise.all([
    decryptFileName(encryptedFileName, aesKey),
    decryptFileContent(encryptedFile, aesKey),
  ])

  if (fileHash) {
    const computedHash = await hashBytes(fileBytes)
    if (computedHash !== fileHash) {
      throw new Error("File integrity check failed")
    }
  }

  return { fileName, fileBytes }
}

export async function buildDecryptedPreviewText(
  encryptedFile: Blob,
  encryptedFileName: string,
  encryptedFileKey: string,
  fileHash: string,
  privateKey: CryptoKey
) {
  const { fileName, fileBytes } = await buildDecryptedDownload(
    encryptedFile,
    encryptedFileName,
    encryptedFileKey,
    fileHash,
    privateKey
  )

  return {
    fileName,
    text: new TextDecoder().decode(fileBytes),
  }
}

export async function buildEncryptedUploadRequest(
  file: File,
  publicKey: CryptoKey
): Promise<UploadFileRequest> {
  const aesKey = await generateAesKey(true)
  const fileBytes = new Uint8Array(await file.arrayBuffer())

  const [fileHash, encryptedKey, encryptedFileName] = await Promise.all([
    hashBytes(fileBytes),
    encryptAesKeyForUpload(aesKey, publicKey),
    (async () => {
      const nameBytes = new TextEncoder().encode(file.name)
      const { iv, ciphertext } = await encryptAesGcm(aesKey, nameBytes)
      return bytesToBase64(packEncryptedPayload(iv, ciphertext))
    })(),
  ])

  const { iv, ciphertext } = await encryptAesGcm(aesKey, fileBytes)
  const encryptedFileBytes = packEncryptedPayload(iv, ciphertext)
  const encryptedFile = new File([encryptedFileBytes], "encrypted-file.bin", {
    type: "application/octet-stream",
  })

  return {
    file: encryptedFile,
    encryptedFileName,
    encryptedFileKey: encryptedKey,
    fileHash,
  }
}

export async function buildEncryptedFolderRequest(folderName: string, publicKey: CryptoKey) {
  const aesKey = await generateAesKey(true)

  const [encryptedKey, encryptedFolderName] = await Promise.all([
    encryptAesKeyForUpload(aesKey, publicKey),
    (async () => {
      const nameBytes = new TextEncoder().encode(folderName)
      const { iv, ciphertext } = await encryptAesGcm(aesKey, nameBytes)
      return bytesToBase64(packEncryptedPayload(iv, ciphertext))
    })(),
  ])

  return {
    encryptedFolderName,
    encryptedFolderKey: encryptedKey,
  }
}

export async function rewrapFileKeyForRecipient(
  encryptedFileKey: string,
  senderPrivateKey: CryptoKey,
  recipientPublicKey: CryptoKey
) {
  const rawKey = await decryptRsaOaep(senderPrivateKey, base64ToBytes(encryptedFileKey))
  const rewrappedKey = await encryptRsaOaep(recipientPublicKey, rawKey)
  return bytesToBase64(rewrappedKey)
}

export async function buildEncryptedFileNameForRename(
  newFileName: string,
  encryptedFileKey: string,
  privateKey: CryptoKey
) {
  const aesKey = await decryptAesKeyForDownload(encryptedFileKey, privateKey)
  return encryptNameWithAesKey(newFileName, aesKey)
}

export async function buildEncryptedFolderNameForRename(
  newFolderName: string,
  encryptedFolderKey: string,
  privateKey: CryptoKey
) {
  const aesKey = await decryptAesKeyForDownload(encryptedFolderKey, privateKey)
  return encryptNameWithAesKey(newFolderName, aesKey)
}

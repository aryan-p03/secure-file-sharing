import { File as NodeFile } from "node:buffer"
import { describe, expect, it } from "vitest"
import { generateRsaKeyPair } from "@/lib/crypto/rsa-oaep"
import {
  buildDecryptedDownload,
  buildEncryptedFolderRequest,
  buildEncryptedUploadRequest,
  decryptFolderNameForListing,
  rewrapFileKeyForRecipient,
} from "@/lib/crypto/file-encryption"

describe("file-encryption", () => {
  it("encrypts uploads and decrypts downloads", async () => {
    const { publicKey, privateKey } = await generateRsaKeyPair()
    const fileBytes = new TextEncoder().encode("file payload")
    const TestFile = globalThis.File ?? NodeFile
    const file = new TestFile([fileBytes], "notes.txt", { type: "text/plain" })

    const uploadRequest = await buildEncryptedUploadRequest(file, publicKey)
    const decrypted = await buildDecryptedDownload(
      uploadRequest.file,
      uploadRequest.encryptedFileName,
      uploadRequest.encryptedFileKey,
      uploadRequest.fileHash,
      privateKey
    )

    expect(decrypted.fileName).toBe("notes.txt")
    expect(Array.from(decrypted.fileBytes)).toEqual(Array.from(fileBytes))
  })

  it("decrypts folder names for listings", async () => {
    const { publicKey, privateKey } = await generateRsaKeyPair()
    const folderName = "project docs"

    const { encryptedFolderKey, encryptedFolderName } = await buildEncryptedFolderRequest(
      folderName,
      publicKey
    )

    const decryptedName = await decryptFolderNameForListing(
      encryptedFolderName,
      encryptedFolderKey,
      privateKey
    )

    expect(decryptedName).toBe(folderName)
  })

  it("rewraps file keys for recipients", async () => {
    const sender = await generateRsaKeyPair()
    const recipient = await generateRsaKeyPair()
    const TestFile = globalThis.File ?? NodeFile
    const file = new TestFile(["shareable"], "shared.txt", { type: "text/plain" })

    const uploadRequest = await buildEncryptedUploadRequest(file, sender.publicKey)
    const rewrappedKey = await rewrapFileKeyForRecipient(
      uploadRequest.encryptedFileKey,
      sender.privateKey,
      recipient.publicKey
    )

    const decrypted = await buildDecryptedDownload(
      uploadRequest.file,
      uploadRequest.encryptedFileName,
      rewrappedKey,
      uploadRequest.fileHash,
      recipient.privateKey
    )

    expect(decrypted.fileName).toBe("shared.txt")
  })
})

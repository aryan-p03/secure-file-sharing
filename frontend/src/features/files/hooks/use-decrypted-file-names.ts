import { useEffect, useState } from "react"
import type { FileMetadataResponse } from "@/features/files/types/files"
import { decryptFileNameForListing } from "@/lib/crypto/file-encryption"

export function useDecryptedFileNames(files: FileMetadataResponse[], privateKey: CryptoKey | null) {
  const [decryptedNames, setDecryptedNames] = useState<Record<string, string>>({})

  useEffect(() => {
    let cancelled = false

    async function decryptNames() {
      if (!privateKey || files.length === 0) {
        await Promise.resolve()
        if (!cancelled) {
          setDecryptedNames({})
        }
        return
      }

      try {
        const entries = await Promise.all(
          files.map(async (file) => {
            const name = await decryptFileNameForListing(
              file.encryptedFileName,
              file.encryptedFileKey,
              privateKey
            )
            return [file.fileId, name] as const
          })
        )

        if (!cancelled) {
          setDecryptedNames(Object.fromEntries(entries))
        }
      } catch {
        if (!cancelled) {
          setDecryptedNames({})
        }
      }
    }

    void decryptNames()

    return () => {
      cancelled = true
    }
  }, [files, privateKey])

  return decryptedNames
}

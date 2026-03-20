import { useEffect, useState } from "react"
import type { FolderMetadataResponse } from "@/features/files/types/files"
import { decryptFolderNameForListing } from "@/lib/crypto/file-encryption"

export function useDecryptedFolderNames(
  folders: FolderMetadataResponse[],
  privateKey: CryptoKey | null
) {
  const [decryptedNames, setDecryptedNames] = useState<Record<string, string>>({})

  useEffect(() => {
    let cancelled = false

    async function decryptNames() {
      if (!privateKey || folders.length === 0) {
        await Promise.resolve()
        if (!cancelled) {
          setDecryptedNames({})
        }
        return
      }

      try {
        const entries = await Promise.all(
          folders.map(async (folder) => {
            const name = await decryptFolderNameForListing(
              folder.encryptedFolderName,
              folder.encryptedFolderKey,
              privateKey
            )
            return [folder.folderId, name] as const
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
  }, [folders, privateKey])

  return decryptedNames
}

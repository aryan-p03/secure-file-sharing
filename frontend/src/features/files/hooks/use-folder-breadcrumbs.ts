import { useEffect, useState } from "react"
import { getFolder } from "@/features/files/api/folders.api"
import { decryptFolderNameForListing } from "@/lib/crypto/file-encryption"

interface FolderBreadcrumb {
  folderId: string
  name: string
}

interface UseFolderBreadcrumbsState {
  breadcrumbs: FolderBreadcrumb[]
  error: string | null
}

export function useFolderBreadcrumbs(
  folderId: string | null | undefined,
  privateKey: CryptoKey | null
) {
  const [state, setState] = useState<UseFolderBreadcrumbsState>({
    breadcrumbs: [],
    error: null,
  })

  useEffect(() => {
    let cancelled = false

    async function loadBreadcrumbs() {
      if (!folderId || !privateKey) {
        if (!cancelled) {
          setState({ breadcrumbs: [], error: null })
        }
        return
      }

      try {
        const chain: FolderBreadcrumb[] = []
        let currentId: string | null = folderId

        while (currentId) {
          const folder = await getFolder(currentId)
          const name = await decryptFolderNameForListing(
            folder.encryptedFolderName,
            folder.encryptedFolderKey,
            privateKey
          )
          chain.push({ folderId: folder.folderId, name })
          currentId = folder.parentId ?? null
        }

        if (!cancelled) {
          setState({ breadcrumbs: chain.reverse(), error: null })
        }
      } catch {
        if (!cancelled) {
          setState({ breadcrumbs: [], error: "Unable to load folder path" })
        }
      }
    }

    void loadBreadcrumbs()

    return () => {
      cancelled = true
    }
  }, [folderId, privateKey])

  return state
}

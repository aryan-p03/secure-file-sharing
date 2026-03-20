import { useCallback, useEffect, useState } from "react"
import { getFolders } from "@/features/files/api/folders.api"
import type { FolderMetadataResponse, GetFoldersParams } from "@/features/files/types/files"

interface UseFoldersState {
  folders: FolderMetadataResponse[]
  isLoading: boolean
  error: string | null
}

interface UseFoldersOptions {
  enabled?: boolean
}

export function useFolders(params?: GetFoldersParams, options: UseFoldersOptions = {}) {
  const { enabled = true } = options
  const [state, setState] = useState<UseFoldersState>({
    folders: [],
    isLoading: true,
    error: null,
  })

  const fetchFolders = useCallback(async () => {
    if (!enabled) {
      setState({ folders: [], isLoading: false, error: null })
      return
    }

    setState((prev) => ({ ...prev, isLoading: true, error: null }))

    try {
      const response = await getFolders(params)
      setState({ folders: response.items, isLoading: false, error: null })
    } catch {
      setState({ folders: [], isLoading: false, error: "Unable to load folders" })
    }
  }, [enabled, params])

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void fetchFolders()
  }, [enabled, fetchFolders])

  return { ...state, refresh: fetchFolders }
}

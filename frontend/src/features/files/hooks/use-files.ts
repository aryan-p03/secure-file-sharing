import { useCallback, useEffect, useState } from "react"
import { getFiles } from "@/features/files/api/files.api"
import type { FileMetadataResponse, GetFilesParams } from "@/features/files/types/files"

interface UseFilesState {
  files: FileMetadataResponse[]
  isLoading: boolean
  error: string | null
}

export function useFiles(params?: GetFilesParams) {
  const [state, setState] = useState<UseFilesState>({
    files: [],
    isLoading: true,
    error: null,
  })

  const fetchFiles = useCallback(async () => {
    setState((prev) => ({ ...prev, isLoading: true, error: null }))

    try {
      const response = await getFiles(params)
      setState({ files: response.items, isLoading: false, error: null })
    } catch {
      setState({ files: [], isLoading: false, error: "Unable to load files" })
    }
  }, [params])

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void fetchFiles()
  }, [fetchFiles])

  return { ...state, refresh: fetchFiles }
}

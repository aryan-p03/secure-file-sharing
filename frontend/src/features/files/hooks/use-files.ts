import { useEffect, useState } from "react"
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

  useEffect(() => {
    let isActive = true

    async function fetchFiles() {
      try {
        const response = await getFiles(params)
        if (!isActive) {
          return
        }

        setState({ files: response.items, isLoading: false, error: null })
      } catch {
        if (!isActive) {
          return
        }

        setState({ files: [], isLoading: false, error: "Unable to load files" })
      }
    }

    fetchFiles()

    return () => {
      isActive = false
    }
  }, [params])

  return state
}

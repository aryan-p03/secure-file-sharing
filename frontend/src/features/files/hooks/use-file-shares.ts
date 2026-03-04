import { useEffect, useRef, useState } from "react"
import { getFileShares } from "@/features/files/api/files.api"
import type { FileShareResponse } from "@/features/files/types/files"
import type { APIError } from "@/lib/api/errors"

interface UseFileSharesParams {
  open: boolean
  fileId: string | null
  pageSize: number
}

export function useFileShares({ open, fileId, pageSize }: UseFileSharesParams) {
  const [shares, setShares] = useState<FileShareResponse[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const requestIdRef = useRef(0)

  useEffect(() => {
    if (!open || !fileId) {
      setShares([])
      setIsLoading(false)
      setError(null)
      return
    }

    const requestId = requestIdRef.current + 1
    requestIdRef.current = requestId
    setIsLoading(true)
    setError(null)

    const run = async () => {
      try {
        const response = await getFileShares(fileId, {
          page: 1,
          pageSize,
        })
        if (requestIdRef.current !== requestId) {
          return
        }
        setShares(response.items)
      } catch (err) {
        if (requestIdRef.current !== requestId) {
          return
        }
        const apiError = err as APIError
        setShares([])
        setError(apiError.description)
      } finally {
        if (requestIdRef.current === requestId) {
          setIsLoading(false)
        }
      }
    }

    void run()
  }, [fileId, open, pageSize])

  return {
    shares,
    setShares,
    isLoading,
    error,
    setError,
  }
}

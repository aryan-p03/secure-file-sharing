import { useEffect, useRef, useState } from "react"
import { getUsers } from "@/features/users/api/users.api"
import type { UserSearchResponse } from "@/features/users/types/users"
import type { APIError } from "@/lib/api/errors"

interface UseUserSearchParams {
  open: boolean
  query: string
  pageSize: number
}

interface UseUserSearchState {
  users: UserSearchResponse[]
  isLoading: boolean
  error: string | null
}

export function useUserSearch({ open, query, pageSize }: UseUserSearchParams) {
  const [state, setState] = useState<UseUserSearchState>({
    users: [],
    isLoading: false,
    error: null,
  })
  const requestIdRef = useRef(0)
  const shouldSearch = open && Boolean(query.trim())

  useEffect(() => {
    if (!shouldSearch) {
      return
    }

    const run = async () => {
      const requestId = requestIdRef.current + 1
      requestIdRef.current = requestId
      await Promise.resolve()
      setState({ users: [], isLoading: true, error: null })
      try {
        const response = await getUsers({
          search: query.trim(),
          page: 1,
          pageSize,
        })
        if (requestIdRef.current !== requestId) {
          return
        }
        setState({ users: response.items, isLoading: false, error: null })
      } catch (err) {
        if (requestIdRef.current !== requestId) {
          return
        }
        const apiError = err as APIError
        setState({ users: [], isLoading: false, error: apiError.description })
      }
    }

    void run()
  }, [pageSize, query, shouldSearch])

  if (!shouldSearch) {
    return { users: [], isLoading: false, error: null }
  }

  return state
}

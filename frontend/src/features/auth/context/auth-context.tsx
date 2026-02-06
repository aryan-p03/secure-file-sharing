import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react"
import { me } from "@/features/auth/api/auth.api"
import type { MeResponse } from "@/features/auth/types/me"

type AuthStatus = "checking" | "authenticated" | "unauthenticated"

interface AuthContextValue {
  status: AuthStatus
  user: MeResponse | null
  refresh: () => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>("checking")
  const [user, setUserState] = useState<MeResponse | null>(null)

  const setUser = useCallback((nextUser: MeResponse | null) => {
    setUserState(nextUser)
    setStatus(nextUser ? "authenticated" : "unauthenticated")
  }, [])

  const clear = useCallback(() => {
    setUserState(null)
    setStatus("unauthenticated")
  }, [])

  const refresh = useCallback(async () => {
    try {
      const response = await me()
      setUser(response)
    } catch {
      clear()
    }
  }, [clear, setUser])

  const logout = useCallback(() => {
    clear()
  }, [clear])

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void refresh()
  }, [refresh])

  const value = useMemo(
    () => ({
      status,
      user,
      refresh,
      logout,
    }),
    [status, user, refresh, logout]
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error("useAuth must be used within AuthProvider")
  }
  return context
}

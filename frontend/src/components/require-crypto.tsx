import { useEffect } from "react"
import { Navigate, Outlet, useLocation } from "react-router-dom"

import { useAuth } from "@/features/auth/context/auth-context"
import { useCrypto } from "@/features/crypto/context/crypto-context"
import { useLogout } from "@/features/auth/hooks/useLogout"
import { getSafeRedirectPath } from "@/lib/auth/redirect"

import AuthLoading from "@/components/auth-loading"

export default function RequireCrypto() {
  const location = useLocation()
  const { status } = useAuth()
  const { isReady } = useCrypto()
  const logout = useLogout()

  useEffect(() => {
    if (status === "authenticated" && !isReady) {
      void logout()
    }
  }, [status, isReady, logout])

  if (status === "checking") {
    return <AuthLoading />
  }

  if (status === "unauthenticated" || !isReady) {
    const redirectTarget = getSafeRedirectPath(location.pathname + location.search)
    const redirectParam = encodeURIComponent(redirectTarget)
    return <Navigate to={`/login?redirect=${redirectParam}`} replace />
  }

  return <Outlet />
}

import { useEffect, useState } from "react"
import { Navigate, Outlet, useLocation } from "react-router-dom"

import { me } from "@/features/auth/api/auth.api"
import { getSafeRedirectPath } from "@/lib/auth/redirect"

import AuthLoading from "@/components/auth-loading"

type AuthStatus = "checking" | "authenticated" | "unauthenticated"

export default function RequireAuth() {
  const location = useLocation()
  const [status, setStatus] = useState<AuthStatus>("checking")

  useEffect(() => {
    let isActive = true

    const authenticate = async () => {
      try {
        await me()
        if (isActive) setStatus("authenticated")
      } catch {
        if (isActive) setStatus("unauthenticated")
      }
    }

    authenticate()

    return () => {
      isActive = false
    }
  }, [])

  if (status === "checking") {
    return <AuthLoading />
  }

  if (status === "unauthenticated") {
    const redirectTarget = getSafeRedirectPath(location.pathname + location.search)
    const redirectParam = encodeURIComponent(redirectTarget)
    return <Navigate to={`/login?redirect=${redirectParam}`} replace />
  }

  return <Outlet />
}

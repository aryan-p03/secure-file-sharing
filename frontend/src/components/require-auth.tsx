import { Navigate, Outlet, useLocation } from "react-router-dom"

import { useAuth } from "@/features/auth/context/auth-context"
import { getSafeRedirectPath } from "@/lib/auth/redirect"

import AuthLoading from "@/components/auth-loading"

export default function RequireAuth() {
  const location = useLocation()
  const { status } = useAuth()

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

import { useAuth } from "@/features/auth/context/auth-context"
import { useCrypto } from "@/features/crypto/context/crypto-context"
import { logout as logoutRequest } from "@/features/auth/api/auth.api"

export function useLogout() {
  const { logout } = useAuth()
  const { clear } = useCrypto()

  return async () => {
    try {
      await logoutRequest()
    } finally {
      logout()
      clear()
    }
  }
}

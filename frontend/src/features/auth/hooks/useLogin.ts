import { useState } from "react"
import type { UseFormSetError } from "react-hook-form"
import { useLocation, useNavigate } from "react-router-dom"

import { login as loginRequest } from "@/features/auth/api/auth.api"
import { useAuth } from "@/features/auth/context/auth-context"
import { useCrypto } from "@/features/crypto/context/crypto-context"
import type { LoginSchema } from "@/features/auth/schemas/login.schema"
import type { APIError } from "@/lib/api"
import { getSafeRedirectPath } from "@/lib/auth/redirect"
import { decryptPrivateKeyJwk, importPublicKeyFromBase64Jwk } from "@/lib/crypto/registration-keys"

export function useLogin() {
  const [isLoading, setIsLoading] = useState(false)
  const navigate = useNavigate()
  const location = useLocation()
  const { refresh } = useAuth()
  const { setKeys } = useCrypto()

  const login = async (data: LoginSchema, setError: UseFormSetError<LoginSchema>) => {
    setIsLoading(true)

    try {
      const response = await loginRequest({
        username: data.username,
        password: data.password,
      })

      const [privateKey, publicKey] = await Promise.all([
        decryptPrivateKeyJwk(
          data.password,
          response.crypto.encryptedPrivateKey,
          response.crypto.privateKeySalt,
          response.crypto.privateKeyIV
        ),
        importPublicKeyFromBase64Jwk(response.crypto.publicKey),
      ])

      setKeys({ privateKey, publicKey })

      await refresh()

      const redirectParam = new URLSearchParams(location.search).get("redirect")
      const redirectTarget = getSafeRedirectPath(redirectParam)
      navigate(redirectTarget, { replace: true })
    } catch (err) {
      const apiError = err as APIError

      if (apiError.source?.type === "field") {
        setError(apiError.source.name as keyof LoginSchema, {
          message: apiError.description,
        })
        return
      }

      setError("root", { message: apiError.description })
    } finally {
      setIsLoading(false)
    }
  }

  return { login, isLoading }
}

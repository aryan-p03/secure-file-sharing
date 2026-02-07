import { useState } from "react"
import type { UseFormSetError } from "react-hook-form"
import { useNavigate } from "react-router-dom"

import { register as registerRequest } from "@/features/auth/api/auth.api"
import { useAuth } from "@/features/auth/context/auth-context"
import { useCrypto } from "@/features/crypto/context/crypto-context"
import type { RegisterSchema } from "@/features/auth/schemas/register.schema"
import type { APIError } from "@/lib/api"
import {
  decryptPrivateKeyJwk,
  generateRegistrationKeys,
  importPublicKeyFromBase64Jwk,
} from "@/lib/crypto/registration-keys"

export function useRegister() {
  const [isLoading, setIsLoading] = useState(false)
  const navigate = useNavigate()
  const { refresh } = useAuth()
  const { setKeys } = useCrypto()

  const register = async (data: RegisterSchema, setError: UseFormSetError<RegisterSchema>) => {
    setIsLoading(true)

    try {
      const { publicKey, encryptedPrivateKey, privateKeySalt, privateKeyIV } =
        await generateRegistrationKeys(data.password)

      const response = await registerRequest({
        username: data.username,
        email: data.email,
        password: data.password,
        publicKey,
        encryptedPrivateKey,
        privateKeySalt,
        privateKeyIV,
      })

      // Use server returned crypto details for consistency, in case server modifies them
      const [privateKey, publicKeyCrypto] = await Promise.all([
        decryptPrivateKeyJwk(
          data.password,
          response.crypto.encryptedPrivateKey,
          response.crypto.privateKeySalt,
          response.crypto.privateKeyIV
        ),
        importPublicKeyFromBase64Jwk(response.crypto.publicKey),
      ])

      setKeys({ privateKey, publicKey: publicKeyCrypto })

      await refresh()

      navigate("/dashboard")
    } catch (err) {
      const apiError = err as APIError

      if (apiError.source?.type === "field") {
        setError(apiError.source.name as keyof RegisterSchema, {
          message: apiError.description,
        })
        return
      }

      setError("root", { message: apiError.description })
    } finally {
      setIsLoading(false)
    }
  }

  return { register, isLoading }
}

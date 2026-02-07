import type { MeResponse } from "@/features/auth/types/me"

export interface AuthCryptoResponse {
  publicKey: string
  encryptedPrivateKey: string
  privateKeySalt: string
  privateKeyIV: string
}

export interface AuthResponse {
  user: MeResponse
  crypto: AuthCryptoResponse
}

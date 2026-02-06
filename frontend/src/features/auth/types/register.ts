export interface RegisterRequest {
  username: string
  email: string
  password: string
  publicKey: string
  encryptedPrivateKey: string
  privateKeySalt: string
  privateKeyIV: string
}

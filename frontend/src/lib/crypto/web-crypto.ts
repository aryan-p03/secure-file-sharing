export function ensureWebCrypto(): SubtleCrypto {
  if (!crypto?.subtle) {
    throw new Error("Web Crypto API is not available in this environment")
  }
  return crypto.subtle
}

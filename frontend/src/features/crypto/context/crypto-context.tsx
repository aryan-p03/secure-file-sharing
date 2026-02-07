import { createContext, useCallback, useContext, useMemo, useState } from "react"

type CryptoKeys = {
  privateKey: CryptoKey | null
  publicKey: CryptoKey | null
}

interface CryptoContextValue extends CryptoKeys {
  isReady: boolean
  setKeys: (keys: CryptoKeys) => void
  clear: () => void
}

const CryptoContext = createContext<CryptoContextValue | undefined>(undefined)

export function CryptoProvider({ children }: { children: React.ReactNode }) {
  const [privateKey, setPrivateKey] = useState<CryptoKey | null>(null)
  const [publicKey, setPublicKey] = useState<CryptoKey | null>(null)

  const setKeys = useCallback((keys: CryptoKeys) => {
    setPrivateKey(keys.privateKey)
    setPublicKey(keys.publicKey)
  }, [])

  const clear = useCallback(() => {
    setPrivateKey(null)
    setPublicKey(null)
  }, [])

  const value = useMemo(
    () => ({
      privateKey,
      publicKey,
      isReady: Boolean(privateKey && publicKey),
      setKeys,
      clear,
    }),
    [privateKey, publicKey, setKeys, clear]
  )

  return <CryptoContext.Provider value={value}>{children}</CryptoContext.Provider>
}

export function useCrypto() {
  const context = useContext(CryptoContext)
  if (!context) {
    throw new Error("useCrypto must be used within CryptoProvider")
  }
  return context
}

export function randomBytes(length: number): Uint8Array {
  const bytes = new Uint8Array(length)
  crypto.getRandomValues(bytes)
  return bytes
}

export function normalizeBytes(bytes: Uint8Array): Uint8Array<ArrayBuffer> {
  return Uint8Array.from(bytes)
}

export function concatBytes(a: Uint8Array, b: Uint8Array): Uint8Array<ArrayBuffer> {
  const merged: Uint8Array<ArrayBuffer> = new Uint8Array(a.length + b.length)
  merged.set(normalizeBytes(a), 0)
  merged.set(normalizeBytes(b), a.length)
  return merged
}

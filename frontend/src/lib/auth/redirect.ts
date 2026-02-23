const ALLOWED_REDIRECT_PATHS = new Set(["/files", "/files/shared", "/files/deleted"])

// Returns a safe redirect path if the provided value is in the list of allowed paths.
// Otherwise, it returns the fallback path "/files".
export function getSafeRedirectPath(value: string | null | undefined): string {
  if (!value) {
    return "/files"
  }

  const path = value.split("?")[0].split("#")[0]

  if (!ALLOWED_REDIRECT_PATHS.has(path)) {
    return "/files"
  }

  return value
}

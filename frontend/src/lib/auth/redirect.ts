const ALLOWED_REDIRECT_PATHS = new Set(["/dashboard"])

// Returns a safe redirect path if the provided value is in the list of allowed paths.
// Otherwise, it returns the fallback path "/dashboard".
export function getSafeRedirectPath(value: string | null | undefined): string {
  if (!value) {
    return "/dashboard"
  }

  const path = value.split("?")[0].split("#")[0]

  if (!ALLOWED_REDIRECT_PATHS.has(path)) {
    return "/dashboard"
  }

  return value
}

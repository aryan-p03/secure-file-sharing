import type { LoginSchema } from "@/features/auth/schemas/login.schema"

// TODO: Login side-effects will be handled here later (API, auth, errors)
export function useLogin() {
  const login = (data: LoginSchema) => {
    console.log("Login form data:", data)
  }

  return { login }
}

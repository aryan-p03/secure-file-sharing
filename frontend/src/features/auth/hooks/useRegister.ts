import type { RegisterSchema } from "@/features/auth/schemas/register.schema"

// TODO: Registration side-effects will be handled here later (API, crypto, errors)
export function useRegister() {
  const register = (data: RegisterSchema) => {
    console.log("Register form data:", data)
  }

  return { register }
}

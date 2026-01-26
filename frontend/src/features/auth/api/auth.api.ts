import { post } from "@/lib/api"
import type { RegisterRequest } from "@/features/auth/types/register"

export function register(data: RegisterRequest) {
  return post<void, RegisterRequest>("/auth/register", data)
}

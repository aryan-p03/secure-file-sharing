import { post } from "@/lib/api"
import type { RegisterRequest } from "@/features/auth/types/register"
import type { LoginRequest } from "@/features/auth/types/login"

export function register(data: RegisterRequest) {
  return post<void, RegisterRequest>("/auth/register", data)
}

export function login(data: LoginRequest) {
  return post<void, LoginRequest>("/auth/login", data)
}

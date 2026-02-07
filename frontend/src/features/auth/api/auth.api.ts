import { get, post } from "@/lib/api"
import type { RegisterRequest } from "@/features/auth/types/register"
import type { LoginRequest } from "@/features/auth/types/login"
import type { MeResponse } from "@/features/auth/types/me"
import type { AuthResponse } from "@/features/auth/types/auth"

export function register(data: RegisterRequest) {
  return post<AuthResponse, RegisterRequest>("/auth/register", data)
}

export function login(data: LoginRequest) {
  return post<AuthResponse, LoginRequest>("/auth/login", data)
}

export function me() {
  return get<MeResponse>("/auth/me")
}

export function refreshAccessToken() {
  return post<void>("/auth/refresh")
}

export function logout() {
  return post<void>("/auth/logout")
}

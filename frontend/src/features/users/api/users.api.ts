import { get } from "@/lib/api"
import type {
  GetUsersParams,
  UserPublicKeyResponse,
  UserSearchListResponse,
} from "@/features/users/types/users"

export function getUsers(params?: GetUsersParams) {
  return get<UserSearchListResponse>("/users", { params })
}

export function getUserPublicKey(userId: string) {
  return get<UserPublicKeyResponse>(`/users/${userId}/public-key`)
}

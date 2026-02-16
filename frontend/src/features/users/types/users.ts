export interface PaginationResponse {
  page: number
  pageSize: number
  totalItems: number
  totalPages: number
  hasNextPage: boolean
  hasPreviousPage: boolean
}

export interface UserSearchResponse {
  userId: string
  username: string
  email: string
}

export interface UserSearchListResponse {
  items: UserSearchResponse[]
  pagination: PaginationResponse
}

export interface UserPublicKeyResponse {
  userId: string
  publicKey: string
}

export interface GetUsersParams {
  search?: string
  page?: number
  pageSize?: number
}

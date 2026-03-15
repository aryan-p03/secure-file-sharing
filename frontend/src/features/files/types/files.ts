export interface PaginationResponse {
  page: number
  pageSize: number
  totalItems: number
  totalPages: number
  hasNextPage: boolean
  hasPreviousPage: boolean
}

export interface FileMetadataResponse {
  fileId: string
  encryptedFileName: string
  encryptedFileKey: string
  fileHash: string
  sizeInBytes: number
  createdAt: string
  sharedAt: string
  deletedAt?: string
}

export interface FileMetadataListResponse {
  items: FileMetadataResponse[]
  pagination: PaginationResponse
}

export interface GetFilesParams {
  page?: number
  pageSize?: number
  scope?: "owned" | "shared_with_me" | "shared_with_others" | "deleted"
  folderId?: string
}

export interface GetFileSharesParams {
  page?: number
  pageSize?: number
}

export interface UploadFileRequest {
  file: File
  encryptedFileName: string
  encryptedFileKey: string
  fileHash: string
  folderId?: string
}

export interface ShareFileRequest {
  recipientUserId: string
  encryptedFileKey: string
}

export interface FileShareResponse {
  userId: string
  username: string
  email: string
  sharedAt: string
}

export interface FileShareListResponse {
  items: FileShareResponse[]
  pagination: PaginationResponse
}

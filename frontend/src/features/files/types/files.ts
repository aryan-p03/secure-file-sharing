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
  scope?: 'owned' | 'shared_with_me' | 'deleted'
}

export interface UploadFileRequest {
  file: File
  encryptedFileName: string
  encryptedFileKey: string
  fileHash: string
}

export interface ShareFileRequest {
  recipientUserId: string
  encryptedFileKey: string
}

export interface PaginationResponse {
  page: number
  pageSize: number
  totalItems: number
  totalPages: number
  hasNextPage: boolean
  hasPreviousPage: boolean
}

export type FileScope = "owned" | "shared_with_me" | "shared_with_others" | "deleted"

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
  scope?: FileScope
  folderId?: string
}

export interface FolderResponse {
  folderId: string
  parentId?: string
  encryptedFolderName: string
  createdAt: string
  updatedAt: string
}

export interface FolderMetadataResponse {
  folderId: string
  parentId?: string
  encryptedFolderName: string
  encryptedFolderKey: string
  createdAt: string
  deletedAt?: string
}

export interface FolderMetadataListResponse {
  items: FolderMetadataResponse[]
  pagination: PaginationResponse
}

export interface GetFoldersParams {
  page?: number
  pageSize?: number
  scope?: FileScope
  parentId?: string
}

export interface CreateFolderRequest {
  parentId?: string
  encryptedFolderName: string
  encryptedFolderKey: string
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

export interface RenameFileRequest {
  encryptedFileName: string
}

export interface RenameFolderRequest {
  encryptedFolderName: string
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

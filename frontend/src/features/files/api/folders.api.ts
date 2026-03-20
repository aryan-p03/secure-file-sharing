import { get, post } from "@/lib/api"
import type {
  CreateFolderRequest,
  FolderMetadataListResponse,
  FolderMetadataResponse,
  FolderResponse,
  GetFoldersParams,
} from "@/features/files/types/files"

export function getFolders(params?: GetFoldersParams) {
  return get<FolderMetadataListResponse>("/folders", { params })
}

export function getFolder(folderId: string) {
  return get<FolderMetadataResponse>(`/folders/${folderId}`)
}

export function createFolder(data: CreateFolderRequest) {
  return post<FolderResponse, CreateFolderRequest>("/folders", data)
}

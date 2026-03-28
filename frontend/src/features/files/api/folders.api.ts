import { get, post } from "@/lib/api"
import type {
  CreateFolderRequest,
  FolderMetadataListResponse,
  FolderMetadataResponse,
  FolderResponse,
  GetFoldersParams,
  RenameFolderRequest,
} from "@/features/files/types/files"
import { request } from "@/lib/api"

export function getFolders(params?: GetFoldersParams) {
  return get<FolderMetadataListResponse>("/folders", { params })
}

export function getFolder(folderId: string) {
  return get<FolderMetadataResponse>(`/folders/${folderId}`)
}

export function createFolder(data: CreateFolderRequest) {
  return post<FolderResponse, CreateFolderRequest>("/folders", data)
}

export function renameFolder(folderId: string, data: RenameFolderRequest) {
  return request<void>({
    method: "PATCH",
    url: `/folders/${folderId}`,
    data,
  })
}

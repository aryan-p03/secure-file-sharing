import { del, get, post, request } from "@/lib/api"
import type {
  FileShareListResponse,
  FileMetadataListResponse,
  FileMetadataResponse,
  GetFilesParams,
  GetFileSharesParams,
  RenameFileRequest,
  ShareFileRequest,
  UploadFileRequest,
} from "@/features/files/types/files"

export function getFiles(params?: GetFilesParams) {
  return get<FileMetadataListResponse>("/files", { params })
}

export function getFile(fileId: string) {
  return get<FileMetadataResponse>(`/files/${fileId}`)
}

export function downloadFile(fileId: string) {
  return request<Blob>({
    method: "GET",
    url: `/files/${fileId}/content`,
    responseType: "blob",
  })
}

export function uploadFile(data: UploadFileRequest) {
  const formData = new FormData()
  formData.append("file", data.file)
  formData.append("encryptedFileName", data.encryptedFileName)
  formData.append("encryptedFileKey", data.encryptedFileKey)
  formData.append("fileHash", data.fileHash)
  if (data.folderId) {
    formData.append("folderId", data.folderId)
  }

  return post<void, FormData>("/files", formData)
}

export function shareFile(fileId: string, data: ShareFileRequest) {
  return post<void, ShareFileRequest>(`/files/${fileId}/shares`, data)
}

export function getFileShares(fileId: string, params?: GetFileSharesParams) {
  return get<FileShareListResponse>(`/files/${fileId}/shares`, { params })
}

export function unshareFile(fileId: string, recipientUserId: string) {
  return del<void>(`/files/${fileId}/shares/${recipientUserId}`)
}

export function deleteFile(fileId: string) {
  return del<void>(`/files/${fileId}`)
}

export function restoreFile(fileId: string) {
  return post<void, void>(`/files/${fileId}/restore`)
}

export function renameFile(fileId: string, data: RenameFileRequest) {
  return request<void>({
    method: "PATCH",
    url: `/files/${fileId}`,
    data,
  })
}

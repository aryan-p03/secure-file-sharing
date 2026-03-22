import { SidebarTrigger } from "@/components/ui/sidebar"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { FolderPlus, Loader2, Upload } from "lucide-react"
import { useRef, useState } from "react"
import type { ChangeEvent } from "react"

import { uploadFile } from "@/features/files/api/files.api"
import { createFolder } from "@/features/files/api/folders.api"
import {
  buildEncryptedFolderRequest,
  buildEncryptedUploadRequest,
} from "@/lib/crypto/file-encryption"
import { useCrypto } from "@/features/crypto/context/crypto-context"
import type { APIError } from "@/lib/api/errors"

interface FilesHeaderProps {
  title: string
  showUpload?: boolean
  showCreateFolder?: boolean
  folderId?: string
  onUploadComplete?: () => void
  onFolderCreated?: () => void
}

export function FilesHeader({
  title,
  showUpload = true,
  showCreateFolder = false,
  folderId,
  onUploadComplete,
  onFolderCreated,
}: FilesHeaderProps) {
  const inputRef = useRef<HTMLInputElement | null>(null)
  const [isUploading, setIsUploading] = useState(false)
  const [uploadError, setUploadError] = useState<string | null>(null)
  const [createOpen, setCreateOpen] = useState(false)
  const [folderName, setFolderName] = useState("")
  const [isCreating, setIsCreating] = useState(false)
  const [createError, setCreateError] = useState<string | null>(null)
  const { publicKey } = useCrypto()
  const canCreate = Boolean(folderName.trim() && publicKey)

  const handleUploadClick = () => {
    inputRef.current?.click()
  }

  const handleFileChange = async (event: ChangeEvent<HTMLInputElement>) => {
    const selectedFile = event.target.files?.[0]
    event.target.value = ""

    if (!selectedFile) {
      return
    }

    if (!publicKey) {
      setUploadError("Crypto keys are not available. Please sign in again.")
      return
    }

    setIsUploading(true)
    setUploadError(null)

    try {
      const payload = await buildEncryptedUploadRequest(selectedFile, publicKey)
      if (folderId) {
        payload.folderId = folderId
      }
      await uploadFile(payload)
      onUploadComplete?.()
    } catch {
      setUploadError("Unable to upload file. Please try again.")
    } finally {
      setIsUploading(false)
    }
  }

  const handleCreateFolder = async () => {
    const trimmedName = folderName.trim()
    if (!trimmedName) {
      return
    }

    if (!publicKey) {
      setCreateError("Crypto keys are not available. Please sign in again.")
      return
    }

    setIsCreating(true)
    setCreateError(null)

    try {
      const payload = await buildEncryptedFolderRequest(trimmedName, publicKey)
      await createFolder({
        ...payload,
        parentId: folderId,
      })
      setFolderName("")
      setCreateOpen(false)
      onFolderCreated?.()
    } catch (err) {
      const apiError = err as APIError
      setCreateError(apiError.description)
    } finally {
      setIsCreating(false)
    }
  }

  return (
    <header className="sticky top-0 z-20 border-b bg-background/80 backdrop-blur transition-[height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-12">
      <div className="px-6">
        <div className="flex h-16 items-center gap-4 group-has-data-[collapsible=icon]/sidebar-wrapper:h-12">
          <SidebarTrigger className="-ml-1" />

          <div className="flex flex-1 items-center gap-3">
            <h1 className="text-lg font-semibold tracking-tight">{title}</h1>
          </div>

          {showUpload ? (
            <div className="flex items-center gap-2">
              <div className="hidden flex-col items-end gap-1 text-xs text-destructive lg:flex">
                {uploadError ? <span>{uploadError}</span> : null}
              </div>
              <input ref={inputRef} type="file" className="hidden" onChange={handleFileChange} />
              {showCreateFolder ? (
                <AlertDialog
                  open={createOpen}
                  onOpenChange={(nextOpen) => {
                    setCreateOpen(nextOpen)
                    if (!nextOpen) {
                      setFolderName("")
                      setCreateError(null)
                      setIsCreating(false)
                    }
                  }}
                >
                  <Button type="button" variant="secondary" onClick={() => setCreateOpen(true)}>
                    <FolderPlus className="mr-2 size-4" />
                    New Folder
                  </Button>
                  <AlertDialogContent size="sm">
                    <AlertDialogHeader>
                      <AlertDialogTitle>Create folder</AlertDialogTitle>
                    </AlertDialogHeader>
                    <div className="space-y-3">
                      <Input
                        autoFocus
                        placeholder="Folder name"
                        value={folderName}
                        onChange={(event) => setFolderName(event.target.value)}
                      />
                      {createError ? (
                        <div className="text-xs text-destructive">{createError}</div>
                      ) : null}
                    </div>
                    <AlertDialogFooter>
                      <AlertDialogCancel variant="outline" disabled={isCreating}>
                        Cancel
                      </AlertDialogCancel>
                      <Button onClick={handleCreateFolder} disabled={!canCreate || isCreating}>
                        {isCreating ? (
                          <>
                            <Loader2 className="mr-2 size-4 animate-spin" />
                            Creating...
                          </>
                        ) : (
                          "Create"
                        )}
                      </Button>
                    </AlertDialogFooter>
                  </AlertDialogContent>
                </AlertDialog>
              ) : null}
              <Button onClick={handleUploadClick} disabled={isUploading}>
                {isUploading ? (
                  <Loader2 className="mr-2 size-4 animate-spin" />
                ) : (
                  <Upload className="mr-2 size-4" />
                )}
                {isUploading ? "Encrypting..." : "Upload"}
              </Button>
            </div>
          ) : null}
        </div>
      </div>

      {uploadError ? (
        <div className="border-t bg-destructive/5 px-6 py-2 text-xs text-destructive lg:hidden">
          {uploadError}
        </div>
      ) : null}
    </header>
  )
}

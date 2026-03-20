import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbLink,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb"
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
import { FolderPlus, Upload } from "lucide-react"
import { Fragment, useRef, useState } from "react"
import type { ChangeEvent } from "react"
import { Link, useLocation } from "react-router-dom"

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
  breadcrumbs?: Array<{ folderId: string; name: string }>
  breadcrumbsError?: string | null
  onUploadComplete?: () => void
  onFolderCreated?: () => void
}

export function FilesHeader({
  title,
  showUpload = true,
  showCreateFolder = false,
  folderId,
  breadcrumbs = [],
  breadcrumbsError,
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
  const location = useLocation()
  const canCreate = Boolean(folderName.trim() && publicKey)

  const buildFolderLink = (nextFolderId?: string | null) => {
    const params = new URLSearchParams(location.search)
    if (nextFolderId) {
      params.set("folderId", nextFolderId)
    } else {
      params.delete("folderId")
    }

    const search = params.toString()
    return {
      pathname: location.pathname,
      search: search ? `?${search}` : "",
    }
  }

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
    <header className="flex h-16 shrink-0 items-center transition-[height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-12">
      <div className="flex items-center gap-2 px-4">
        <SidebarTrigger className="-ml-1" />

        <Breadcrumb>
          <BreadcrumbList>
            <BreadcrumbItem>
              {breadcrumbs.length > 0 ? (
                <BreadcrumbLink asChild>
                  <Link to={buildFolderLink(null)}>{title}</Link>
                </BreadcrumbLink>
              ) : (
                <BreadcrumbPage>{title}</BreadcrumbPage>
              )}
            </BreadcrumbItem>
            {breadcrumbs.map((crumb, index) => {
              const isLast = index === breadcrumbs.length - 1
              return (
                <Fragment key={crumb.folderId}>
                  <BreadcrumbSeparator />
                  <BreadcrumbItem>
                    {isLast ? (
                      <BreadcrumbPage>{crumb.name}</BreadcrumbPage>
                    ) : (
                      <BreadcrumbLink asChild>
                        <Link to={buildFolderLink(crumb.folderId)}>{crumb.name}</Link>
                      </BreadcrumbLink>
                    )}
                  </BreadcrumbItem>
                </Fragment>
              )
            })}
          </BreadcrumbList>
        </Breadcrumb>
      </div>

      {showUpload ? (
        <div className="ml-auto flex items-center gap-3 px-4">
          {uploadError ? <span className="text-xs text-destructive">{uploadError}</span> : null}
          {breadcrumbsError ? (
            <span className="text-xs text-destructive">{breadcrumbsError}</span>
          ) : null}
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
              <Button type="button" onClick={() => setCreateOpen(true)}>
                <FolderPlus className="mr-2 size-4" />
                New Folder
              </Button>
              <AlertDialogContent size="sm">
                <AlertDialogHeader>
                  <AlertDialogTitle>Create folder</AlertDialogTitle>
                </AlertDialogHeader>
                <div className="space-y-3">
                  <Input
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
                    {isCreating ? "Creating..." : "Create"}
                  </Button>
                </AlertDialogFooter>
              </AlertDialogContent>
            </AlertDialog>
          ) : null}
          <Button onClick={handleUploadClick} disabled={isUploading}>
            <Upload className="mr-2 size-4" />
            {isUploading ? "Encrypting..." : "Upload"}
          </Button>
        </div>
      ) : null}
    </header>
  )
}

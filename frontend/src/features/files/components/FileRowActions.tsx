import { Button } from "@/components/ui/button"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogMedia,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { deleteFile, downloadFile, renameFile, restoreFile } from "@/features/files/api/files.api"
import {
  isPreviewExtension,
  supportedPreviewExtensions,
  supportedPreviewLabels,
} from "@/features/files/constants/preview"
import {
  buildDecryptedDownload,
  buildDecryptedPreviewText,
  buildEncryptedFileNameForRename,
} from "@/lib/crypto/file-encryption"
import { splitFileNameAndExtension } from "@/lib/filename"
import type { FileMetadataResponse } from "@/features/files/types/files"
import type { APIError } from "@/lib/api/errors"
import { Download, Eye, MoreHorizontal, Pencil, RotateCcw, Share2, Trash2 } from "lucide-react"
import { useState } from "react"
import { Input } from "@/components/ui/input"

interface FileRowActionsProps {
  file: FileMetadataResponse
  decryptedName: string
  privateKey: CryptoKey | null
  canShare: boolean
  canDelete: boolean
  canRestore: boolean
  onShare?: (file: FileMetadataResponse) => void
  onDeleteSuccess?: () => void
  onRestoreSuccess?: () => void
  onRenameSuccess?: () => void
  onDownloadError?: (message: string | null) => void
  onDeleteError?: (message: string | null) => void
  onRestoreError?: (message: string | null) => void
  onRenameError?: (message: string | null) => void
}

export function FileRowActions({
  file,
  decryptedName,
  privateKey,
  canShare,
  canDelete,
  canRestore,
  onShare,
  onDeleteSuccess,
  onRestoreSuccess,
  onRenameSuccess,
  onDownloadError,
  onDeleteError,
  onRestoreError,
  onRenameError,
}: FileRowActionsProps) {
  const [downloading, setDownloading] = useState(false)
  const [previewing, setPreviewing] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [restoring, setRestoring] = useState(false)
  const [renaming, setRenaming] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [restoreDialogOpen, setRestoreDialogOpen] = useState(false)
  const [renameDialogOpen, setRenameDialogOpen] = useState(false)
  const [renameBaseName, setRenameBaseName] = useState("")
  const [renameExtension, setRenameExtension] = useState("")
  const [previewDialogOpen, setPreviewDialogOpen] = useState(false)
  const [unsupportedDialogOpen, setUnsupportedDialogOpen] = useState(false)
  const [previewContent, setPreviewContent] = useState<string | null>(null)
  const [previewFileName, setPreviewFileName] = useState<string | null>(null)
  const [previewKind, setPreviewKind] = useState<"text" | "image" | null>(null)
  const [previewImageUrl, setPreviewImageUrl] = useState<string | null>(null)

  const textPreviewExtensions: string[] = ["txt", "csv"]
  const imagePreviewExtensions: string[] = ["png", "jpg", "jpeg"]
  const imageMimeByExtension: Record<string, string> = {
    png: "image/png",
    jpg: "image/jpeg",
    jpeg: "image/jpeg",
  }

  const getFileExtension = (name: string) => {
    const parts = name.split(".")
    return parts.length > 1 ? parts[parts.length - 1].toLowerCase() : ""
  }

  const isPreviewSupported = (name: string) => {
    const extension = getFileExtension(name)
    return isPreviewExtension(extension) && supportedPreviewExtensions.includes(extension)
  }

  const handleDownload = async () => {
    if (!privateKey) {
      onDownloadError?.("Crypto keys are not available. Please sign in again.")
      return
    }

    onDownloadError?.(null)
    onDeleteError?.(null)
    setDownloading(true)

    try {
      const encryptedBlob = await downloadFile(file.fileId)
      const { fileName, fileBytes } = await buildDecryptedDownload(
        encryptedBlob,
        file.encryptedFileName,
        file.encryptedFileKey,
        file.fileHash,
        privateKey
      )

      const downloadBlob = new Blob([fileBytes], { type: "application/octet-stream" })
      const url = URL.createObjectURL(downloadBlob)
      const link = document.createElement("a")
      link.href = url
      link.download = fileName
      link.rel = "noopener"
      link.click()
      URL.revokeObjectURL(url)
    } catch {
      onDownloadError?.("Unable to download file. Please try again.")
    } finally {
      setDownloading(false)
    }
  }

  const handlePreview = async () => {
    const extension = getFileExtension(decryptedName)

    if (!isPreviewSupported(decryptedName)) {
      setUnsupportedDialogOpen(true)
      return
    }

    if (!privateKey) {
      onDownloadError?.("Crypto keys are not available. Please sign in again.")
      return
    }

    onDownloadError?.(null)
    onDeleteError?.(null)
    setPreviewing(true)

    try {
      const encryptedBlob = await downloadFile(file.fileId)
      if (textPreviewExtensions.includes(extension)) {
        const { fileName, text } = await buildDecryptedPreviewText(
          encryptedBlob,
          file.encryptedFileName,
          file.encryptedFileKey,
          file.fileHash,
          privateKey
        )

        setPreviewFileName(fileName)
        setPreviewContent(text)
        setPreviewKind("text")
        setPreviewDialogOpen(true)
      } else if (imagePreviewExtensions.includes(extension)) {
        const { fileName, fileBytes } = await buildDecryptedDownload(
          encryptedBlob,
          file.encryptedFileName,
          file.encryptedFileKey,
          file.fileHash,
          privateKey
        )
        const mimeType = imageMimeByExtension[extension] ?? "application/octet-stream"
        const imageBlob = new Blob([fileBytes], { type: mimeType })
        const url = URL.createObjectURL(imageBlob)

        setPreviewFileName(fileName)
        setPreviewImageUrl(url)
        setPreviewKind("image")
        setPreviewDialogOpen(true)
      } else {
        setUnsupportedDialogOpen(true)
      }
    } catch {
      onDownloadError?.("Unable to preview file. Please try again.")
    } finally {
      setPreviewing(false)
    }
  }

  const handleDelete = async () => {
    onDeleteError?.(null)
    onDownloadError?.(null)
    setDeleting(true)

    try {
      await deleteFile(file.fileId)
      onDeleteSuccess?.()
      setDeleteDialogOpen(false)
    } catch {
      onDeleteError?.("Unable to delete file. Please try again.")
    } finally {
      setDeleting(false)
    }
  }

  const handleRename = async () => {
    const trimmedBaseName = renameBaseName.trim()
    if (!trimmedBaseName) {
      onRenameError?.("File name is required.")
      return
    }

    if (!privateKey) {
      onRenameError?.("Crypto keys are not available. Please sign in again.")
      return
    }

    setRenaming(true)
    onRenameError?.(null)

    try {
      const nextFileName = `${trimmedBaseName}${renameExtension}`
      const encryptedFileName = await buildEncryptedFileNameForRename(
        nextFileName,
        file.encryptedFileKey,
        privateKey
      )
      await renameFile(file.fileId, { encryptedFileName })
      setRenameDialogOpen(false)
      onRenameSuccess?.()
    } catch (err) {
      const apiError = err as APIError
      onRenameError?.(apiError.description ?? "Unable to rename file. Please try again.")
    } finally {
      setRenaming(false)
    }
  }

  const handleRestore = async () => {
    onRestoreError?.(null)
    onDownloadError?.(null)
    setRestoring(true)

    try {
      await restoreFile(file.fileId)
      onRestoreSuccess?.()
      setRestoreDialogOpen(false)
    } catch {
      onRestoreError?.("Unable to restore file. Please try again.")
    } finally {
      setRestoring(false)
    }
  }

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            variant="ghost"
            size="icon"
            className="opacity-0 transition-opacity group-hover:opacity-100 group-focus-within:opacity-100 focus:opacity-100"
          >
            <MoreHorizontal className="size-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem disabled={previewing} onClick={() => void handlePreview()}>
            <Eye className="mr-2 size-4" />
            {previewing ? "Preparing preview..." : "Preview"}
          </DropdownMenuItem>
          <DropdownMenuItem disabled={downloading} onClick={() => void handleDownload()}>
            <Download className="mr-2 size-4" />
            {downloading ? "Decrypting..." : "Download"}
          </DropdownMenuItem>
          <DropdownMenuItem
            disabled={renaming || decryptedName === "Decrypting..."}
            onSelect={() => {
              const currentName = decryptedName === "Decrypting..." ? "" : decryptedName
              const { baseName, extension } = splitFileNameAndExtension(currentName)
              setRenameBaseName(baseName)
              setRenameExtension(extension)
              setRenameDialogOpen(true)
            }}
          >
            <Pencil className="mr-2 size-4" />
            Rename
          </DropdownMenuItem>
          {canShare && onShare ? (
            <DropdownMenuItem onClick={() => onShare(file)}>
              <Share2 className="mr-2 size-4" />
              Share
            </DropdownMenuItem>
          ) : null}
          {canDelete ? (
            <DropdownMenuItem
              className="text-destructive focus:text-destructive"
              disabled={deleting}
              onSelect={() => setDeleteDialogOpen(true)}
            >
              <Trash2 className="mr-2 size-4" />
              Delete
            </DropdownMenuItem>
          ) : null}
          {canRestore ? (
            <DropdownMenuItem disabled={restoring} onSelect={() => setRestoreDialogOpen(true)}>
              <RotateCcw className="mr-2 size-4" />
              Restore
            </DropdownMenuItem>
          ) : null}
        </DropdownMenuContent>
      </DropdownMenu>

      <AlertDialog
        open={renameDialogOpen}
        onOpenChange={(nextOpen) => {
          setRenameDialogOpen(nextOpen)
          if (!nextOpen) {
            setRenaming(false)
            onRenameError?.(null)
          }
        }}
      >
        <AlertDialogContent size="sm">
          <AlertDialogHeader>
            <AlertDialogTitle>Rename file</AlertDialogTitle>
          </AlertDialogHeader>
          <div className="space-y-2">
            <div className="flex items-center gap-2">
              <Input
                autoFocus
                placeholder="File name"
                value={renameBaseName}
                onChange={(event) => setRenameBaseName(event.target.value)}
              />
              {renameExtension ? (
                <span className="inline-flex h-10 items-center rounded-md border bg-muted px-3 text-sm text-muted-foreground">
                  {renameExtension}
                </span>
              ) : null}
            </div>
          </div>
          <AlertDialogFooter>
            <AlertDialogCancel variant="outline" disabled={renaming}>
              Cancel
            </AlertDialogCancel>
            <AlertDialogAction disabled={renaming || !renameBaseName.trim()} onClick={handleRename}>
              {renaming ? "Renaming..." : "Rename"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent size="sm">
          <AlertDialogHeader>
            <AlertDialogMedia className="bg-destructive/10 text-destructive dark:bg-destructive/20 dark:text-destructive">
              <Trash2 className="size-5" />
            </AlertDialogMedia>
            <AlertDialogTitle>Delete file?</AlertDialogTitle>
            <AlertDialogDescription>
              This will move the file to Recently Deleted. You can restore it later.
              <span className="mt-2 block text-foreground">{decryptedName}</span>
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel variant="outline" disabled={deleting}>
              Cancel
            </AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={deleting}
              onClick={() => void handleDelete()}
            >
              {deleting ? "Deleting..." : "Delete"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={restoreDialogOpen} onOpenChange={setRestoreDialogOpen}>
        <AlertDialogContent size="sm">
          <AlertDialogHeader>
            <AlertDialogMedia className="bg-primary/10 text-primary dark:bg-primary/20 dark:text-primary">
              <RotateCcw className="size-5" />
            </AlertDialogMedia>
            <AlertDialogTitle>Restore file?</AlertDialogTitle>
            <AlertDialogDescription>
              This will move the file back to My Files.
              <span className="mt-2 block text-foreground">{decryptedName}</span>
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel variant="outline" disabled={restoring}>
              Cancel
            </AlertDialogCancel>
            <AlertDialogAction
              variant="default"
              disabled={restoring}
              onClick={() => void handleRestore()}
            >
              {restoring ? "Restoring..." : "Restore"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog
        open={previewDialogOpen}
        onOpenChange={(open) => {
          setPreviewDialogOpen(open)
          if (!open) {
            if (previewImageUrl) {
              URL.revokeObjectURL(previewImageUrl)
            }
            setPreviewContent(null)
            setPreviewFileName(null)
            setPreviewKind(null)
            setPreviewImageUrl(null)
          }
        }}
      >
        <AlertDialogContent className="max-h-[80vh] sm:max-w-3xl">
          <AlertDialogHeader className="place-items-start text-left">
            <AlertDialogTitle>Preview</AlertDialogTitle>
            <AlertDialogDescription className="break-words">
              {previewFileName ?? decryptedName}
            </AlertDialogDescription>
          </AlertDialogHeader>
          {previewKind === "image" && previewImageUrl ? (
            <div className="max-h-[60vh] overflow-auto rounded-md border bg-muted/20 p-4">
              <img
                src={previewImageUrl}
                alt={previewFileName ?? decryptedName}
                className="mx-auto max-h-[54vh] w-auto max-w-full rounded-md object-contain"
              />
            </div>
          ) : (
            <pre className="max-h-[60vh] overflow-auto rounded-md border bg-muted/20 p-4 font-mono text-sm leading-relaxed text-foreground whitespace-pre-wrap break-words">
              {previewContent ?? "No preview available."}
            </pre>
          )}
          <AlertDialogFooter className="items-center justify-center sm:justify-center">
            <AlertDialogCancel variant="outline">Close</AlertDialogCancel>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={unsupportedDialogOpen} onOpenChange={setUnsupportedDialogOpen}>
        <AlertDialogContent size="sm">
          <AlertDialogHeader>
            <AlertDialogMedia className="bg-muted text-muted-foreground">
              <Eye className="size-5" />
            </AlertDialogMedia>
            <AlertDialogTitle>Preview not available</AlertDialogTitle>
            <AlertDialogDescription>
              Preview currently supports {supportedPreviewLabels.join(", ")}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter className="items-center justify-center sm:justify-center">
            <AlertDialogCancel variant="outline">Close</AlertDialogCancel>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}

import { Button } from "@/components/ui/button"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Input } from "@/components/ui/input"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { renameFolder } from "@/features/files/api/folders.api"
import type { FolderMetadataResponse } from "@/features/files/types/files"
import { buildEncryptedFolderNameForRename } from "@/lib/crypto/file-encryption"
import type { APIError } from "@/lib/api/errors"
import { MoreHorizontal, Pencil } from "lucide-react"
import { useState } from "react"

interface FolderRowActionsProps {
  folder: FolderMetadataResponse
  decryptedName: string
  privateKey: CryptoKey | null
  canRename: boolean
  onRenameSuccess?: () => void
  onRenameError?: (message: string | null) => void
}

export function FolderRowActions({
  folder,
  decryptedName,
  privateKey,
  canRename,
  onRenameSuccess,
  onRenameError,
}: FolderRowActionsProps) {
  const [renaming, setRenaming] = useState(false)
  const [renameDialogOpen, setRenameDialogOpen] = useState(false)
  const [renameInput, setRenameInput] = useState("")

  if (!canRename) {
    return null
  }

  const handleRename = async () => {
    const trimmedName = renameInput.trim()
    if (!trimmedName) {
      onRenameError?.("Folder name is required.")
      return
    }

    if (!privateKey) {
      onRenameError?.("Crypto keys are not available. Please sign in again.")
      return
    }

    setRenaming(true)
    onRenameError?.(null)

    try {
      const encryptedFolderName = await buildEncryptedFolderNameForRename(
        trimmedName,
        folder.encryptedFolderKey,
        privateKey
      )
      await renameFolder(folder.folderId, { encryptedFolderName })
      setRenameDialogOpen(false)
      onRenameSuccess?.()
    } catch (err) {
      const apiError = err as APIError
      onRenameError?.(apiError.description ?? "Unable to rename folder. Please try again.")
    } finally {
      setRenaming(false)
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
          <DropdownMenuItem
            disabled={renaming || decryptedName === "Decrypting..."}
            onSelect={() => {
              setRenameInput(decryptedName === "Decrypting..." ? "" : decryptedName)
              setRenameDialogOpen(true)
            }}
          >
            <Pencil className="mr-2 size-4" />
            Rename
          </DropdownMenuItem>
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
            <AlertDialogTitle>Rename folder</AlertDialogTitle>
          </AlertDialogHeader>
          <Input
            autoFocus
            placeholder="Folder name"
            value={renameInput}
            onChange={(event) => setRenameInput(event.target.value)}
          />
          <AlertDialogFooter>
            <AlertDialogCancel variant="outline" disabled={renaming}>
              Cancel
            </AlertDialogCancel>
            <AlertDialogAction disabled={renaming || !renameInput.trim()} onClick={handleRename}>
              {renaming ? "Renaming..." : "Rename"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}

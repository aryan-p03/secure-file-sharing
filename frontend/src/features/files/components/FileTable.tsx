import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Skeleton } from "@/components/ui/skeleton"
import { File, Files, Folder } from "lucide-react"
import { useState } from "react"
import { formatBytes, formatDate } from "@/lib/format"
import type { FileMetadataResponse, FolderMetadataResponse } from "@/features/files/types/files"
import { useCrypto } from "@/features/crypto/context/crypto-context"
import { useDecryptedFileNames } from "@/features/files/hooks/use-decrypted-file-names"
import { useDecryptedFolderNames } from "@/features/files/hooks/use-decrypted-folder-names"
import { FileRowActions } from "@/features/files/components/FileRowActions"
import { FileTableAlerts } from "@/features/files/components/FileTableAlerts"
import { FolderRowActions } from "@/features/files/components/FolderRowActions"

interface FileTableProps {
  files: FileMetadataResponse[]
  folders?: FolderMetadataResponse[]
  isLoading: boolean
  error: string | null
  onFolderOpen?: (folder: FolderMetadataResponse) => void
  onShare?: (file: FileMetadataResponse) => void
  onDeleteSuccess?: () => void
  onRestoreSuccess?: () => void
  onRenameSuccess?: () => void
  canShare?: boolean
  canDelete?: boolean
  canRestore?: boolean
  canRename?: boolean
  columns?: "default" | "shared" | "deleted"
}

export function FileTable({
  files,
  folders = [],
  isLoading,
  error,
  onFolderOpen,
  onShare,
  onDeleteSuccess,
  onRestoreSuccess,
  onRenameSuccess,
  canShare = Boolean(onShare),
  canDelete = true,
  canRestore = false,
  canRename = false,
  columns = "default",
}: FileTableProps) {
  const [downloadError, setDownloadError] = useState<string | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [restoreError, setRestoreError] = useState<string | null>(null)
  const [renameError, setRenameError] = useState<string | null>(null)
  const { privateKey } = useCrypto()
  const decryptedNames = useDecryptedFileNames(files, privateKey)
  const decryptedFolderNames = useDecryptedFolderNames(folders, privateKey)
  const hasItems = folders.length > 0 || files.length > 0
  const emptyCopy =
    columns === "shared"
      ? "Files shared with you will show up here."
      : columns === "deleted"
        ? "Deleted files stay here until restored."
        : canShare && !canDelete
          ? "Files you share with others will show up here."
          : "Upload a file or create a folder to get started."

  if (isLoading) {
    return <FileTableSkeleton />
  }

  if (error) {
    return (
      <div className="rounded-xl border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive">
        {error}
      </div>
    )
  }

  if (!hasItems) {
    return (
      <div className="rounded-xl border bg-background p-10 text-center">
        <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-muted/60">
          <Files className="size-5 text-muted-foreground" />
        </div>
        <h3 className="mt-4 text-base font-semibold">Nothing here yet</h3>
        <p className="mt-2 text-sm text-muted-foreground">{emptyCopy}</p>
      </div>
    )
  }

  return (
    <div className="rounded-xl border bg-background">
      <FileTableAlerts
        downloadError={downloadError}
        deleteError={deleteError}
        restoreError={restoreError}
        renameError={renameError}
      />
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="text-xs uppercase tracking-wide text-muted-foreground">
              Name
            </TableHead>
            {columns === "default" ? (
              <TableHead className="text-xs uppercase tracking-wide text-muted-foreground">
                Created
              </TableHead>
            ) : null}
            {columns === "shared" ? (
              <TableHead className="text-xs uppercase tracking-wide text-muted-foreground">
                Date shared
              </TableHead>
            ) : null}
            {columns === "deleted" ? (
              <TableHead className="text-xs uppercase tracking-wide text-muted-foreground">
                Date deleted
              </TableHead>
            ) : null}
            <TableHead className="text-xs uppercase tracking-wide text-muted-foreground text-right">
              Size
            </TableHead>
            <TableHead className="w-12" />
          </TableRow>
        </TableHeader>

        <TableBody>
          {folders.map((folder) => (
            <TableRow key={folder.folderId} className="group h-12 hover:bg-muted/50">
              <TableCell className="align-middle">
                <button
                  type="button"
                  onClick={() => onFolderOpen?.(folder)}
                  disabled={!onFolderOpen}
                  className="flex w-full items-center gap-2 text-left disabled:cursor-default"
                >
                  <Folder className="size-4 text-muted-foreground" />
                  <span className="truncate leading-none font-medium">
                    {decryptedFolderNames[folder.folderId] ?? "Decrypting..."}
                  </span>
                </button>
              </TableCell>

              {columns === "default" ? (
                <TableCell className="align-middle text-muted-foreground">
                  {formatDate(folder.createdAt)}
                </TableCell>
              ) : null}

              {columns === "shared" ? (
                <TableCell className="align-middle text-muted-foreground">-</TableCell>
              ) : null}

              {columns === "deleted" ? (
                <TableCell className="align-middle text-muted-foreground">
                  {folder.deletedAt ? formatDate(folder.deletedAt) : "-"}
                </TableCell>
              ) : null}

              <TableCell className="align-middle text-muted-foreground text-right">-</TableCell>
              <TableCell className="align-middle text-right">
                <FolderRowActions
                  folder={folder}
                  decryptedName={decryptedFolderNames[folder.folderId] ?? "Decrypting..."}
                  privateKey={privateKey}
                  canRename={canRename}
                  onRenameSuccess={onRenameSuccess}
                  onRenameError={setRenameError}
                />
              </TableCell>
            </TableRow>
          ))}
          {files.map((file) => (
            <TableRow key={file.fileId} className="group h-12 hover:bg-muted/50">
              <TableCell className="align-middle">
                <div className="flex items-center gap-2">
                  <File className="size-4 text-muted-foreground" />
                  <span className="truncate leading-none font-medium">
                    {decryptedNames[file.fileId] ?? "Decrypting..."}
                  </span>
                </div>
              </TableCell>

              {columns === "default" ? (
                <TableCell className="align-middle text-muted-foreground">
                  {formatDate(file.createdAt)}
                </TableCell>
              ) : null}

              {columns === "shared" ? (
                <TableCell className="align-middle text-muted-foreground">
                  {formatDate(file.sharedAt)}
                </TableCell>
              ) : null}

              {columns === "deleted" ? (
                <TableCell className="align-middle text-muted-foreground">
                  {file.deletedAt ? formatDate(file.deletedAt) : "-"}
                </TableCell>
              ) : null}

              <TableCell className="align-middle text-muted-foreground text-right">
                {formatBytes(file.sizeInBytes)}
              </TableCell>

              <TableCell className="align-middle text-right">
                <FileRowActions
                  file={file}
                  decryptedName={decryptedNames[file.fileId] ?? "Decrypting..."}
                  privateKey={privateKey}
                  canShare={canShare}
                  canDelete={canDelete}
                  canRestore={canRestore}
                  onShare={onShare}
                  onDeleteSuccess={onDeleteSuccess}
                  onRestoreSuccess={onRestoreSuccess}
                  onRenameSuccess={onRenameSuccess}
                  onDownloadError={setDownloadError}
                  onDeleteError={setDeleteError}
                  onRestoreError={setRestoreError}
                  onRenameError={setRenameError}
                />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}

function FileTableSkeleton() {
  return (
    <div className="rounded-xl border bg-background">
      <div className="border-b px-4 py-3">
        <Skeleton className="h-4 w-40" />
      </div>
      <div className="divide-y">
        {Array.from({ length: 5 }).map((_, index) => (
          <div
            key={index}
            className="grid grid-cols-[1.5fr_0.8fr_0.4fr_48px] items-center gap-4 px-4 py-3"
          >
            <div className="flex items-center gap-2">
              <Skeleton className="h-4 w-4" />
              <Skeleton className="h-4 w-full max-w-[220px]" />
            </div>
            <Skeleton className="h-4 w-28" />
            <Skeleton className="h-4 w-16 justify-self-end" />
            <Skeleton className="h-8 w-8 justify-self-end" />
          </div>
        ))}
      </div>
    </div>
  )
}

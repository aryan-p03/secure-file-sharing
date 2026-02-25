import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { File } from "lucide-react"
import { useState } from "react"
import { formatBytes, formatDate } from "@/lib/format"
import type { FileMetadataResponse } from "@/features/files/types/files"
import { useCrypto } from "@/features/crypto/context/crypto-context"
import { useDecryptedFileNames } from "@/features/files/hooks/use-decrypted-file-names"
import { FileRowActions } from "@/features/files/components/FileRowActions"
import { FileTableAlerts } from "@/features/files/components/FileTableAlerts"

interface FileTableProps {
  files: FileMetadataResponse[]
  isLoading: boolean
  error: string | null
  onShare?: (file: FileMetadataResponse) => void
  onDeleteSuccess?: () => void
  onRestoreSuccess?: () => void
  canShare?: boolean
  canDelete?: boolean
  canRestore?: boolean
  columns?: "default" | "shared" | "deleted"
}

export function FileTable({
  files,
  isLoading,
  error,
  onShare,
  onDeleteSuccess,
  onRestoreSuccess,
  canShare = Boolean(onShare),
  canDelete = true,
  canRestore = false,
  columns = "default",
}: FileTableProps) {
  const [downloadError, setDownloadError] = useState<string | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [restoreError, setRestoreError] = useState<string | null>(null)
  const { privateKey } = useCrypto()
  const decryptedNames = useDecryptedFileNames(files, privateKey)

  if (isLoading) {
    return <div className="text-sm text-muted-foreground">Loading files...</div>
  }

  if (error) {
    return <div className="text-sm text-destructive">Unable to load files. Please try again.</div>
  }

  return (
    <div className="rounded-xl border bg-background">
      <FileTableAlerts
        downloadError={downloadError}
        deleteError={deleteError}
        restoreError={restoreError}
      />
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Name</TableHead>
            {columns === "default" ? <TableHead>Created</TableHead> : null}
            {columns === "shared" ? <TableHead>Date shared</TableHead> : null}
            {columns === "deleted" ? <TableHead>Date deleted</TableHead> : null}
            <TableHead>Size</TableHead>
            <TableHead className="w-12" />
          </TableRow>
        </TableHeader>

        <TableBody>
          {files.map((file) => (
            <TableRow key={file.fileId} className="group hover:bg-muted/50">
              <TableCell className="align-middle">
                <div className="flex items-center gap-2">
                  <File className="size-4 text-muted-foreground" />
                  <span className="truncate leading-none">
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

              <TableCell className="align-middle text-muted-foreground">
                {formatBytes(file.sizeInBytes)}
              </TableCell>

              <TableCell className="align-middle">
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
                  onDownloadError={setDownloadError}
                  onDeleteError={setDeleteError}
                  onRestoreError={setRestoreError}
                />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

import { Download, File, MoreHorizontal, Share2, Trash2 } from "lucide-react"
import { useEffect, useState } from "react"
import { formatBytes, formatDate } from "@/lib/format"
import type { FileMetadataResponse } from "@/features/files/types/files"
import { downloadFile } from "@/features/files/api/files.api"
import { buildDecryptedDownload, decryptFileNameForListing } from "@/lib/crypto/file-encryption"
import { useCrypto } from "@/features/crypto/context/crypto-context"

interface FileTableProps {
  files: FileMetadataResponse[]
  isLoading: boolean
  error: string | null
  onShare?: (file: FileMetadataResponse) => void
  canShare?: boolean
  canDelete?: boolean
  columns?: "default" | "shared" | "deleted"
}

export function FileTable({
  files,
  isLoading,
  error,
  onShare,
  canShare = Boolean(onShare),
  canDelete = true,
  columns = "default",
}: FileTableProps) {
  const [downloadError, setDownloadError] = useState<string | null>(null)
  const [downloadingId, setDownloadingId] = useState<string | null>(null)
  const [decryptedNames, setDecryptedNames] = useState<Record<string, string>>({})
  const { privateKey } = useCrypto()

  useEffect(() => {
    let cancelled = false

    async function decryptNames() {
      if (!privateKey || files.length === 0) {
        await Promise.resolve()
        if (!cancelled) {
          setDecryptedNames({})
        }
        return
      }

      try {
        const entries = await Promise.all(
          files.map(async (file) => {
            const name = await decryptFileNameForListing(
              file.encryptedFileName,
              file.encryptedFileKey,
              privateKey
            )
            return [file.fileId, name] as const
          })
        )

        if (!cancelled) {
          setDecryptedNames(Object.fromEntries(entries))
        }
      } catch {
        if (!cancelled) {
          setDecryptedNames({})
        }
      }
    }

    void decryptNames()

    return () => {
      cancelled = true
    }
  }, [files, privateKey])

  const handleDownload = async (file: FileMetadataResponse) => {
    if (!privateKey) {
      setDownloadError("Crypto keys are not available. Please sign in again.")
      return
    }

    setDownloadError(null)
    setDownloadingId(file.fileId)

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
      setDownloadError("Unable to download file. Please try again.")
    } finally {
      setDownloadingId(null)
    }
  }

  if (isLoading) {
    return <div className="text-sm text-muted-foreground">Loading files...</div>
  }

  if (error) {
    return <div className="text-sm text-destructive">Unable to load files. Please try again.</div>
  }

  return (
    <div className="rounded-xl border bg-background">
      {downloadError ? (
        <div className="border-b px-4 py-3 text-xs text-destructive">{downloadError}</div>
      ) : null}
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="w-12">
              <Checkbox />
            </TableHead>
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
                <Checkbox />
              </TableCell>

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
                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="opacity-0 transition-opacity group-hover:opacity-100 focus:opacity-100"
                    >
                      <MoreHorizontal className="size-4" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem
                      disabled={downloadingId === file.fileId}
                      onClick={() => void handleDownload(file)}
                    >
                      <Download className="mr-2 size-4" />
                      {downloadingId === file.fileId ? "Decrypting..." : "Download"}
                    </DropdownMenuItem>
                    {canShare && onShare ? (
                      <DropdownMenuItem onClick={() => onShare(file)}>
                        <Share2 className="mr-2 size-4" />
                        Share
                      </DropdownMenuItem>
                    ) : null}
                    {canDelete ? (
                      <DropdownMenuItem className="text-destructive focus:text-destructive">
                        <Trash2 className="mr-2 size-4" />
                        Delete
                      </DropdownMenuItem>
                    ) : null}
                  </DropdownMenuContent>
                </DropdownMenu>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}

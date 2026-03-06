import { SidebarProvider, SidebarInset } from "@/components/ui/sidebar"

import { useCallback, useMemo, useState } from "react"
import { FilesSidebar } from "@/features/files/components/FilesSidebar"
import { FilesHeader } from "@/features/files/components/FilesHeader"
import { FileTable } from "@/features/files/components/FileTable"
import { useFiles } from "@/features/files/hooks/use-files"
import type { FileMetadataResponse } from "@/features/files/types/files"
import { ShareFileSheet } from "@/features/files/components/ShareFileSheet"
import type { GetFilesParams } from "@/features/files/types/files"

interface FilesLayoutProps {
  scope: NonNullable<GetFilesParams["scope"]>
  title: string
  showUpload?: boolean
}

export function FilesLayout({ scope, title, showUpload = true }: FilesLayoutProps) {
  const params = useMemo(() => ({ scope }), [scope])
  const { files, isLoading, error, refresh } = useFiles(params)
  const [shareOpen, setShareOpen] = useState(false)
  const [shareFile, setShareFile] = useState<FileMetadataResponse | null>(null)
  const canShare = scope === "owned" || scope === "shared_with_others"
  const canDelete = scope === "owned"
  const canRestore = scope === "deleted"
  const columns =
    scope === "shared_with_me" ? "shared" : scope === "deleted" ? "deleted" : "default"

  const handleShare = useCallback((file: FileMetadataResponse) => {
    setShareFile(file)
    setShareOpen(true)
  }, [])

  const handleShareOpenChange = useCallback((nextOpen: boolean) => {
    setShareOpen(nextOpen)
    if (!nextOpen) {
      setShareFile(null)
    }
  }, [])

  return (
    <SidebarProvider>
      <FilesSidebar />

      <SidebarInset>
        <FilesHeader title={title} showUpload={showUpload} onUploadComplete={refresh} />

        <div className="flex flex-1 flex-col gap-4 p-4 pt-0">
          <FileTable
            files={files}
            isLoading={isLoading}
            error={error}
            onShare={canShare ? handleShare : undefined}
            onDeleteSuccess={canDelete ? refresh : undefined}
            onRestoreSuccess={canRestore ? refresh : undefined}
            canShare={canShare}
            canDelete={canDelete}
            canRestore={canRestore}
            columns={columns}
          />
        </div>
      </SidebarInset>

      {canShare ? (
        <ShareFileSheet file={shareFile} open={shareOpen} onOpenChange={handleShareOpenChange} />
      ) : null}
    </SidebarProvider>
  )
}

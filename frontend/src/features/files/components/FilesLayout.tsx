import { SidebarProvider, SidebarInset } from "@/components/ui/sidebar"

import { useCallback, useState } from "react"
import { FilesSidebar } from "@/features/files/components/FilesSidebar"
import { FilesHeader } from "@/features/files/components/FilesHeader"
import { FileTable } from "@/features/files/components/FileTable"
import { useFiles } from "@/features/files/hooks/use-files"
import type { FileMetadataResponse } from "@/features/files/types/files"
import { ShareFileSheet } from "@/features/files/components/ShareFileSheet"

export function FilesLayout() {
  const { files, isLoading, error, refresh } = useFiles()
  const [shareOpen, setShareOpen] = useState(false)
  const [shareFile, setShareFile] = useState<FileMetadataResponse | null>(null)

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
        <FilesHeader onUploadComplete={refresh} />

        <div className="flex flex-1 flex-col gap-4 p-4 pt-0">
          <FileTable files={files} isLoading={isLoading} error={error} onShare={handleShare} />
        </div>
      </SidebarInset>

      <ShareFileSheet file={shareFile} open={shareOpen} onOpenChange={handleShareOpenChange} />
    </SidebarProvider>
  )
}

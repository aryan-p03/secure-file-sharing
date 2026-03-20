import { SidebarProvider, SidebarInset } from "@/components/ui/sidebar"

import { useCallback, useMemo, useState } from "react"
import { useSearchParams } from "react-router-dom"
import { FilesSidebar } from "@/features/files/components/FilesSidebar"
import { FilesHeader } from "@/features/files/components/FilesHeader"
import { FileTable } from "@/features/files/components/FileTable"
import { useFiles } from "@/features/files/hooks/use-files"
import { useFolders } from "@/features/files/hooks/use-folders"
import { useFolderBreadcrumbs } from "@/features/files/hooks/use-folder-breadcrumbs"
import type { FileMetadataResponse, FileScope } from "@/features/files/types/files"
import { ShareFileSheet } from "@/features/files/components/ShareFileSheet"
import { useCrypto } from "@/features/crypto/context/crypto-context"

interface FilesLayoutProps {
  scope: FileScope
  title: string
  showUpload?: boolean
}

export function FilesLayout({ scope, title, showUpload = true }: FilesLayoutProps) {
  const [searchParams, setSearchParams] = useSearchParams()
  const folderId = searchParams.get("folderId") ?? undefined
  const params = useMemo(() => ({ scope, folderId }), [scope, folderId])
  const canListFolders = scope === "owned"
  const folderParams = useMemo(() => ({ scope, parentId: folderId }), [scope, folderId])
  const {
    files,
    isLoading: filesLoading,
    error: filesError,
    refresh: refreshFiles,
  } = useFiles(params)
  const {
    folders,
    isLoading: foldersLoading,
    error: foldersError,
    refresh: refreshFolders,
  } = useFolders(folderParams, { enabled: canListFolders })
  const { privateKey } = useCrypto()
  const { breadcrumbs, error: breadcrumbsError } = useFolderBreadcrumbs(folderId, privateKey)
  const [shareOpen, setShareOpen] = useState(false)
  const [shareFile, setShareFile] = useState<FileMetadataResponse | null>(null)
  const canShare = scope === "owned" || scope === "shared_with_others"
  const canDelete = scope === "owned"
  const canRestore = scope === "deleted"
  const canCreateFolder = scope === "owned"
  const columns =
    scope === "shared_with_me" ? "shared" : scope === "deleted" ? "deleted" : "default"
  const isLoading = filesLoading || foldersLoading
  const error = filesError ?? foldersError

  const refreshAll = useCallback(() => {
    void refreshFiles()
    void refreshFolders()
  }, [refreshFiles, refreshFolders])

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

  const handleFolderOpen = useCallback(
    (nextFolder: { folderId: string }) => {
      setSearchParams((current) => {
        const updated = new URLSearchParams(current)
        updated.set("folderId", nextFolder.folderId)
        return updated
      })
    },
    [setSearchParams]
  )

  return (
    <SidebarProvider>
      <FilesSidebar />

      <SidebarInset>
        <FilesHeader
          title={title}
          showUpload={showUpload}
          showCreateFolder={canCreateFolder}
          folderId={folderId}
          breadcrumbs={breadcrumbs}
          breadcrumbsError={breadcrumbsError}
          onUploadComplete={refreshAll}
          onFolderCreated={refreshAll}
        />

        <div className="flex flex-1 flex-col gap-4 p-4 pt-0">
          <FileTable
            files={files}
            folders={folders}
            isLoading={isLoading}
            error={error}
            onFolderOpen={handleFolderOpen}
            onShare={canShare ? handleShare : undefined}
            onDeleteSuccess={canDelete ? refreshAll : undefined}
            onRestoreSuccess={canRestore ? refreshAll : undefined}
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

import { SidebarProvider, SidebarInset } from "@/components/ui/sidebar"
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbLink,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb"

import { Fragment, useCallback, useMemo, useState } from "react"
import { Link, useLocation, useSearchParams } from "react-router-dom"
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
  const location = useLocation()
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
  const canRename = scope === "owned"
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

  return (
    <SidebarProvider>
      <FilesSidebar />

      <SidebarInset>
        <FilesHeader
          title={title}
          showUpload={showUpload}
          showCreateFolder={canCreateFolder}
          folderId={folderId}
          onUploadComplete={refreshAll}
          onFolderCreated={refreshAll}
        />

        <div className="flex flex-1 flex-col gap-6 px-6 pb-8 pt-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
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
            {breadcrumbsError ? (
              <span className="text-xs text-destructive">{breadcrumbsError}</span>
            ) : null}
          </div>
          <FileTable
            files={files}
            folders={folders}
            isLoading={isLoading}
            error={error}
            onFolderOpen={handleFolderOpen}
            onShare={canShare ? handleShare : undefined}
            onDeleteSuccess={canDelete ? refreshAll : undefined}
            onRestoreSuccess={canRestore ? refreshAll : undefined}
            onRenameSuccess={canRename ? refreshAll : undefined}
            canShare={canShare}
            canDelete={canDelete}
            canRestore={canRestore}
            canRename={canRename}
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

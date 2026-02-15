import { SidebarProvider, SidebarInset } from "@/components/ui/sidebar"

import { FilesSidebar } from "@/features/files/components/FilesSidebar"
import { FilesHeader } from "@/features/files/components/FilesHeader"
import { FileTable } from "@/features/files/components/FileTable"
import { useFiles } from "@/features/files/hooks/use-files"

export function FilesLayout() {
  const { files, isLoading, error, refresh } = useFiles()

  return (
    <SidebarProvider>
      <FilesSidebar />

      <SidebarInset>
        <FilesHeader onUploadComplete={refresh} />

        <div className="flex flex-1 flex-col gap-4 p-4 pt-0">
          <FileTable files={files} isLoading={isLoading} error={error} />
        </div>
      </SidebarInset>
    </SidebarProvider>
  )
}

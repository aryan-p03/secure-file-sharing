import { SidebarProvider, SidebarInset } from "@/components/ui/sidebar"

import { FilesSidebar } from "@/features/files/components/FilesSidebar"
import { FilesHeader } from "@/features/files/components/FilesHeader"
import { FileTable } from "@/features/files/components/FileTable"

export function FilesLayout() {
  return (
    <SidebarProvider>
      <FilesSidebar />

      <SidebarInset>
        <FilesHeader />

        <div className="flex flex-1 flex-col gap-4 p-4 pt-0">
          <FileTable />
        </div>
      </SidebarInset>
    </SidebarProvider>
  )
}

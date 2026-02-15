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

import { Download, File, MoreHorizontal, Trash2 } from "lucide-react"
import { formatBytes, formatDate } from "@/lib/format"
import { useFiles } from "@/features/files/hooks/use-files"

export function FileTable() {
  const { files, isLoading, error } = useFiles()

  if (isLoading) {
    return <div className="text-sm text-muted-foreground">Loading files...</div>
  }

  if (error) {
    return <div className="text-sm text-destructive">Unable to load files. Please try again.</div>
  }

  return (
    <div className="rounded-xl border bg-background">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="w-12">
              <Checkbox />
            </TableHead>
            <TableHead>Name</TableHead>
            <TableHead>Created</TableHead>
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
                  <span className="truncate leading-none">{file.encryptedFileName}</span>
                </div>
              </TableCell>

              <TableCell className="align-middle text-muted-foreground">
                {formatDate(file.createdAt)}
              </TableCell>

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
                    <DropdownMenuItem>
                      <Download className="mr-2 size-4" />
                      Download
                    </DropdownMenuItem>
                    <DropdownMenuItem className="text-destructive focus:text-destructive">
                      <Trash2 className="mr-2 size-4" />
                      Delete
                    </DropdownMenuItem>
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

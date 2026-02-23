import { FilesLayout } from "@/features/files/components/FilesLayout"

export default function DeletedFiles() {
  return <FilesLayout scope="deleted" title="Recently Deleted" showUpload={false} />
}

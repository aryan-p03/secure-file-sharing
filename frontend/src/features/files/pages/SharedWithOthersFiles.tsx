import { FilesLayout } from "@/features/files/components/FilesLayout"

export default function SharedWithOthersFiles() {
  return <FilesLayout scope="shared_with_others" title="Shared With Others" showUpload={false} />
}

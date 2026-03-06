import { FilesLayout } from "@/features/files/components/FilesLayout"

export default function SharedWithMeFiles() {
  return <FilesLayout scope="shared_with_me" title="Shared With Me" showUpload={false} />
}

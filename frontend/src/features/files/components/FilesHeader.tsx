import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
} from "@/components/ui/breadcrumb"
import { SidebarTrigger } from "@/components/ui/sidebar"
import { Button } from "@/components/ui/button"
import { Upload } from "lucide-react"
import { useRef, useState } from "react"
import type { ChangeEvent } from "react"

import { uploadFile } from "@/features/files/api/files.api"
import { buildEncryptedUploadRequest } from "@/lib/crypto/file-encryption"
import { useCrypto } from "@/features/crypto/context/crypto-context"

interface FilesHeaderProps {
  title: string
  showUpload?: boolean
  onUploadComplete?: () => void
}

export function FilesHeader({ title, showUpload = true, onUploadComplete }: FilesHeaderProps) {
  const inputRef = useRef<HTMLInputElement | null>(null)
  const [isUploading, setIsUploading] = useState(false)
  const [uploadError, setUploadError] = useState<string | null>(null)
  const { publicKey } = useCrypto()

  const handleUploadClick = () => {
    inputRef.current?.click()
  }

  const handleFileChange = async (event: ChangeEvent<HTMLInputElement>) => {
    const selectedFile = event.target.files?.[0]
    event.target.value = ""

    if (!selectedFile) {
      return
    }

    if (!publicKey) {
      setUploadError("Crypto keys are not available. Please sign in again.")
      return
    }

    setIsUploading(true)
    setUploadError(null)

    try {
      const payload = await buildEncryptedUploadRequest(selectedFile, publicKey)
      await uploadFile(payload)
      onUploadComplete?.()
    } catch {
      setUploadError("Unable to upload file. Please try again.")
    } finally {
      setIsUploading(false)
    }
  }

  return (
    <header className="flex h-16 shrink-0 items-center transition-[height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-12">
      <div className="flex items-center gap-2 px-4">
        <SidebarTrigger className="-ml-1" />

        <Breadcrumb>
          <BreadcrumbList>
            <BreadcrumbItem>
              <BreadcrumbPage>{title}</BreadcrumbPage>
            </BreadcrumbItem>
          </BreadcrumbList>
        </Breadcrumb>
      </div>

      {showUpload ? (
        <div className="ml-auto flex items-center gap-3 px-4">
          {uploadError ? <span className="text-xs text-destructive">{uploadError}</span> : null}
          <input ref={inputRef} type="file" className="hidden" onChange={handleFileChange} />
          <Button onClick={handleUploadClick} disabled={isUploading}>
            <Upload className="mr-2 size-4" />
            {isUploading ? "Encrypting..." : "Upload"}
          </Button>
        </div>
      ) : null}
    </header>
  )
}

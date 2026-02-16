import { useEffect, useMemo, useRef, useState } from "react"
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import type { FileMetadataResponse } from "@/features/files/types/files"
import type { UserSearchResponse } from "@/features/users/types/users"
import { getUserPublicKey, getUsers } from "@/features/users/api/users.api"
import { shareFile } from "@/features/files/api/files.api"
import { useCrypto } from "@/features/crypto/context/crypto-context"
import { importPublicKeyFromBase64Jwk } from "@/lib/crypto/registration-keys"
import { rewrapFileKeyForRecipient } from "@/lib/crypto/file-encryption"
import { toAPIError } from "@/lib/api/errors"

interface ShareFileSheetProps {
  file: FileMetadataResponse | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

const DEFAULT_PAGE_SIZE = 20

export function ShareFileSheet({ file, open, onOpenChange }: ShareFileSheetProps) {
  const { privateKey } = useCrypto()
  const [query, setQuery] = useState("")
  const [users, setUsers] = useState<UserSearchResponse[]>([])
  const [selectedUser, setSelectedUser] = useState<UserSearchResponse | null>(null)
  const [isLoading, setIsLoading] = useState(false)
  const [isSharing, setIsSharing] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [success, setSuccess] = useState<string | null>(null)
  const requestIdRef = useRef(0)

  const canShare = useMemo(
    () => Boolean(file && selectedUser && privateKey),
    [file, selectedUser, privateKey]
  )

  useEffect(() => {
    if (!open) {
      setQuery("")
      setUsers([])
      setSelectedUser(null)
      setError(null)
      setSuccess(null)
      setIsLoading(false)
      setIsSharing(false)
      return
    }

    if (!query.trim()) {
      setUsers([])
      setSelectedUser(null)
      setError(null)
      setIsLoading(false)
      return
    }

    const requestId = requestIdRef.current + 1
    requestIdRef.current = requestId
    setIsLoading(true)
    setError(null)

    const run = async () => {
      try {
        const response = await getUsers({
          search: query.trim(),
          page: 1,
          pageSize: DEFAULT_PAGE_SIZE,
        })
        if (requestIdRef.current !== requestId) {
          return
        }
        setUsers(response.items)
      } catch {
        if (requestIdRef.current !== requestId) {
          return
        }
        setUsers([])
        setError("Unable to load users. Please try again.")
      } finally {
        if (requestIdRef.current === requestId) {
          setIsLoading(false)
        }
      }
    }

    void run()
  }, [open, query])

  const handleShare = async () => {
    if (!file || !selectedUser) {
      return
    }

    if (!privateKey) {
      setError("Crypto keys are not available. Please sign in again.")
      return
    }

    setIsSharing(true)
    setError(null)
    setSuccess(null)

    try {
      const publicKeyResponse = await getUserPublicKey(selectedUser.userId)
      const recipientPublicKey = await importPublicKeyFromBase64Jwk(publicKeyResponse.publicKey)
      const encryptedFileKey = await rewrapFileKeyForRecipient(
        file.encryptedFileKey,
        privateKey,
        recipientPublicKey
      )

      await shareFile(file.fileId, {
        recipientUserId: selectedUser.userId,
        encryptedFileKey,
      })

      setSuccess(`Shared with ${selectedUser.username}.`)
      setSelectedUser(null)
      setQuery("")
      setUsers([])
    } catch (err) {
      const apiError = toAPIError(err)
      setError(apiError.description || "Unable to share file. Please try again.")
    } finally {
      setIsSharing(false)
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>Share file</SheetTitle>
          <SheetDescription>Search for a user to share this file with.</SheetDescription>
        </SheetHeader>

        <div className="space-y-4 px-4">
          <Input
            placeholder="Search by username"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
          />

          {error ? <div className="text-xs text-destructive">{error}</div> : null}
          {success ? <div className="text-xs text-emerald-600">{success}</div> : null}

          <div className="space-y-2">
            {isLoading ? <div className="text-xs text-muted-foreground">Searching...</div> : null}

            {!isLoading && query.trim() && users.length === 0 ? (
              <div className="text-xs text-muted-foreground">No users found.</div>
            ) : null}

            {users.map((user) => {
              const isSelected = selectedUser?.userId === user.userId
              return (
                <button
                  key={user.userId}
                  type="button"
                  onClick={() => setSelectedUser(user)}
                  className={`flex w-full items-center justify-between rounded-md border px-3 py-2 text-left text-sm transition ${
                    isSelected
                      ? "border-primary bg-primary/10"
                      : "border-transparent bg-muted/40 hover:bg-muted"
                  }`}
                >
                  <div>
                    <div className="font-medium">{user.username}</div>
                    <div className="text-xs text-muted-foreground">{user.email}</div>
                  </div>
                  {isSelected ? <span className="text-xs text-primary">Selected</span> : null}
                </button>
              )
            })}
          </div>
        </div>

        <SheetFooter>
          <Button onClick={handleShare} disabled={!canShare || isSharing}>
            {isSharing ? "Sharing..." : "Share"}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}

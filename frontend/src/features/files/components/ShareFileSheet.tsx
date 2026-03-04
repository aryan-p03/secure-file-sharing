import { useEffect, useMemo, useState } from "react"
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
import { Badge } from "@/components/ui/badge"
import { Separator } from "@/components/ui/separator"
import { Skeleton } from "@/components/ui/skeleton"
import type { FileMetadataResponse, FileShareResponse } from "@/features/files/types/files"
import type { UserSearchResponse } from "@/features/users/types/users"
import { getUserPublicKey } from "@/features/users/api/users.api"
import { shareFile, unshareFile } from "@/features/files/api/files.api"
import { useFileShares } from "@/features/files/hooks/use-file-shares"
import { useUserSearch } from "@/features/files/hooks/use-user-search"
import { useCrypto } from "@/features/crypto/context/crypto-context"
import { importPublicKeyFromBase64Jwk } from "@/lib/crypto/registration-keys"
import { rewrapFileKeyForRecipient } from "@/lib/crypto/file-encryption"
import type { APIError } from "@/lib/api/errors"

interface ShareFileSheetProps {
  file: FileMetadataResponse | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

const DEFAULT_PAGE_SIZE = 20

export function ShareFileSheet({ file, open, onOpenChange }: ShareFileSheetProps) {
  const { privateKey } = useCrypto()
  const [query, setQuery] = useState("")
  const [selectedUser, setSelectedUser] = useState<UserSearchResponse | null>(null)
  const [isSharing, setIsSharing] = useState(false)
  const [removingUserIds, setRemovingUserIds] = useState<Set<string>>(new Set())
  const [error, setError] = useState<string | null>(null)
  const [success, setSuccess] = useState<string | null>(null)
  const {
    users,
    isLoading,
    error: searchError,
  } = useUserSearch({
    open,
    query,
    pageSize: DEFAULT_PAGE_SIZE,
  })
  const {
    shares,
    setShares,
    isLoading: isSharesLoading,
    error: sharesError,
    setError: setSharesError,
  } = useFileShares({
    open,
    fileId: file?.fileId ?? null,
    pageSize: DEFAULT_PAGE_SIZE,
  })
  const sharedUserIds = useMemo(() => new Set(shares.map((share) => share.userId)), [shares])
  const displayError = error ?? searchError

  const canShare = useMemo(
    () => Boolean(file && selectedUser && privateKey),
    [file, selectedUser, privateKey]
  )

  useEffect(() => {
    if (!open) {
      setQuery("")
      setSelectedUser(null)
      setError(null)
      setSuccess(null)
      setIsSharing(false)
      setRemovingUserIds(new Set())
      return
    }

    if (query.trim()) {
      setSuccess(null)
      setError(null)
    }

    if (!query.trim()) {
      setSelectedUser(null)
      setError(null)
    }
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
      setShares((current) => {
        if (current.some((share) => share.userId === selectedUser.userId)) {
          return current
        }
        return [
          {
            userId: selectedUser.userId,
            username: selectedUser.username,
            email: selectedUser.email,
            sharedAt: new Date().toISOString(),
          },
          ...current,
        ]
      })
      setSelectedUser(null)
      setQuery("")
    } catch (err) {
      const apiError = err as APIError
      setError(apiError.description)
    } finally {
      setIsSharing(false)
    }
  }

  const handleUnshare = async (share: FileShareResponse) => {
    if (!file) {
      return
    }

    setRemovingUserIds((current) => new Set(current).add(share.userId))
    setSharesError(null)

    try {
      await unshareFile(file.fileId, share.userId)
      setShares((current) => current.filter((item) => item.userId !== share.userId))
    } catch (err) {
      const apiError = err as APIError
      setSharesError(apiError.description)
    } finally {
      setRemovingUserIds((current) => {
        const next = new Set(current)
        next.delete(share.userId)
        return next
      })
    }
  }

  useEffect(() => {
    if (!success) {
      return
    }

    const timeout = window.setTimeout(() => {
      setSuccess(null)
    }, 3000)

    return () => window.clearTimeout(timeout)
  }, [success])

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>Manage access</SheetTitle>
          <SheetDescription>Share this file with others or remove access.</SheetDescription>
        </SheetHeader>

        <div className="space-y-6 px-4">
          <div className="space-y-3">
            <div className="text-sm font-medium">People with access</div>
            {sharesError ? (
              <div className="rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-xs text-destructive">
                {sharesError}
              </div>
            ) : null}
            {isSharesLoading ? (
              <div className="space-y-2">
                <Skeleton className="h-16 w-full" />
                <Skeleton className="h-16 w-full" />
              </div>
            ) : null}
            {!isSharesLoading && shares.length === 0 ? (
              <div className="text-xs text-muted-foreground">No one else has access yet.</div>
            ) : null}
            <div className="space-y-2">
              {shares.map((share) => {
                const isRemoving = removingUserIds.has(share.userId)
                return (
                  <div
                    key={share.userId}
                    className="flex items-center justify-between rounded-md border px-3 py-2"
                  >
                    <div>
                      <div className="text-sm font-medium">{share.username}</div>
                      <div className="text-xs text-muted-foreground">{share.email}</div>
                      <div className="text-xs text-muted-foreground">
                        Shared {new Date(share.sharedAt).toLocaleString()}
                      </div>
                    </div>
                    <Button
                      variant="destructive"
                      size="sm"
                      disabled={isRemoving}
                      onClick={() => handleUnshare(share)}
                    >
                      {isRemoving ? "Removing..." : "Remove"}
                    </Button>
                  </div>
                )
              })}
            </div>
          </div>

          <Separator />

          <div className="space-y-3">
            <div className="text-sm font-medium">Share with user</div>
            <Input
              placeholder="Search by username or email"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
            />

            <div aria-live="polite" className="space-y-2">
              {displayError ? <div className="text-xs text-destructive">{displayError}</div> : null}
              {success ? <div className="text-xs text-emerald-600">{success}</div> : null}
            </div>

            <div className="space-y-2">
              {isLoading ? <div className="text-xs text-muted-foreground">Searching...</div> : null}

              {users.map((user) => {
                const isSelected = selectedUser?.userId === user.userId
                const isAlreadyShared = sharedUserIds.has(user.userId)
                return (
                  <button
                    key={user.userId}
                    type="button"
                    onClick={() => {
                      if (!isAlreadyShared) {
                        setSelectedUser(user)
                      }
                    }}
                    disabled={isAlreadyShared}
                    className={`flex w-full items-center justify-between rounded-md border px-3 py-2 text-left text-sm transition ${
                      isSelected
                        ? "border-primary bg-primary/10"
                        : "border-transparent bg-muted/40 hover:bg-muted"
                    } ${isAlreadyShared ? "cursor-not-allowed opacity-60" : ""}`}
                  >
                    <div>
                      <div className="font-medium">{user.username}</div>
                      <div className="text-xs text-muted-foreground">{user.email}</div>
                    </div>
                    {isAlreadyShared ? (
                      <Badge variant="secondary">Already has access</Badge>
                    ) : isSelected ? (
                      <span className="text-xs text-primary">Selected</span>
                    ) : null}
                  </button>
                )
              })}
            </div>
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

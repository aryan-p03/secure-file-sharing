interface FileTableAlertsProps {
  downloadError: string | null
  deleteError: string | null
  restoreError: string | null
  renameError?: string | null
}

export function FileTableAlerts({
  downloadError,
  deleteError,
  restoreError,
  renameError,
}: FileTableAlertsProps) {
  if (!downloadError && !deleteError && !restoreError && !renameError) {
    return null
  }

  return (
    <div className="border-b bg-destructive/5" role="status">
      {renameError ? (
        <div className="px-4 py-3 text-xs font-medium text-destructive">{renameError}</div>
      ) : null}
      {downloadError ? (
        <div className="px-4 py-3 text-xs font-medium text-destructive">{downloadError}</div>
      ) : null}
      {deleteError ? (
        <div className="px-4 py-3 text-xs font-medium text-destructive">{deleteError}</div>
      ) : null}
      {restoreError ? (
        <div className="px-4 py-3 text-xs font-medium text-destructive">{restoreError}</div>
      ) : null}
    </div>
  )
}

interface FileTableAlertsProps {
  downloadError: string | null
  deleteError: string | null
  restoreError: string | null
}

export function FileTableAlerts({
  downloadError,
  deleteError,
  restoreError,
}: FileTableAlertsProps) {
  if (!downloadError && !deleteError && !restoreError) {
    return null
  }

  return (
    <div className="border-b">
      {downloadError ? (
        <div className="px-4 py-3 text-xs text-destructive">{downloadError}</div>
      ) : null}
      {deleteError ? <div className="px-4 py-3 text-xs text-destructive">{deleteError}</div> : null}
      {restoreError ? (
        <div className="px-4 py-3 text-xs text-destructive">{restoreError}</div>
      ) : null}
    </div>
  )
}

export function formatBytes(bytes: number) {
  if (!bytes) {
    return "-"
  }

  const units = ["B", "KB", "MB", "GB", "TB"]
  let size = bytes
  let unitIndex = 0

  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024
    unitIndex += 1
  }

  const precision = size < 10 && unitIndex > 0 ? 1 : 0
  return `${size.toFixed(precision)} ${units[unitIndex]}`
}

const formatter = new Intl.DateTimeFormat("en-GB", {
  day: "2-digit",
  month: "short",
  year: "numeric",
})

export function formatDate(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return "-"
  }
  return formatter.format(date)
}

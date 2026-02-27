const supportedPreviewExtensions = ["txt", "csv", "png", "jpg", "jpeg"] as const

const supportedPreviewLabels = supportedPreviewExtensions.map((ext) => `.${ext}`)

type PreviewExtension = (typeof supportedPreviewExtensions)[number]

const isPreviewExtension = (value: string): value is PreviewExtension =>
  supportedPreviewExtensions.includes(value as PreviewExtension)

export { supportedPreviewExtensions, supportedPreviewLabels, isPreviewExtension }
export type { PreviewExtension }

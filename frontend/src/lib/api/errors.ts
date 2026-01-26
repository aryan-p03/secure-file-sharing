import { isAxiosError } from "axios"

export type APIErrorCode =
  | "bad_request"
  | "unauthorized"
  | "forbidden"
  | "not_found"
  | "conflict"
  | "request_entity_too_large"
  | "unprocessable_entity"
  | "internal_error"

export type APIErrorSourceType = "field" | "parameter" | "header"

export interface APIErrorSource {
  type: APIErrorSourceType
  name: string
}

export interface APIError {
  code: APIErrorCode
  description: string
  source?: APIErrorSource
}

// toAPIError converts an unknown error into an APIError
export function toAPIError(err: unknown): APIError {
  if (isAxiosError(err)) {
    const status = err.response?.status
    const data = err.response?.data

    if (status && status < 500 && data) {
      return data as APIError
    }
  }

  // Fallback for unexpected errors
  return {
    code: "internal_error",
    description: "Something went wrong. Please try again.",
  } as APIError
}

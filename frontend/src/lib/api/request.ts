import type { AxiosRequestConfig } from "axios"
import { apiClient } from "@/lib/api/client"
import { toAPIError } from "@/lib/api/errors"

// request makes an API request using the given AxiosRequestConfig
export async function request<T>(config: AxiosRequestConfig): Promise<T> {
  try {
    const response = await apiClient.request<T>(config)
    return response.data
  } catch (err: unknown) {
    throw toAPIError(err)
  }
}

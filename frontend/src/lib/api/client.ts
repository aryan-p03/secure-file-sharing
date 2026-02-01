import axios, { AxiosError, type AxiosRequestConfig } from "axios"
import { refreshAccessToken } from "@/features/auth/api/auth.api"

interface RetryAxiosRequestConfig extends AxiosRequestConfig {
  _retry?: boolean
}

export const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_URL ?? "/api/v1",
  withCredentials: true,
})

const NO_RETRY_PATHS = new Set(["/auth/refresh", "/auth/login", "/auth/logout"])

let isRefreshing = false
let refreshQueue: Array<() => void> = []

// Response interceptor to handle 401 errors and token refresh
apiClient.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const originalRequest = error.config as RetryAxiosRequestConfig | undefined

    if (!originalRequest || originalRequest._retry) {
      return Promise.reject(error)
    }

    const requestPath = originalRequest?.url?.split("?")[0].split("#")[0] || ""
    if (NO_RETRY_PATHS.has(requestPath)) {
      return Promise.reject(error)
    }

    if (error.response?.status === 401) {
      // Mark the request as retried
      originalRequest._retry = true

      // If a refresh is already in progress, queue the request
      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          refreshQueue.push(() => {
            apiClient(originalRequest).then(resolve).catch(reject)
          })
        })
      }

      isRefreshing = true

      try {
        await refreshAccessToken()

        // Retry all queued requests
        refreshQueue.forEach((cb) => cb())
        refreshQueue = []

        // Retry the original request
        return apiClient(originalRequest)
      } catch {
        refreshQueue = []
        return Promise.reject(error)
      } finally {
        isRefreshing = false
      }
    }

    return Promise.reject(error)
  }
)

import type { AxiosRequestConfig } from "axios"
import { request } from "@/lib/api/request"

export function get<T>(url: string, config?: AxiosRequestConfig) {
  return request<T>({ ...config, method: "GET", url })
}

export function post<T, B = unknown>(url: string, body?: B, config?: AxiosRequestConfig) {
  return request<T>({
    ...config,
    method: "POST",
    url,
    data: body,
  })
}

export function put<T, B = unknown>(url: string, body?: B, config?: AxiosRequestConfig) {
  return request<T>({
    ...config,
    method: "PUT",
    url,
    data: body,
  })
}

export function del<T>(url: string, config?: AxiosRequestConfig) {
  return request<T>({
    ...config,
    method: "DELETE",
    url,
  })
}

import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 操作日志列表项
export interface OperationLogListItem {
  id: number
  userId: number
  username: string
  operationType: string
  operationContent: string
  ipAddress: string
  requestUrl: string
  requestMethod: string
  responseCode: number
  duration: number
  createdAt: string
}

// 操作日志详情
export interface OperationLogDetail {
  id: number
  userId: number
  username: string
  operationType: string
  operationContent: string
  ipAddress: string
  userAgent: string
  requestUrl: string
  requestMethod: string
  requestParams: string
  responseCode: number
  duration: number
  createdAt: string
}

// 操作类型选项
export interface OperationTypeOption {
  value: string
  label: string
}

// 操作日志查询参数
export interface OperationLogQueryParams extends PageParams {
  userId?: number
  username?: string
  operationType?: string
  startTime?: string
  endTime?: string
}

// 获取操作日志列表
export function getOperationLogList(params: OperationLogQueryParams) {
  return request.get<PageResult<OperationLogListItem>>('/operation-logs', { params })
}

// 获取操作日志详情
export function getOperationLogDetail(id: number) {
  return request.get<OperationLogDetail>(`/operation-logs/${id}`)
}

// 获取操作类型列表
export function getOperationTypes() {
  return request.get<OperationTypeOption[]>('/operation-logs/types')
}

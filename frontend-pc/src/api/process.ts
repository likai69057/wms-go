import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 工序列表项
export interface ProcessListItem {
  id: number
  code: string
  name: string
  processType: string
  standardTime: number
  standardCost: number
  status: string
  createdAt: string
}

// 工序详情
export interface ProcessDetail {
  id: number
  code: string
  name: string
  processType: string
  description: string
  standardTime: number
  standardCost: number
  setupTime: number
  minBatchSize: number
  maxBatchSize: number
  qualityCheckRequired: boolean
  status: string
  remark: string
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

// 工序查询参数
export interface ProcessQueryParams extends PageParams {
  code?: string
  name?: string
  processType?: string
  status?: string
}

// 创建工序参数
export interface CreateProcessParams {
  code: string
  name: string
  processType: string
  description?: string
  standardTime?: number
  standardCost?: number
  setupTime?: number
  minBatchSize?: number
  maxBatchSize?: number
  qualityCheckRequired?: boolean
  status?: string
  remark?: string
}

// 工序选项
export interface ProcessOption {
  id: number
  code: string
  name: string
  processType: string
  standardTime: number
}

// 获取工序列表
export function getProcessList(params: ProcessQueryParams) {
  return request.get<PageResult<ProcessListItem>>('/processes', { params })
}

// 获取工序详情
export function getProcessDetail(id: number) {
  return request.get<ProcessDetail>(`/processes/${id}`)
}

// 创建工序
export function createProcess(data: CreateProcessParams) {
  return request.post<{ id: number; code: string }>('/processes', data)
}

// 更新工序
export function updateProcess(id: number, data: CreateProcessParams) {
  return request.put(`/processes/${id}`, data)
}

// 删除工序
export function deleteProcess(id: number) {
  return request.delete(`/processes/${id}`)
}

// 获取工序选项
export function getProcessOptions(processType?: string) {
  return request.get<ProcessOption[]>('/processes/options', { params: { processType } })
}

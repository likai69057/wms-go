import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 仓库列表项
export interface WarehouseListItem {
  id: number
  code: string
  name: string
  address: string | null
  manager: string | null
  status: 0 | 1
  createdAt: string
  createdBy: string
  updatedBy: string
  updatedAt: string
}

// 仓库详情
export interface WarehouseDetail {
  id: number
  code: string
  name: string
  address: string | null
  manager: string | null
  status: 0 | 1
  createdBy: number
  createdAt: string
  updatedBy: number
  updatedAt: string
}

// 仓库选项（下拉列表用）
export interface WarehouseOption {
  id: number
  code: string
  name: string
}

// 仓库查询参数
export interface WarehouseQueryParams extends PageParams {
  code?: string
  name?: string
  status?: 0 | 1
}

// 创建仓库参数
export interface CreateWarehouseParams {
  code: string
  name: string
  address?: string | null
  manager?: string | null
}

// 更新仓库参数
export interface UpdateWarehouseParams {
  code: string
  name: string
  address?: string | null
  manager?: string | null
}

// 获取仓库列表
export function getWarehouseList(params: WarehouseQueryParams) {
  return request.get<PageResult<WarehouseListItem>>('/warehouses', { params })
}

// 获取仓库详情
export function getWarehouseDetail(id: number) {
  return request.get<WarehouseDetail>(`/warehouses/${id}`)
}

// 创建仓库
export function createWarehouse(data: CreateWarehouseParams) {
  return request.post<{ id: number; code: string }>('/warehouses', data)
}

// 更新仓库
export function updateWarehouse(id: number, data: UpdateWarehouseParams) {
  return request.put(`/warehouses/${id}`, data)
}

// 删除仓库
export function deleteWarehouse(id: number) {
  return request.delete(`/warehouses/${id}`)
}

// 更新仓库状态
export function updateWarehouseStatus(id: number, status: 0 | 1) {
  return request.put(`/warehouses/${id}/status`, { status })
}

// 获取仓库选项（下拉列表用）
export function getWarehouseOptions() {
  return request.get<WarehouseOption[]>('/warehouses/options')
}

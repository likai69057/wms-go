import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 库位列表项
export interface LocationListItem {
  id: number
  warehouseId: number
  warehouseName: string
  code: string
  zone: string
  row: string
  shelf: string
  level: string
  barcode: string
  status: 0 | 1
  createdAt: string
  createdBy: string
  updatedBy: string
  updatedAt: string
}

// 库位详情
export interface LocationDetail {
  id: number
  warehouseId: number
  warehouseName: string
  code: string
  zone: string
  row: string
  shelf: string
  level: string
  barcode: string
  status: 0 | 1
  createdBy: number
  createdAt: string
  updatedBy: number
  updatedAt: string
}

// 库位选项（下拉列表用）
export interface LocationOption {
  id: number
  code: string
}

// 库位条码数据（打印用）
export interface LocationBarcode {
  id: number
  code: string
  barcode: string
  warehouseName: string
  zone: string
  row: string
  shelf: string
  level: string
}

// 库位查询参数
export interface LocationQueryParams extends PageParams {
  warehouseId?: number
  code?: string
  zone?: string
  status?: 0 | 1
}

// 创建库位参数
export interface CreateLocationParams {
  warehouseId: number
  zone: string
  row: string
  shelf: string
  level: string
}

// 更新库位参数
export interface UpdateLocationParams {
  warehouseId: number
  zone: string
  row: string
  shelf: string
  level: string
}

// 批量创建库位参数
export interface BatchCreateLocationParams {
  warehouseId: number
  zone: string
  rowStart: number
  rowEnd: number
  shelfStart: number
  shelfEnd: number
  levelStart: number
  levelEnd: number
}

// 获取库位列表
export function getLocationList(params: LocationQueryParams) {
  return request.get<PageResult<LocationListItem>>('/locations', { params })
}

// 获取库位详情
export function getLocationDetail(id: number) {
  return request.get<LocationDetail>(`/locations/${id}`)
}

// 创建库位
export function createLocation(data: CreateLocationParams) {
  return request.post<{ id: number; code: string; barcode: string }>('/locations', data)
}

// 更新库位
export function updateLocation(id: number, data: UpdateLocationParams) {
  return request.put(`/locations/${id}`, data)
}

// 删除库位
export function deleteLocation(id: number) {
  return request.delete(`/locations/${id}`)
}

// 更新库位状态
export function updateLocationStatus(id: number, status: 0 | 1) {
  return request.put(`/locations/${id}/status`, { status })
}

// 获取库位选项（下拉列表用）
export function getLocationOptions(warehouseId: number) {
  return request.get<LocationOption[]>('/locations/options', { params: { warehouseId } })
}

// 获取仓库区域列表
export function getLocationZones(warehouseId: number) {
  return request.get<string[]>('/locations/zones', { params: { warehouseId } })
}

// 批量创建库位
export function batchCreateLocations(data: BatchCreateLocationParams) {
  return request.post<{ count: number }>('/locations/batch', data)
}

// 获取库位条码数据（打印用）
export function getLocationBarcodes(ids: number[]) {
  return request.post<LocationBarcode[]>('/locations/barcodes', { ids })
}

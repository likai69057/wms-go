import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 字典类型列表项
export interface DictionaryTypeListItem {
  id: number
  code: string
  name: string
  description: string
  itemCount: number
  createdAt: string
}

// 字典类型详情
export interface DictionaryType {
  id: number
  code: string
  name: string
  description: string
  itemCount?: number
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

// 字典项
export interface DictionaryItem {
  id: number
  typeId: number
  typeCode: string
  code: string
  name: string
  sortOrder: number
  status: 'enabled' | 'disabled'
  remark: string
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

// 字典选项（用于下拉框）
export interface DictionaryOption {
  value: string  // item code
  label: string  // item name
}

// 字典类型查询参数
export interface DictionaryTypeQueryParams extends PageParams {
  code?: string
  name?: string
}

// 创建字典类型参数
export interface CreateDictionaryTypeParams {
  code: string
  name: string
  description?: string
}

// 更新字典类型参数
export interface UpdateDictionaryTypeParams {
  name: string
  description?: string
}

// 创建字典项参数
export interface CreateDictionaryItemParams {
  typeId: number
  typeCode: string
  code: string
  name: string
  sortOrder?: number
  status?: 'enabled' | 'disabled'
  remark?: string
}

// 更新字典项参数
export interface UpdateDictionaryItemParams {
  code?: string
  name?: string
  sortOrder?: number
  status?: 'enabled' | 'disabled'
  remark?: string
}

// ==================== 字典类型 API ====================

// 获取字典类型列表
export function getDictionaryTypes(params?: DictionaryTypeQueryParams) {
  return request.get<PageResult<DictionaryTypeListItem>>('/dictionaries/types', { params })
}

// 获取字典类型详情
export function getDictionaryTypeDetail(id: number) {
  return request.get<DictionaryType>(`/dictionaries/types/${id}`)
}

// 创建字典类型
export function createDictionaryType(data: CreateDictionaryTypeParams) {
  return request.post<{ id: number; code: string }>('/dictionaries/types', data)
}

// 更新字典类型
export function updateDictionaryType(id: number, data: UpdateDictionaryTypeParams) {
  return request.put(`/dictionaries/types/${id}`, data)
}

// 删除字典类型
export function deleteDictionaryType(id: number) {
  return request.delete(`/dictionaries/types/${id}`)
}

// ==================== 字典项 API ====================

// 获取字典项列表（按类型编码）
export function getDictionaryItems(typeCode: string) {
  return request.get<DictionaryItem[]>('/dictionaries/items', { params: { typeCode } })
}

// 获取字典项详情
export function getDictionaryItemDetail(id: number) {
  return request.get<DictionaryItem>(`/dictionaries/items/${id}`)
}

// 创建字典项
export function createDictionaryItem(data: CreateDictionaryItemParams) {
  return request.post<{ id: number; code: string }>('/dictionaries/items', data)
}

// 更新字典项
export function updateDictionaryItem(id: number, data: UpdateDictionaryItemParams) {
  return request.put(`/dictionaries/items/${id}`, data)
}

// 删除字典项
export function deleteDictionaryItem(id: number) {
  return request.delete(`/dictionaries/items/${id}`)
}

// ==================== 字典选项 API ====================

// 获取字典选项（用于下拉框）
// 只返回启用状态的字典项，按排序序号升序排列
export function getDictionaryOptions(typeCode: string) {
  return request.get<DictionaryOption[]>(`/dictionaries/options/${typeCode}`)
}

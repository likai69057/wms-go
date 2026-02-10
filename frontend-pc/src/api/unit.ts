import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 计量单位列表项
export interface UnitListItem {
  id: number
  code: string
  name: string
  unitType: string
  isBase: boolean
  createdAt: string
}

// 计量单位详情
export interface UnitDetail {
  id: number
  code: string
  name: string
  unitType: string
  isBase: boolean
  remark: string
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

// 计量单位查询参数
export interface UnitQueryParams extends PageParams {
  code?: string
  name?: string
  unitType?: string
}

// 创建计量单位参数
export interface CreateUnitParams {
  code: string
  name: string
  unitType: string
  isBase?: boolean
  remark?: string
}

// 单位换算
export interface UnitConversion {
  id: number
  fromUnitId: number
  fromUnitName: string
  toUnitId: number
  toUnitName: string
  conversionRate: number
}

// 创建单位换算参数
export interface CreateUnitConversionParams {
  fromUnitId: number
  toUnitId: number
  conversionRate: number
}

// 换算请求参数
export interface ConvertParams {
  fromUnitId: number
  toUnitId: number
  value: number
}

// 获取计量单位列表
export function getUnitList(params: UnitQueryParams) {
  return request.get<PageResult<UnitListItem>>('/units', { params })
}

// 获取计量单位详情
export function getUnitDetail(id: number) {
  return request.get<UnitDetail>(`/units/${id}`)
}

// 创建计量单位
export function createUnit(data: CreateUnitParams) {
  return request.post<{ id: number; code: string }>('/units', data)
}

// 更新计量单位
export function updateUnit(id: number, data: CreateUnitParams) {
  return request.put(`/units/${id}`, data)
}

// 删除计量单位
export function deleteUnit(id: number) {
  return request.delete(`/units/${id}`)
}

// 获取单位换算列表
export function getUnitConversions() {
  return request.get<UnitConversion[]>('/units/conversions')
}

// 创建单位换算
export function createUnitConversion(data: CreateUnitConversionParams) {
  return request.post('/units/conversions', data)
}

// 执行单位换算
export function convertUnit(data: ConvertParams) {
  return request.post<{ result: number }>('/units/convert', data)
}

// 单位选项（用于下拉选择）
export interface UnitOption {
  id: number
  name: string
  code: string
}

// 获取单位选项列表（不分页，用于下拉选择）
export function getUnitOptions() {
  return request.get<UnitOption[]>('/units/options')
}

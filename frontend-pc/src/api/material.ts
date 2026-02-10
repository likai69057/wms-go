import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 物料列表项
export interface MaterialListItem {
  id: number
  code: string
  name: string
  categoryId: number
  categoryName: string
  categoryType: string
  specification: string
  baseUnit: string
  status: string
  createdAt: string
}

// 物料详情
export interface MaterialDetail {
  id: number
  code: string
  name: string
  categoryId: number
  categoryName: string
  categoryType: string
  specification: string
  baseUnit: string
  purchaseUnit: string
  purchaseConversion: number
  safetyStock: number
  minOrderQty: number
  leadTime: number
  defaultSupplierId: number
  defaultSupplierName: string
  status: string
  remark: string
  // 纸张特有字段
  paperTypeId: number | null
  paperGrammage: number
  paperWidth: number
  paperLength: number
  paperType: string
  // 油墨特有字段
  inkColor: string
  inkType: string
  // 辅料特有字段
  auxiliaryType: string
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

// 物料查询参数
export interface MaterialQueryParams extends PageParams {
  code?: string
  name?: string
  categoryId?: number
  status?: string
}

// 创建物料参数
export interface CreateMaterialParams {
  code: string
  name: string
  categoryId?: number
  specification?: string
  baseUnit: string
  purchaseUnit?: string
  purchaseConversion?: number
  safetyStock?: number
  minOrderQty?: number
  leadTime?: number
  defaultSupplierId?: number
  status?: string
  remark?: string
  // 纸张特有字段
  paperTypeId?: number
  paperGrammage?: number
  paperWidth?: number
  paperLength?: number
  paperType?: string
  // 油墨特有字段
  inkColor?: string
  inkType?: string
  // 辅料特有字段
  auxiliaryType?: string
}

// 物料分类
export interface MaterialCategory {
  id: number
  name: string
  parentId: number
  materialType: string
}

// 物料选项
export interface MaterialOption {
  id: number
  code: string
  name: string
  materialType: string
  baseUnit: string
}

// 获取物料列表
export function getMaterialList(params: MaterialQueryParams) {
  return request.get<PageResult<MaterialListItem>>('/materials', { params })
}

// 获取物料详情
export function getMaterialDetail(id: number) {
  return request.get<MaterialDetail>(`/materials/${id}`)
}

// 创建物料
export function createMaterial(data: CreateMaterialParams) {
  return request.post<{ id: number; code: string }>('/materials', data)
}

// 更新物料
export function updateMaterial(id: number, data: CreateMaterialParams) {
  return request.put(`/materials/${id}`, data)
}

// 删除物料
export function deleteMaterial(id: number) {
  return request.delete(`/materials/${id}`)
}

// 获取物料选项
export function getMaterialOptions(materialType?: string) {
  return request.get<MaterialOption[]>('/materials/options', { params: { materialType } })
}

// 获取物料分类
export function getMaterialCategories() {
  return request.get<MaterialCategory[]>('/materials/categories')
}

// 计算纸张每令重量
export function calculatePaperReamWeight(data: { grammage: number; width: number; length: number }) {
  return request.post<{ reamWeight: number }>('/materials/calculate-ream-weight', data)
}

import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// ==================== Type Definitions ====================

/**
 * 纸质状态
 */
export type PaperTypeStatus = 'enabled' | 'disabled'

/**
 * 纸张类型
 */
export type PaperKind = 'coated' | 'whiteboard' | 'kraft' | 'corrugated' | 'offset' | 'newsprint' | 'other'

/**
 * 纸质实体
 */
export interface PaperType {
  id: number
  code: string
  name: string
  categoryId: number
  categoryName: string
  paperKind: PaperKind
  grammage: number
  brand: string
  origin: string
  status: PaperTypeStatus
  remark: string
  createdBy: string
  createdAt: string
  updatedAt: string
}

/**
 * 纸质下拉选项
 */
export interface PaperTypeOption {
  id: number
  code: string
  name: string
  paperKind: PaperKind
  grammage: number
  brand: string
}

/**
 * 纸质查询参数
 */
export interface PaperTypeQueryParams extends PageParams {
  /** 名称模糊搜索 */
  name?: string
  /** 所属类别ID */
  categoryId?: number
  /** 状态筛选 */
  status?: PaperTypeStatus
  /** 品牌筛选 */
  brand?: string
}

/**
 * 创建纸质请求参数
 */
export interface CreatePaperTypeParams {
  /** 纸质名称 */
  name: string
  /** 所属类别ID */
  categoryId: number
  /** 纸张类型 */
  paperKind: PaperKind
  /** 克重(g/m²) */
  grammage: number
  /** 品牌 */
  brand?: string
  /** 产地 */
  origin?: string
  /** 备注 */
  remark?: string
}

/**
 * 更新纸质请求参数
 */
export interface UpdatePaperTypeParams {
  /** 纸质名称 */
  name: string
  /** 所属类别ID */
  categoryId: number
  /** 纸张类型 */
  paperKind: PaperKind
  /** 克重(g/m²) */
  grammage: number
  /** 品牌 */
  brand?: string
  /** 产地 */
  origin?: string
  /** 状态 */
  status?: PaperTypeStatus
  /** 备注 */
  remark?: string
}

// ==================== API Functions ====================

/**
 * 获取纸质列表
 */
export function getPaperTypeList(params: PaperTypeQueryParams) {
  return request.get<PageResult<PaperType>>('/paper-types', { params })
}

/**
 * 获取纸质详情
 */
export function getPaperTypeDetail(id: number) {
  return request.get<PaperType>(`/paper-types/${id}`)
}

/**
 * 创建纸质
 */
export function createPaperType(data: CreatePaperTypeParams) {
  return request.post<{ id: number; code: string }>('/paper-types', data)
}

/**
 * 更新纸质
 */
export function updatePaperType(id: number, data: UpdatePaperTypeParams) {
  return request.put<void>(`/paper-types/${id}`, data)
}

/**
 * 删除纸质
 */
export function deletePaperType(id: number) {
  return request.delete<void>(`/paper-types/${id}`)
}

/**
 * 获取纸质选项（下拉框，仅启用状态）
 * @param categoryId 可选，按分类ID过滤
 */
export function getPaperTypeOptions(categoryId?: number) {
  return request.get<PaperTypeOption[]>('/paper-types/options', { 
    params: categoryId ? { categoryId } : undefined 
  })
}

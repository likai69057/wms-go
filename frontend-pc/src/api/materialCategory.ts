import { request } from '@/utils/request'

// ==================== Type Definitions ====================

/**
 * 计价方式
 */
export type PricingMethod = 'by_quantity' | 'by_weight' | 'by_area'

/**
 * 类别状态
 */
export type CategoryStatus = 'enabled' | 'disabled'

/**
 * 类别类型
 */
export type CategoryType = 'paper' | 'ink' | 'auxiliary' | 'packaging' | 'other'

/**
 * 类别专属配置
 */
export interface CategoryConfig {
  /** 物料编码前缀 (e.g., YZ- for raw paper, FC- for auxiliary materials) */
  materialCodePrefix: string
  /** 计价方式 */
  pricingMethod: PricingMethod
  /** 是否启用库存预警 */
  enableStockWarning: boolean
  /** 扩展配置 */
  extendedConfig: Record<string, any>
}

/**
 * 类别树节点
 */
export interface CategoryTreeNode {
  id: number
  code: string
  name: string
  categoryType: CategoryType | ''
  parentId: number | null
  level: number
  path: string
  sortOrder: number
  status: CategoryStatus
  remark: string
  config: CategoryConfig | null
  children: CategoryTreeNode[]
}

/**
 * 类别下拉选项
 */
export interface CategoryOption {
  id: number
  code: string
  name: string
  categoryType: CategoryType | ''
  /** 完整路径名称，如 "原纸 / 白板纸 / 300g白板纸" */
  fullPath: string
}

/**
 * 创建类别请求参数
 */
export interface CreateCategoryRequest {
  /** 类别名称 */
  name: string
  /** 类别类型 */
  categoryType?: CategoryType
  /** 父级类别ID (null 表示根类别) */
  parentId?: number | null
  /** 备注 */
  remark?: string
  /** 类别专属配置 */
  config?: CategoryConfig | null
}

/**
 * 更新类别请求参数
 */
export interface UpdateCategoryRequest {
  /** 类别名称 */
  name: string
  /** 类别类型 */
  categoryType?: CategoryType | ''
  /** 父级类别ID (null 表示根类别) */
  parentId?: number | null
  /** 排序序号 */
  sortOrder?: number
  /** 状态 */
  status?: CategoryStatus
  /** 备注 */
  remark?: string
  /** 类别专属配置 */
  config?: CategoryConfig | null
}

/**
 * 移动类别请求参数
 */
export interface MoveCategoryRequest {
  /** 目标父节点ID (null 表示移动到根级) */
  targetParentId: number | null
  /** 目标位置索引 */
  targetIndex: number
}

/**
 * 切换状态请求参数
 */
export interface ToggleStatusRequest {
  status: CategoryStatus
}

// ==================== API Functions ====================

/**
 * 获取完整类别树形结构
 * @param keyword 搜索关键词 (可选，匹配编码或名称)
 * @returns 类别树节点数组
 * @description GET /api/material-categories/tree
 * @validates Requirements 9.1
 */
export function getCategoryTree(keyword?: string) {
  return request.get<CategoryTreeNode[]>('/material-categories/tree', {
    params: keyword ? { keyword } : undefined
  })
}

/**
 * 获取指定类别的直接子节点
 * @param id 父类别ID
 * @returns 子类别数组
 * @description GET /api/material-categories/:id/children
 * @validates Requirements 9.2
 */
export function getCategoryChildren(id: number) {
  return request.get<CategoryTreeNode[]>(`/material-categories/${id}/children`)
}

/**
 * 获取单个类别详情
 * @param id 类别ID
 * @returns 类别详情
 * @description GET /api/material-categories/:id
 */
export function getCategory(id: number) {
  return request.get<CategoryTreeNode>(`/material-categories/${id}`)
}

/**
 * 创建新类别
 * @param data 创建类别请求参数
 * @returns 创建的类别
 * @description POST /api/material-categories
 * @validates Requirements 9.3
 */
export function createCategory(data: CreateCategoryRequest) {
  return request.post<CategoryTreeNode>('/material-categories', data)
}

/**
 * 更新类别
 * @param id 类别ID
 * @param data 更新类别请求参数
 * @description PUT /api/material-categories/:id
 * @validates Requirements 9.4
 */
export function updateCategory(id: number, data: UpdateCategoryRequest) {
  return request.put<void>(`/material-categories/${id}`, data)
}

/**
 * 删除类别
 * @param id 类别ID
 * @description DELETE /api/material-categories/:id
 * @validates Requirements 9.5
 */
export function deleteCategory(id: number) {
  return request.delete<void>(`/material-categories/${id}`)
}

/**
 * 移动类别 (拖拽排序)
 * @param id 要移动的类别ID
 * @param data 移动请求参数
 * @description PUT /api/material-categories/:id/move
 * @validates Requirements 9.6
 */
export function moveCategory(id: number, data: MoveCategoryRequest) {
  return request.put<void>(`/material-categories/${id}/move`, data)
}

/**
 * 获取类别下拉选项
 * @param enabledOnly 是否仅返回启用的类别 (默认 true)
 * @returns 类别选项数组
 * @description GET /api/material-categories/options
 * @validates Requirements 9.7
 */
export function getCategoryOptions(enabledOnly: boolean = true) {
  return request.get<CategoryOption[]>('/material-categories/options', {
    params: { enabledOnly }
  })
}

/**
 * 切换类别状态
 * @param id 类别ID
 * @param data 状态请求参数
 * @description PUT /api/material-categories/:id/status
 */
export function toggleCategoryStatus(id: number, data: ToggleStatusRequest) {
  return request.put<void>(`/material-categories/${id}/status`, data)
}

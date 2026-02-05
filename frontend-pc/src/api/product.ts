import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 成品列表项
export interface ProductListItem {
  id: number
  code: string
  categoryId: number | null
  categoryName: string
  name: string
  spec: string
  unit: string
  barcode: string
  version: string
  description: string
  shelfLifeDays: number | null
  warningDays: number | null
  minStock: number | null
  maxStock: number | null
  status: 0 | 1
  createdAt: string
}

// 成品详情
export interface ProductDetail {
  id: number
  code: string
  categoryId: number | null
  categoryName: string
  name: string
  spec: string
  unit: string
  barcode: string
  version: string
  description: string
  shelfLifeDays: number | null
  warningDays: number | null
  minStock: number | null
  maxStock: number | null
  status: 0 | 1
  createdBy: number
  createdAt: string
  updatedBy: number
  updatedAt: string
}

// 成品查询参数
export interface ProductQueryParams extends PageParams {
  code?: string
  name?: string
  status?: 0 | 1
}

// 创建成品参数
export interface CreateProductParams {
  code: string
  categoryId?: number | null
  name: string
  spec?: string
  unit: string
  barcode?: string
  version?: string
  description?: string
  shelfLifeDays?: number | null
  warningDays?: number | null
  minStock?: number | null
  maxStock?: number | null
}

// 更新成品参数
export interface UpdateProductParams {
  code: string
  categoryId?: number | null
  name: string
  spec?: string
  unit: string
  barcode?: string
  version?: string
  description?: string
  shelfLifeDays?: number | null
  warningDays?: number | null
  minStock?: number | null
  maxStock?: number | null
}

// 获取成品列表
export function getProductList(params: ProductQueryParams) {
  return request.get<PageResult<ProductListItem>>('/products', { params })
}

// 获取成品详情
export function getProductDetail(id: number) {
  return request.get<ProductDetail>(`/products/${id}`)
}

// 创建成品
export function createProduct(data: CreateProductParams) {
  return request.post<{ id: number; code: string }>('/products', data)
}

// 更新成品
export function updateProduct(id: number, data: UpdateProductParams) {
  return request.put(`/products/${id}`, data)
}

// 删除成品
export function deleteProduct(id: number) {
  return request.delete(`/products/${id}`)
}

// 更新成品状态
export function updateProductStatus(id: number, status: 0 | 1) {
  return request.put(`/products/${id}/status`, { status })
}

// 导入结果
export interface ImportResult {
  total: number
  success: number
  failed: number
  errors: string[]
}

// 下载导入模板
export function downloadProductTemplate() {
  return request.get('/products/template', {
    responseType: 'blob'
  })
}

// 导出成品
export function exportProducts(ids?: number[]) {
  const params = ids && ids.length > 0 ? { ids: ids.join(',') } : {}
  return request.get('/products/export', {
    params,
    responseType: 'blob'
  })
}

// 导入成品
export function importProducts(file: File) {
  const formData = new FormData()
  formData.append('file', file)
  return request.post<ImportResult>('/products/import', formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    },
    timeout: 300000 // 5分钟超时，支持大量数据导入
  })
}

// 批量修改成品
export function batchUpdateProducts(file: File) {
  const formData = new FormData()
  formData.append('file', file)
  return request.post<ImportResult>('/products/batch-update', formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    },
    timeout: 300000 // 5分钟超时，支持大量数据修改
  })
}


// 获取产品可用库存
export function getProductAvailableStock(productId: number) {
  return request.get<number>('/box-codes/available-stock', { params: { productId } })
}

// 预分配库存信息
export interface PreAllocationStockInfo {
  generalPoolStock: number     // 通用库存池数量（不含预分配）
  itemReservedQty: number      // 该订单明细自己占用的库存数量
  availableStock: number       // 可用库存 = 该订单自己占用的库存
  preAllocatedQuantity: number // 该订单明细已有的预分配入库数量
  needProductionQty: number    // 需要生产数量
}

// 获取预分配标签界面的库存信息
export function getPreAllocationStockInfo(itemId: number) {
  return request.get<PreAllocationStockInfo>('/box-codes/pre-allocation-stock-info', { params: { itemId } })
}

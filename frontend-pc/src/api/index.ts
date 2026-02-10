export * from './auth'
export * from './user'
export * from './role'
export * from './operationLog'
export * from './product'
export * from './warehouse'
export * from './location'
export * from './customer'
export * from './inventory'
export * from './dictionary'
export * from './materialCategory'
export * from './paperType'

import { request } from '@/utils/request'

// 预分配箱码查询参数
export interface PreAllocatedBoxCodeQuery {
  salesOrderId?: number
  salesOrderItemId?: number
  productId?: number
  status?: string
  page?: number
  pageSize?: number
}

// 预分配箱码响应
export interface PreAllocatedBoxCode {
  id: number
  code: string
  productId: number
  productCode: string
  productName: string
  productSpec: string
  batchNo: string
  quantity: number
  productionDate: string
  expiryDate?: string
  status: string
  statusText: string
  salesOrderId: number
  salesOrderNo: string
  salesOrderItemId: number
  customerName: string
  customerPo: string
  createdAt: string
}

// 获取预分配箱码列表
export function getPreAllocatedBoxCodes(params: PreAllocatedBoxCodeQuery) {
  return request.get<{ list: PreAllocatedBoxCode[], total: number }>('/box-codes/pre-allocated', { params })
}

// 最近一批预分配箱码响应
export interface LatestPreAllocatedBatch {
  boxCodes: PreAllocatedBoxCode[]
  salesOrderId: number
  salesOrderNo: string
  customerName: string
  customerPo: string
  productId: number
  productCode: string
  productName: string
  totalQuantity: number
  boxCount: number
  createdAt: string
}

// 获取最近一批预分配箱码
export function getLatestPreAllocatedBatch() {
  return request.get<LatestPreAllocatedBatch | null>('/box-codes/latest-pre-allocated-batch')
}

import { request } from '@/utils/request'
import type { PageParams, PageResult, OrderStatus } from '@/types'

// 销售订单列表项
export interface SalesOrderListItem {
  id: number
  orderNo: string
  customerId: number
  customerName: string
  status: OrderStatus
  statusText: string
  totalAmount: number
  customerPo: string
  remark: string
  orderDate: string
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

// 销售订单明细项
export interface SalesOrderItem {
  id: number
  productId: number
  productCode: string
  productName: string
  productSpec: string
  productUnit: string
  quantity: number
  unitPrice: number
  amount: number
  shippedQuantity: number
  deliveryDate: string
  customerPo: string
  // 库存占用信息
  reservedQuantity: number      // 占用库存数量（从通用库存池占用）
  preAllocatedQuantity: number  // 预分配入库数量（直发区库存）
  availableStock: number        // 实际库存数量（通用库存池）
  pendingProduction: number     // 待生产数量
}

// 销售订单详情
export interface SalesOrderDetail {
  id: number
  orderNo: string
  customerId: number
  customerName: string
  status: OrderStatus
  statusText: string
  totalAmount: number
  customerPo: string
  remark: string
  orderDate: string
  items: SalesOrderItem[]
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

// 销售订单查询参数
export interface SalesOrderQueryParams extends PageParams {
  orderNo?: string
  customerPo?: string
  customerId?: number
  createdBy?: number
  status?: OrderStatus
  startDate?: string
  endDate?: string
}

// 创建订单明细参数
export interface CreateSalesOrderItemParams {
  productId: number
  quantity: number
  unitPrice: number
  deliveryDate?: string
  customerPo?: string
}

// 创建销售订单参数
export interface CreateSalesOrderParams {
  customerId: number
  orderDate: string
  customerPo?: string
  remark?: string
  items: CreateSalesOrderItemParams[]
}

// 更新订单明细参数
export interface UpdateSalesOrderItemParams {
  id?: number
  productId: number
  quantity: number
  unitPrice: number
  deliveryDate?: string
  customerPo?: string
}

// 更新销售订单参数
export interface UpdateSalesOrderParams {
  customerId: number
  orderDate: string
  customerPo?: string
  remark?: string
  items: UpdateSalesOrderItemParams[]
}

// 获取销售订单列表
export function getSalesOrderList(params: SalesOrderQueryParams) {
  return request.get<PageResult<SalesOrderListItem>>('/sales-orders', { params })
}

// 获取销售订单详情
export function getSalesOrderDetail(id: number) {
  return request.get<SalesOrderDetail>(`/sales-orders/${id}`)
}

// 创建销售订单
export function createSalesOrder(data: CreateSalesOrderParams) {
  return request.post<{ id: number; orderNo: string }>('/sales-orders', data)
}

// 更新销售订单
export function updateSalesOrder(id: number, data: UpdateSalesOrderParams) {
  return request.put(`/sales-orders/${id}`, data)
}

// 删除销售订单
export function deleteSalesOrder(id: number) {
  return request.delete(`/sales-orders/${id}`)
}

// 取消销售订单
export function cancelSalesOrder(id: number) {
  return request.post(`/sales-orders/${id}/cancel`)
}

// 下载导入模板
export function downloadSalesOrderTemplate() {
  return request.get('/sales-orders/template', {
    responseType: 'blob'
  }) as unknown as Promise<Blob>
}

// 导入销售订单
export function importSalesOrders(file: File) {
  const formData = new FormData()
  formData.append('file', file)
  return request.post<{
    total: number
    success: number
    failed: number
    errors: string[]
  }>('/sales-orders/import', formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

// 导出销售订单（支持筛选条件）
export function exportSalesOrders(params?: {
  orderNo?: string
  customerPo?: string
  customerId?: number
  status?: string
  startDate?: string
  endDate?: string
}) {
  return request.get('/sales-orders/export', {
    params,
    responseType: 'blob'
  }) as unknown as Promise<Blob>
}

// 按产品编码搜索订单明细（用于预分配标签）
export interface SalesOrderItemSearchResult extends SalesOrderItem {
  salesOrderId: number
  salesOrderNo: string
  customerName: string
  customerPo: string
}

export function searchSalesOrderItemsByProduct(productCode: string) {
  return request.get<SalesOrderItemSearchResult[]>('/sales-orders/items/search', { 
    params: { productCode } 
  })
}

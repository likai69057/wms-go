import { request } from '@/utils/request'

// 库存状态
export type StockStatus = 'sufficient' | 'insufficient' | 'none' | 'picked'

// 分配状态
export type AllocationStatus = 'pending' | 'allocated' | 'partial'

// 待出库池项
export interface PoolItem {
  salesOrderId: number
  salesOrderNo: string
  salesOrderItemId: number
  customerId: number
  customerName: string
  customerPo: string
  productId: number
  productCode: string
  productName: string
  productUnit: string
  orderQuantity: number
  shippedQuantity: number
  pendingQuantity: number
  allocatedQuantity: number
  pickedQuantity: number       // 已拣货数量
  availableQuantity: number
  stockQuantity: number        // 实际库存（物理库存）
  reservedQuantity: number     // 占用库存（为该订单明细占用的数量）
  preAllocatedQty: number      // 预分配入库数量（直发区库存）
  totalReadyQuantity: number   // 总可用数量 = 占用库存 + 预分配入库
  stockStatus: StockStatus
  allocationStatus: AllocationStatus
  outboundOrderNo: string
  outboundOrderId: number
  outboundStatus: string       // 出库单状态
  deliveryDate: string | null
  isUrgent: boolean
}

// 待出库池汇总
export interface PoolSummary {
  totalItems: number
  totalQuantity: number
  sufficientItems: number
  insufficientItems: number
  pendingItems: number
  allocatedItems: number
  partialItems: number
  totalCustomers: number
  totalSalesOrders: number
}

// 待出库池查询参数
export interface PoolQueryParams {
  customerId?: number
  productId?: number
  customerPo?: string
  productCode?: string
  deliveryDateStart?: string
  deliveryDateEnd?: string
  stockStatus?: StockStatus
  allocationStatus?: AllocationStatus | 'all'
  groupBy?: 'customer' | 'deliveryDate' | 'product'
  page?: number
  pageSize?: number
}

// 智能合单项
export interface MergeItem {
  salesOrderItemId: number
  quantity: number
}

// 智能合单请求
export interface MergeRequest {
  items: MergeItem[]
}

// 智能合单验证结果
export interface MergeValidationResult {
  valid: boolean
  errors: string[]
  customerCount: number
  totalQuantity: number
}

// 智能合单结果
export interface MergeResult {
  orders: CreatedOrder[]
  totalOrders: number
  totalItems: number
  totalQuantity: number
}

// 创建的出库单
export interface CreatedOrder {
  orderId: number
  orderNo: string
  customerId: number
  customerName: string
  itemCount: number
  totalQuantity: number
}

// 获取待出库池列表
export function getPoolItems(params: PoolQueryParams) {
  return request.get<{ list: PoolItem[]; total: number }>('/pending-outbound-pool', { params })
}

// 获取待出库池汇总
export function getPoolSummary(params?: PoolQueryParams) {
  return request.get<PoolSummary>('/pending-outbound-pool/summary', { params })
}

// 验证智能合单
export function validateMerge(data: MergeRequest) {
  return request.post<MergeValidationResult>('/outbound-orders/smart-merge/validate', data)
}

// 执行智能合单
export function executeMerge(data: MergeRequest) {
  return request.post<MergeResult>('/outbound-orders/smart-merge', data)
}

import { request } from '@/utils/request'
import type { PageParams } from '@/types'

// ==================== 库存查询相关 ====================

// 库存查询参数
export interface StockQueryParams extends Partial<PageParams> {
  productCode?: string
  productName?: string
  warehouseId?: number
  locationId?: number
  batchNo?: string
  qualityStatus?: string
  status?: string
  isFrozen?: number
  includeZeroStock?: boolean
}

// 库位库存信息
export interface LocationStock {
  locationId: number
  locationCode: string
  quantity: number
}

// 库存汇总项
export interface StockSummaryItem {
  productId: number
  productCode: string
  productName: string
  productSpec: string
  productUnit: string
  totalQty: number
  availableQty: number
  frozenQty: number
  preAllocatedQty: number
  locationDistribution: LocationStock[]
}

// 库存总汇总
export interface StockTotalSummary {
  totalQty: number
  availableQty: number
  frozenQty: number
  preAllocatedQty: number
}

// 库存查询响应
export interface StockQueryResponse {
  list: StockSummaryItem[]
  total: number
  summary: StockTotalSummary
}

// 查询库存
export function queryStock(params: StockQueryParams) {
  return request.get<StockQueryResponse>('/inventory/stock', { params })
}

// ==================== 箱码详情相关 ====================

// 箱码详情
export interface BoxCodeDetail {
  id: number
  code: string
  productId: number
  productCode: string
  productName: string
  productSpec: string
  productUnit: string
  batchNo: string
  quantity: number
  initialQuantity: number
  locationId: number | null
  locationCode: string
  warehouseId: number | null
  warehouseName: string
  productionDate: string
  expiryDate: string | null
  status: string
  statusText: string
  qualityStatus: string
  qualityStatusText: string
  isFrozen: boolean
  isPreAllocated: boolean
  salesOrderId: number | null
  salesOrderNo: string
  parentBoxCode: string
  createdAt: string
  updatedAt: string
}

// 获取箱码详情
export function getBoxCodeDetail(code: string) {
  return request.get<BoxCodeDetail>(`/inventory/box/${encodeURIComponent(code)}`)
}

// ==================== 库位箱码列表相关 ====================

// 库位箱码查询参数
export interface LocationBoxCodesParams extends Partial<PageParams> {
  locationId: number
}

// 库位箱码项
export interface LocationBoxCodeItem {
  id: number
  code: string
  productId: number
  productCode: string
  productName: string
  batchNo: string
  quantity: number
  expiryDate: string | null
  qualityStatus: string
  isFrozen: boolean
}

// 获取库位下的箱码列表
export function getLocationBoxCodes(params: LocationBoxCodesParams) {
  return request.get<{ list: LocationBoxCodeItem[], total: number }>('/inventory/location/box-codes', { params })
}

// 产品箱码列表请求参数
export interface ProductBoxCodesParams {
  productId: number
  page?: number
  pageSize?: number
}

// 产品箱码项
export interface ProductBoxCodeItem {
  id: number
  code: string
  productId: number
  productCode: string
  productName: string
  batchNo: string
  quantity: number
  locationId: number | null
  locationCode: string
  expiryDate: string | null
  qualityStatus: string
  isFrozen: boolean
  status: string
}

// 获取产品的箱码列表
export function getProductBoxCodes(params: ProductBoxCodesParams) {
  return request.get<{ list: ProductBoxCodeItem[], total: number }>('/inventory/product/box-codes', { params })
}

// ==================== 冻结/解冻相关 ====================

// 冻结请求
export interface FreezeRequest {
  boxCodes: string[]
  reason: string
}

// 解冻请求
export interface UnfreezeRequest {
  boxCodes: string[]
  reason?: string
}

// 冻结箱码
export function freezeBoxCodes(data: FreezeRequest) {
  return request.post('/inventory/freeze', data)
}

// 解冻箱码
export function unfreezeBoxCodes(data: UnfreezeRequest) {
  return request.post('/inventory/unfreeze', data)
}

// 冻结记录
export interface FreezeRecord {
  id: number
  boxCode: string
  action: string
  reason: string
  operatorId: number
  operatorName: string
  createdAt: string
}

// 获取冻结历史
export function getFreezeHistory(code: string) {
  return request.get<FreezeRecord[]>(`/inventory/freeze/history/${encodeURIComponent(code)}`)
}

// ==================== 质量状态相关 ====================

// 质量状态修改请求
export interface QualityStatusRequest {
  boxCodes: string[]
  qualityStatus: string
  reason: string
}

// 修改质量状态
export function updateQualityStatus(data: QualityStatusRequest) {
  return request.post('/inventory/quality-status', data)
}

// 质量变更记录
export interface QualityChangeRecord {
  id: number
  boxCode: string
  oldStatus: string
  newStatus: string
  reason: string
  operatorId: number
  operatorName: string
  createdAt: string
}

// 获取质量变更历史
export function getQualityChangeHistory(code: string) {
  return request.get<QualityChangeRecord[]>(`/inventory/quality-status/history/${encodeURIComponent(code)}`)
}

// ==================== 拆箱相关 ====================

// 拆箱请求
export interface SplitRequest {
  boxCode: string
  splitQty: number
}

// 拆箱响应
export interface SplitResponse {
  newBoxCode: string
  newQty: number
  remainingQty: number
}

// 拆箱
export function splitBoxCode(data: SplitRequest) {
  return request.post<SplitResponse>('/inventory/split', data)
}

// ==================== 导出相关 ====================

// 导出库存数据
export function exportStock(params: StockQueryParams) {
  return request.get('/inventory/stock/export', {
    params,
    responseType: 'blob'
  })
}

// ==================== 效期管理相关 ====================

// 效期查询参数
export interface ExpiryQueryParams extends Partial<PageParams> {
  warningDays?: number
  minDays?: number
  maxDays?: number
  productId?: number
  warehouseId?: number
}

// 效期箱码项
export interface ExpiryBoxCodeItem {
  id: number
  code: string
  productId: number
  productCode: string
  productName: string
  productSpec: string
  batchNo: string
  quantity: number
  locationId: number | null
  locationCode: string
  productionDate: string
  expiryDate: string
  daysToExpiry: number
  qualityStatus: string
  isFrozen: boolean
}

// 效期列表响应
export interface ExpiryListResponse {
  list: ExpiryBoxCodeItem[]
  total: number
}

// 获取临期成品列表
export function getExpiryWarning(params: ExpiryQueryParams) {
  return request.get<ExpiryListResponse>('/inventory/expiry/warning', { params })
}

// 获取已过期成品列表
export function getExpiredList(params: ExpiryQueryParams) {
  return request.get<ExpiryListResponse>('/inventory/expiry/expired', { params })
}

// 效期报表导出参数
export interface ExpiryExportParams extends ExpiryQueryParams {
  type: 'warning' | 'expired'
}

// 导出效期报表
export function exportExpiryReport(params: ExpiryExportParams) {
  return request.get('/inventory/expiry/export', {
    params,
    responseType: 'blob'
  })
}


// ==================== 报损管理相关 ====================

// 报损原因常量
export const ScrapReasons = {
  damaged: '破损',
  expired: '过期',
  quality: '质量问题',
  other: '其他'
} as const

export type ScrapReason = keyof typeof ScrapReasons

// 报损单状态常量
export const ScrapOrderStatus = {
  draft: '草稿',
  confirmed: '已确认'
} as const

export type ScrapOrderStatusType = keyof typeof ScrapOrderStatus

// 创建报损单请求
export interface CreateScrapOrderRequest {
  remark?: string
}

// 创建报损单响应
export interface CreateScrapOrderResponse {
  id: number
  orderNo: string
}

// 添加报损明细请求
export interface AddScrapItemRequest {
  boxCode: string
  reason: ScrapReason
  reasonDetail?: string
}

// 报损单查询参数
export interface ScrapOrderQueryParams extends Partial<PageParams> {
  orderNo?: string
  status?: ScrapOrderStatusType
  reason?: ScrapReason
  startDate?: string
  endDate?: string
}

// 报损单列表项
export interface ScrapOrderListItem {
  id: number
  orderNo: string
  status: string
  statusText: string
  totalQty: number
  remark: string
  createdBy: number
  creatorName: string
  confirmedAt: string | null
  createdAt: string
  itemCount: number
  productCodes: string
  productNames: string
}

// 报损单列表响应
export interface ScrapOrderListResponse {
  list: ScrapOrderListItem[]
  total: number
}

// 报损单明细详情
export interface ScrapOrderItemDetail {
  id: number
  boxCode: string
  productId: number
  productCode: string
  productName: string
  batchNo: string
  quantity: number
  reason: string
  reasonText: string
  reasonDetail: string
  locationId: number | null
  locationName: string
}

// 报损单详情响应
export interface ScrapOrderDetailResponse {
  id: number
  orderNo: string
  status: string
  statusText: string
  totalQty: number
  remark: string
  createdBy: number
  creatorName: string
  confirmedAt: string | null
  createdAt: string
  updatedAt: string
  items: ScrapOrderItemDetail[]
}

// 创建报损单
export function createScrapOrder(data: CreateScrapOrderRequest) {
  return request.post<CreateScrapOrderResponse>('/inventory/scrap', data)
}

// 添加报损明细
export function addScrapItem(orderId: number, data: AddScrapItemRequest) {
  return request.post(`/inventory/scrap/${orderId}/item`, data)
}

// 确认报损单
export function confirmScrapOrder(orderId: number) {
  return request.post(`/inventory/scrap/${orderId}/confirm`)
}

// 获取报损单列表
export function listScrapOrders(params: ScrapOrderQueryParams) {
  return request.get<ScrapOrderListResponse>('/inventory/scrap', { params })
}

// 获取报损单详情
export function getScrapOrderDetail(orderId: number) {
  return request.get<ScrapOrderDetailResponse>(`/inventory/scrap/${orderId}`)
}

// 导出报损报表
export function exportScrapReport(params: ScrapOrderQueryParams) {
  return request.get('/inventory/scrap/export', {
    params,
    responseType: 'blob'
  })
}


// ==================== 调拨管理相关 ====================

// 调拨单状态常量
export const TransferOrderStatus = {
  draft: '草稿',
  confirmed: '已确认'
} as const

export type TransferOrderStatusType = keyof typeof TransferOrderStatus

// 创建调拨单请求
export interface CreateTransferOrderRequest {
  sourceLocId: number
  targetLocId: number
  remark?: string
}

// 创建调拨单响应
export interface CreateTransferOrderResponse {
  id: number
  orderNo: string
}

// 添加调拨明细请求
export interface AddTransferItemRequest {
  boxCode: string
}

// 调拨单查询参数
export interface TransferOrderQueryParams extends Partial<PageParams> {
  orderNo?: string
  status?: TransferOrderStatusType
  sourceLocId?: number
  targetLocId?: number
  startDate?: string
  endDate?: string
}

// 调拨单列表项
export interface TransferOrderListItem {
  id: number
  orderNo: string
  status: string
  statusText: string
  sourceLocId: number
  sourceLocName: string
  targetLocId: number
  targetLocName: string
  totalQty: number
  remark: string
  createdBy: number
  creatorName: string
  confirmedAt: string | null
  createdAt: string
  itemCount: number
  productCodes: string
  productNames: string
}

// 调拨单列表响应
export interface TransferOrderListResponse {
  list: TransferOrderListItem[]
  total: number
}

// 调拨单明细详情
export interface TransferOrderItemDetail {
  id: number
  boxCode: string
  productId: number
  productCode: string
  productName: string
  batchNo: string
  quantity: number
}

// 调拨单详情响应
export interface TransferOrderDetailResponse {
  id: number
  orderNo: string
  status: string
  statusText: string
  sourceLocId: number
  sourceLocName: string
  targetLocId: number
  targetLocName: string
  totalQty: number
  remark: string
  createdBy: number
  creatorName: string
  confirmedAt: string | null
  createdAt: string
  updatedAt: string
  items: TransferOrderItemDetail[]
}

// 创建调拨单
export function createTransferOrder(data: CreateTransferOrderRequest) {
  return request.post<CreateTransferOrderResponse>('/inventory/transfer', data)
}

// 添加调拨明细
export function addTransferItem(orderId: number, data: AddTransferItemRequest) {
  return request.post(`/inventory/transfer/${orderId}/item`, data)
}

// 确认调拨单
export function confirmTransferOrder(orderId: number) {
  return request.post(`/inventory/transfer/${orderId}/confirm`)
}

// 获取调拨单列表
export function listTransferOrders(params: TransferOrderQueryParams) {
  return request.get<TransferOrderListResponse>('/inventory/transfer', { params })
}

// 获取调拨单详情
export function getTransferOrderDetail(orderId: number) {
  return request.get<TransferOrderDetailResponse>(`/inventory/transfer/${orderId}`)
}


// ==================== 箱码追溯相关 ====================

// 追溯记录项
export interface TraceItem {
  id: number
  boxCode: string
  action: string
  actionText: string
  fromLocationId: number | null
  fromLocation: string
  toLocationId: number | null
  toLocation: string
  quantityChange: number | null
  quantityBefore: number | null
  quantityAfter: number | null
  relatedOrderNo: string
  operatorId: number | null
  remark: string
  createdAt: string
}

// 按箱码查询追溯响应
export interface TraceByCodeResponse {
  boxCode: string
  productId: number
  productCode: string
  productName: string
  batchNo: string
  traces: TraceItem[]
}

// 批次追溯记录项
export interface BatchTraceItem {
  boxCode: string
  productId: number
  traces: TraceItem[]
}

// 按批次查询追溯响应
export interface TraceByBatchResponse {
  batchNo: string
  productId: number
  productCode: string
  productName: string
  boxCodes: BatchTraceItem[]
  totalTraces: number
}

// 追溯操作类型常量
export const TraceActions = {
  inbound: '入库',
  putaway: '上架',
  transfer: '调拨',
  split: '拆箱',
  quality_change: '质量变更',
  freeze: '冻结',
  unfreeze: '解冻',
  pick: '出库',
  scrap: '报损',
  cancel_pick: '取消拣货'
} as const

export type TraceAction = keyof typeof TraceActions

// 按箱码查询追溯
export function getTraceByCode(code: string) {
  return request.get<TraceByCodeResponse>(`/inventory/trace/${encodeURIComponent(code)}`)
}

// 按批次查询追溯
export function getTraceByBatch(batchNo: string) {
  return request.get<TraceByBatchResponse>(`/inventory/trace/batch/${encodeURIComponent(batchNo)}`)
}

// 导出追溯报告
export function exportTraceReport(code: string) {
  return request.get(`/inventory/trace/${encodeURIComponent(code)}/export`, {
    responseType: 'blob'
  })
}


// ==================== 库存预警相关 ====================

// 库存预警查询参数
export interface StockWarningQueryParams extends Partial<PageParams> {
  warningType?: 'low' | 'high' | 'all'
  productCode?: string
  productName?: string
}

// 库存预警项
export interface StockWarningItem {
  productId: number
  productCode: string
  productName: string
  productSpec: string
  productUnit: string
  currentStock: number
  minStock: number | null
  maxStock: number | null
  warningType: 'low' | 'high'
  shortage: number
  excess: number
}

// 库存预警响应
export interface StockWarningResponse {
  list: StockWarningItem[]
  total: number
}

// 预警统计响应
export interface WarningStatsResponse {
  lowStockCount: number
  highStockCount: number
  totalWarning: number
  expiryWarning: number
  expiredCount: number
  configuredCount: number
  totalProductCount: number
}

// 设置安全库存请求
export interface SetSafetyStockRequest {
  productId: number
  minStock: number | null
  maxStock: number | null
}

// 获取库存预警列表
export function getStockWarning(params: StockWarningQueryParams) {
  return request.get<StockWarningResponse>('/inventory/warning', { params })
}

// 获取预警统计
export function getWarningStats() {
  return request.get<WarningStatsResponse>('/inventory/warning/stats')
}

// 设置安全库存
export function setSafetyStock(data: SetSafetyStockRequest) {
  return request.post('/inventory/warning/safety', data)
}

// 导出预警报表
export function exportWarningReport() {
  return request.get('/inventory/warning/export', {
    responseType: 'blob'
  })
}

import axios from 'axios'
import { get, post } from '@/utils/request'
import { useUserStore } from '@/stores/user'

// 库位信息
export interface LocationInfo {
  locationId: number
  locationCode: string
  warehouseId: number
  warehouseName: string
  zone: string
  row: string
  shelf: string
  level: string
}

// 箱码信息
export interface BoxCodeInfo {
  boxCode: string
  productId: number
  productCode: string
  productName: string
  productSpec: string
  productUnit: string
  quantity: number
  batchNo: string
  productionDate: string
  expiryDate: string | null
  status: string
  qualityStatus: string
  isFrozen: boolean
  locationId: number | null
  locationCode: string
  // Pre-allocation fields
  isPreAllocated: boolean
  salesOrderId: number | null
  salesOrderNo: string
  salesOrderItemId: number | null
  customerName: string
  customerPo: string
}

// 成品信息
export interface ProductInfo {
  id: number
  code: string
  name: string
  spec: string
  unit: string
}

// 上架请求
export interface PutawayRequest {
  locationId: number
  boxCode: string
}

// 上架响应
export interface PutawayResponse {
  boxCode: string
  productCode: string
  productName: string
  productSpec: string
  quantity: number
  batchNo: string
  locationCode: string
  expiryDate: string | null
  qualityStatus: string
  message: string
}

// 库位上架统计
export interface LocationPutawayStats {
  locationId: number
  locationCode: string
  boxCount: number
  totalQuantity: number
}

// 出库单列表项（PDA用）
export interface OutboundOrderListItem {
  id: number
  orderNo: string
  salesOrderId: number | null
  salesOrderNo: string
  customerName: string
  type: string
  typeText: string
  status: string
  statusText: string
  orderDate: string
  totalQuantity: number
  pickedQuantity: number
  progress: string
}

// 推荐箱码
export interface RecommendedBox {
  boxCode: string
  locationId: number
  locationCode: string
  quantity: number
  batchNo: string
  expiryDate: string
  isNearExpiry: boolean
  productionDate: string
}

// 拣货任务
export interface PickTask {
  itemId: number
  productId: number
  productCode: string
  productName: string
  requiredQty: number
  pickedQty: number
  remainingQty: number
  recommendedBoxes: RecommendedBox[]
}

// 拣货请求
export interface PickRequest {
  outboundOrderId: number
  outboundItemId: number
  boxCode: string
  quantity: number
  isFullBox: boolean
}

// 拣货响应
export interface PickResponse {
  boxCode: string
  productCode: string
  productName: string
  pickedQuantity: number
  remainingQty: number
  locationCode: string
  message: string
}

// 撤销拣货请求
export interface CancelPickRequest {
  pickRecordId: number
}

// 撤销拣货响应
export interface CancelPickResponse {
  boxCode: string
  quantity: number
  message: string
}

// 盘点请求
export interface InventoryRequest {
  inventoryOrderId: number
  boxCode: string
  actualQty: number
}

// 调拨请求
export interface TransferRequest {
  transferOrderId: number
  boxCode: string
  targetLocationCode: string
}

// 拆箱请求
export interface SplitRequest {
  boxCode: string
  splitQty: number
}

// 标签数据（用于打印）
export interface BoxCodeLabelData {
  code: string
  productCode: string
  productName: string
  productSpec: string
  productUnit: string
  quantity: number
  batchNo: string
  productionDate: string
  expiryDate: string | null
}

// 拆箱响应
export interface SplitResponse {
  newBoxCode: string
  message: string
  labelData?: BoxCodeLabelData
}

// 异常上报请求
export interface ExceptionRequest {
  type: 'box_code' | 'location'
  boxCode?: string
  locationCode?: string
  description: string
  images?: string[]
}

// 扫码解析结果 (用于通用扫码场景)
export interface ScanResult {
  type: 'location' | 'box_code' | 'product'
  data: LocationInfo | BoxCodeInfo | ProductInfo
}

/**
 * 静默请求 - 不触发全局错误处理
 * 用于 scanParse 等需要尝试多个接口的场景
 */
async function silentPost<T>(url: string, data?: object): Promise<{ code: number; data: T; message: string }> {
  const userStore = useUserStore()
  const response = await axios.post<{ code: number; data: T; message: string }>(`/api${url}`, data, {
    headers: {
      'Content-Type': 'application/json',
      ...(userStore.token ? { Authorization: `Bearer ${userStore.token}` } : {})
    },
    timeout: 30000
  })
  return response.data
}

/**
 * 通用扫码解析 (尝试解析为库位或箱码)
 * 用于需要同时支持库位和箱码扫描的场景
 * 使用静默请求避免在控制台显示预期的 404 错误
 */
export async function scanParse(code: string): Promise<{ data: ScanResult }> {
  // First try to parse as location (silently)
  try {
    const locationRes = await silentPost<LocationInfo>('/pda/scan-location', { barcode: code })
    if (locationRes.code === 200) {
      return {
        data: {
          type: 'location',
          data: locationRes.data
        }
      }
    }
  } catch {
    // Location scan failed, continue to try box code
  }
  
  // Try box code (silently)
  try {
    const boxCodeRes = await silentPost<BoxCodeInfo>('/pda/scan-box-code', { boxCode: code })
    if (boxCodeRes.code === 200) {
      return {
        data: {
          type: 'box_code',
          data: boxCodeRes.data
        }
      }
    }
  } catch {
    // Box code scan also failed
  }
  
  throw new Error('无效的条码')
}

/**
 * 扫描库位条码
 * Requirements: 6.1.1, 6.1.2
 */
export function scanLocation(barcode: string) {
  return post<LocationInfo>('/pda/scan-location', { barcode })
}

/**
 * 扫描箱码
 */
export function scanBoxCode(boxCode: string) {
  return post<BoxCodeInfo>('/pda/scan-box-code', { boxCode })
}

/**
 * 扫码上架
 * Requirements: 6.1.3-6.1.10
 */
export function putaway(data: PutawayRequest) {
  return post<PutawayResponse>('/pda/putaway', data)
}

/**
 * 获取库位上架统计
 * Requirements: 6.1.9
 */
export function getLocationPutawayStats(locationId: number) {
  return get<LocationPutawayStats>('/pda/putaway/stats', { locationId })
}

// 批量上架请求
export interface BatchPutawayRequest {
  locationId: number
  boxCodes: string[]
}

// 批量上架响应
export interface BatchPutawayResponse {
  successCount: number
  totalQuantity: number
  failedBoxCodes?: string[]
  message: string
}

/**
 * 批量扫码上架
 */
export function batchPutaway(data: BatchPutawayRequest) {
  return post<BatchPutawayResponse>('/pda/putaway/batch', data)
}

/**
 * 获取待拣货出库单列表
 */
export function getPendingOutboundOrders() {
  return get<OutboundOrderListItem[]>('/outbound-orders/pending')
}

/**
 * 获取出库单拣货任务（含推荐箱码）
 */
export function getOutboundPickTasks(outboundOrderId: number) {
  return get<PickTask[]>(`/outbound-orders/${outboundOrderId}/pick-tasks`)
}

/**
 * 扫码拣货
 */
export function pick(data: PickRequest) {
  return post<PickResponse>('/pda/outbound/pick', data)
}

/**
 * 撤销拣货
 */
export function cancelPick(data: CancelPickRequest) {
  return post<CancelPickResponse>('/pda/outbound/pick/cancel', data)
}

/**
 * 扫码盘点
 */
export function inventory(data: InventoryRequest) {
  return post('/pda/inventory', data)
}

/**
 * 扫码调拨
 */
export function transfer(data: TransferRequest) {
  return post('/pda/transfer', data)
}

/**
 * 扫码拆箱
 */
export function split(data: SplitRequest) {
  return post<SplitResponse>('/pda/split', data)
}

/**
 * 异常上报
 */
export function reportException(data: ExceptionRequest) {
  return post<{ exceptionNo: string }>('/pda/exception', data)
}

/**
 * 获取箱码详情
 */
export function getBoxCodeDetail(code: string) {
  return get<BoxCodeInfo>(`/box-codes/${code}`)
}

/**
 * 获取箱码追溯记录
 */
export function getBoxCodeTrace(code: string) {
  return get<Array<{
    id: number
    action: string
    fromLocation: string
    toLocation: string
    quantityChange: number
    relatedOrderNo: string
    operatorName: string
    createdAt: string
    remark: string
  }>>(`/box-codes/${code}/trace`)
}

/**
 * 离线数据批量同步
 */
export function syncOfflineData(operations: Array<{
  type: string
  data: Record<string, unknown>
  createdAt: number
}>) {
  return post<{
    success: number
    failed: number
    conflicts: Array<{ index: number; reason: string }>
  }>('/pda/sync', { operations })
}

// 直发出库请求
export interface DirectShipRequest {
  boxCode: string
}

// 直发出库响应
export interface DirectShipResponse {
  boxCode: string
  productCode: string
  productName: string
  productSpec: string
  quantity: number
  batchNo: string
  salesOrderNo: string
  customerName: string
  customerPo: string
  inboundOrderNo: string
  outboundOrderNo: string
  message: string
}

/**
 * 预分配直发出库
 * Requirements: 6.3.5, 6.3.6, 6.3.7, 6.3.8, 6.3.9
 */
export function directShip(data: DirectShipRequest) {
  return post<DirectShipResponse>('/pda/direct-ship', data)
}

// 波次列表项
export interface PickWaveListItem {
  id: number
  waveNo: string
  status: string
  statusText: string
  totalOrders: number
  totalItems: number
  totalQuantity: number
  pickedQuantity: number
  progress: string
  createdBy: string
  createdAt: string
  startedAt: string
  completedAt: string
}

// 波次拣货任务中的订单明细
export interface WavePickOrderItem {
  outboundOrderId: number
  outboundOrderNo: string
  outboundItemId: number
  requiredQty: number
  pickedQty: number
  remainingQty: number
}

// 波次拣货任务
export interface WavePickTask {
  productId: number
  productCode: string
  productName: string
  totalRequiredQty: number
  totalPickedQty: number
  remainingQty: number
  orderItems: WavePickOrderItem[]
  recommendedBoxes: RecommendedBox[]
}

// 波次拣货请求
export interface WavePickRequest {
  waveId: number
  outboundItemId: number
  boxCode: string
  quantity: number
  isFullBox: boolean
}

// 波次拣货响应
export interface WavePickResponse {
  boxCode: string
  productCode: string
  productName: string
  pickedQuantity: number
  remainingQty: number
  locationCode: string
  waveProgress: string
  message: string
}

/**
 * 获取待拣货波次列表
 */
export function getPendingWaves() {
  return get<PickWaveListItem[]>('/pda/pick-waves/pending')
}

/**
 * 获取波次拣货任务
 */
export function getWavePickTasks(waveId: number) {
  return get<WavePickTask[]>(`/pda/pick-waves/${waveId}/pick-tasks`)
}

/**
 * 开始波次拣货
 */
export function startWave(waveId: number) {
  return post<void>(`/pda/pick-waves/${waveId}/start`, {})
}

/**
 * 完成波次拣货
 */
export function completeWave(waveId: number) {
  return post<void>(`/pda/pick-waves/${waveId}/complete`, {})
}

/**
 * 波次扫码拣货
 */
export function wavePick(data: WavePickRequest) {
  return post<WavePickResponse>('/pda/wave/pick', data)
}

// 批量入库请求
export interface BatchInboundRequest {
  boxCodes: string[]
  locationId?: number  // 可选，不传则自动使用直发区库位
}

// 批量入库响应
export interface BatchInboundResponse {
  successCount: number
  failedCount: number
  totalQuantity: number
  failedCodes?: string[]
  message: string
  locationCode: string  // 入库库位编码
}

/**
 * 批量入库（用于预分配标签批量入库到直发区）
 */
export function batchInbound(data: BatchInboundRequest) {
  return post<BatchInboundResponse>('/labels/batch-inbound', data)
}

// ==================== PDA 库存操作 API ====================

// PDA 库存拆箱请求
export interface PDAInventorySplitRequest {
  boxCode: string
  splitQty: number
}

// PDA 库存拆箱响应
export interface PDAInventorySplitResponse {
  newBoxCode: string
  newQty: number
  remainingQty: number
  labelData?: BoxCodeLabelData
}

// PDA 质量状态修改请求
export interface PDAQualityStatusRequest {
  boxCodes: string[]
  qualityStatus: 'good' | 'defective' | 'pending_check'
  reason: string
}

// PDA 冻结请求
export interface PDAFreezeRequest {
  boxCodes: string[]
  reason: string
}

// PDA 解冻请求
export interface PDAUnfreezeRequest {
  boxCodes: string[]
  reason?: string
}

// PDA 报损请求
export interface PDAScrapRequest {
  boxCode: string
  reason: 'damaged' | 'expired' | 'quality' | 'other'
  reasonDetail?: string
  quantity?: number  // 报损数量，为空或等于箱码数量时整箱报损
}

// PDA 报损响应
export interface PDAScrapResponse {
  orderNo: string
  boxCode: string
  productCode: string
  productName: string
  quantity: number
  remainingQty: number      // 剩余数量（部分报损时）
  newBoxCode: string        // 新箱码（部分报损拆箱后）
  isPartialScrap: boolean   // 是否部分报损
  message: string
}

// PDA 调拨请求
export interface PDATransferRequest {
  boxCode: string
  targetLocCode: string
}

// PDA 调拨响应
export interface PDATransferResponse {
  orderNo: string
  boxCode: string
  productCode: string
  productName: string
  quantity: number
  sourceLocName: string
  targetLocName: string
  message: string
}

// 追溯记录
export interface TraceRecord {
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

// 追溯响应
export interface TraceByCodeResponse {
  boxCode: string
  productId: number
  productCode: string
  productName: string
  batchNo: string
  traces: TraceRecord[]
}

/**
 * PDA 获取箱码详情
 */
export function pdaGetBoxCodeDetail(code: string) {
  return get<BoxCodeInfo>(`/pda/inventory/box/${code}`)
}

/**
 * PDA 扫码拆箱
 */
export function pdaInventorySplit(data: PDAInventorySplitRequest) {
  return post<PDAInventorySplitResponse>('/pda/inventory/split', data)
}

/**
 * PDA 修改质量状态
 */
export function pdaUpdateQualityStatus(data: PDAQualityStatusRequest) {
  return post<void>('/pda/inventory/quality-status', data)
}

/**
 * PDA 冻结箱码
 */
export function pdaFreezeBoxCodes(data: PDAFreezeRequest) {
  return post<void>('/pda/inventory/freeze', data)
}

/**
 * PDA 解冻箱码
 */
export function pdaUnfreezeBoxCodes(data: PDAUnfreezeRequest) {
  return post<void>('/pda/inventory/unfreeze', data)
}

/**
 * PDA 扫码报损
 */
export function pdaScrapBoxCode(data: PDAScrapRequest) {
  return post<PDAScrapResponse>('/pda/inventory/scrap', data)
}

/**
 * PDA 扫码调拨
 */
export function pdaTransferBoxCode(data: PDATransferRequest) {
  return post<PDATransferResponse>('/pda/inventory/transfer', data)
}

/**
 * PDA 获取箱码追溯
 */
export function pdaGetTraceByCode(code: string) {
  return get<TraceByCodeResponse>(`/pda/inventory/trace/${code}`)
}

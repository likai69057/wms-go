import { get, post, del } from '@/utils/request'

// 扫码会话
export interface ScanSession {
  sessionId: string
  operatorId: number
  status: 'active' | 'completed' | 'cancelled'
  startedAt: string
  scannedBoxes: ScannedBoxInfo[]
  totalBoxes: number
  totalQuantity: number
}

// 已扫描箱码信息（后端返回格式）
export interface ScannedBoxInfo {
  boxCode: string
  productId: number
  productCode: string
  productName: string
  quantity: number
  locationId: number
  locationCode: string
  batchNo: string
  scannedAt: string
  matchedOrder?: MatchedOrderInfo | null
}

// 匹配的订单信息
export interface MatchedOrderInfo {
  salesOrderId: number
  salesOrderNo: string
  salesOrderItemId: number
  customerId: number
  customerName: string
  customerPo: string
  productId: number
  productCode: string
  productName: string
  pendingQuantity: number
  deliveryDate: string | null
}



// 扫码结果（后端返回格式）
export interface ScanResult {
  success: boolean
  message: string
  scannedBox?: ScannedBoxInfo
  matchedOrder?: MatchedOrderInfo
}

// 生成的出库单（后端返回格式）
export interface GeneratedOrder {
  orderId: number
  orderNo: string
  customerId: number
  customerName: string
  itemCount: number
  totalQuantity: number
}

// 生成结果（后端返回格式）
export interface GenerateResult {
  success: boolean
  message: string
  orders: GeneratedOrder[]
  totalOrders: number
  totalItems: number
  totalQuantity: number
}

// 会话汇总
export interface SessionSummary {
  totalBoxes: number
  totalQuantity: number
  customerCount: number
  productCount: number
}

/**
 * 创建扫码会话
 */
export function createSession() {
  return post<ScanSession>('/pda/scan-sessions', {})
}

/**
 * 获取扫码会话
 */
export function getSession(sessionId: string) {
  return get<ScanSession>(`/pda/scan-sessions/${sessionId}`)
}

/**
 * 关闭扫码会话
 */
export function closeSession(sessionId: string) {
  return del<void>(`/pda/scan-sessions/${sessionId}`)
}

/**
 * 扫描箱码
 */
export function scanBox(sessionId: string, boxCode: string) {
  return post<ScanResult>(`/pda/scan-sessions/${sessionId}/scan`, { boxCode })
}

/**
 * 移除已扫描箱码
 */
export function removeBox(sessionId: string, boxCode: string) {
  return del<void>(`/pda/scan-sessions/${sessionId}/boxes/${boxCode}`)
}

/**
 * 生成出库单
 */
export function generateOrders(sessionId: string) {
  return post<GenerateResult>(`/pda/scan-sessions/${sessionId}/generate`, {})
}

/**
 * 计算会话汇总
 */
export function calculateSummary(boxes: ScannedBoxInfo[]): SessionSummary {
  const customerSet = new Set<number>()
  const productSet = new Set<number>()
  let totalQuantity = 0

  for (const box of boxes) {
    productSet.add(box.productId)
    totalQuantity += box.quantity
    // 从匹配的订单中获取客户ID
    if (box.matchedOrder?.customerId) {
      customerSet.add(box.matchedOrder.customerId)
    }
  }

  return {
    totalBoxes: boxes.length,
    totalQuantity,
    customerCount: customerSet.size,
    productCount: productSet.size
  }
}

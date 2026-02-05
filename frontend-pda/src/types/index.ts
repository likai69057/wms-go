// API 响应类型
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

// 用户信息
export interface UserInfo {
  id: number
  username: string
  name: string
  roles: string[]
}

// 库位信息
export interface LocationInfo {
  id: number
  code: string
  warehouseId: number
  warehouseName: string
  zone: string
  row: string
  shelf: string
  level: string
}

// 箱码信息
export interface BoxCodeInfo {
  id: number
  code: string
  productId: number
  productCode: string
  productName: string
  spec: string
  quantity: number
  batchNo: string
  locationId: number
  locationCode: string
  status: BoxCodeStatus
  qualityStatus: QualityStatus
  productionDate: string
  expiryDate: string
  isFrozen: boolean
}

// 箱码状态
export type BoxCodeStatus = 
  | 'pending_putaway'  // 待上架
  | 'on_shelf'         // 已上架
  | 'picked'           // 已出库
  | 'scrapped'         // 已报损
  | 'split'            // 已拆完

// 质量状态
export type QualityStatus = 
  | 'good'           // 良品
  | 'defective'      // 次品
  | 'pending_check'  // 待检

// 成品信息
export interface ProductInfo {
  id: number
  code: string
  name: string
  spec: string
  unit: string
}

// 拣货任务
export interface PickTask {
  id: number
  outboundOrderId: number
  outboundOrderNo: string
  productId: number
  productCode: string
  productName: string
  spec: string
  requiredQty: number
  pickedQty: number
  recommendedLocation: string
  recommendedBoxCodes: string[]
}

// 流转记录
export interface TraceRecord {
  id: number
  action: string
  fromLocation: string
  toLocation: string
  quantityChange: number
  relatedOrderNo: string
  operatorName: string
  createdAt: string
  remark: string
}

// 离线操作类型
export type OfflineOperationType = 
  | 'putaway'
  | 'pick'
  | 'inventory'
  | 'transfer'
  | 'split'
  | 'exception'

// 离线操作
export interface OfflineOperation {
  id?: number
  type: OfflineOperationType
  data: Record<string, unknown>
  createdAt: number
  synced: boolean
}

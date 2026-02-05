import { request } from '@/utils/request'

// 标签字段配置
export interface LabelFieldConfig {
  field: string    // 字段名
  label: string    // 显示标签
  enabled: boolean // 是否启用
  order: number    // 排序
}

// 条码类型
export type BarcodeType = 'code128' | 'qrcode' | 'both'

// 普通标签打印请求（不绑定订单）
export interface QuickPrintLabelRequest {
  productId: number
  quantity: number
  boxCount: number
  quantityPerBox?: number
  productionDate: string
  templateId?: number
}

// 普通标签数据
export interface QuickPrintLabelData {
  code: string
  productCode: string
  productName: string
  productSpec: string
  productUnit: string
  quantity: number
  batchNo: string
  productionDate: string
  expiryDate?: string
}

// 普通标签打印响应
export interface QuickPrintLabelResponse {
  boxCodes: string[]
  labelData: QuickPrintLabelData[]
}

// 预分配标签打印请求
export interface PreAllocateLabelRequest {
  productId: number
  salesOrderId: number
  salesOrderItemId: number
  quantity: number
  boxCount: number
  quantityPerBox?: number
  productionDate: string
  templateId?: number
  allowExcess?: boolean // 是否允许超量打印
}

// 预分配标签数据
export interface PreAllocateLabelData {
  code: string
  productCode: string
  productName: string
  productSpec: string
  productUnit: string
  quantity: number
  batchNo: string
  productionDate: string
  expiryDate?: string
  deliveryDate?: string
  salesOrderNo: string
  customerName: string
  customerPo: string
  isPreAllocated: boolean // true: 预分配标签, false: 普通标签
}

// 销售订单信息
export interface SalesOrderInfo {
  id: number
  orderNo: string
  customerId: number
  customerName: string
  customerPo: string
}

// 标签模板信息
export interface LabelTemplateInfo {
  id: number
  name: string
  width: number
  height: number
  templateData: string
  fieldsConfig?: LabelFieldConfig[]
  barcodeType?: BarcodeType
  qrcodeContent?: string
  customerId?: number
}

// 预分配标签打印响应
export interface PreAllocateLabelResponse {
  boxCodes: string[]
  labelData: PreAllocateLabelData[]
  templateInfo: LabelTemplateInfo
  salesOrder: SalesOrderInfo
  availableStock: number      // 可用库存
  needProductionQty: number   // 需要生产数量
  preAllocatedQty: number     // 预分配数量
  normalQty: number           // 普通标签数量
}

// 预分配标签打印
export function preAllocateLabel(data: PreAllocateLabelRequest) {
  return request.post<PreAllocateLabelResponse>('/labels/pre-allocate', data)
}

// 普通标签打印（不绑定订单）
export function quickPrintLabel(data: QuickPrintLabelRequest) {
  return request.post<QuickPrintLabelResponse>('/labels/quick-print', data)
}

// 获取标签模板列表
export function getLabelTemplates() {
  return request.get<LabelTemplateInfo[]>('/labels/templates')
}

// 获取标签模板详情
export function getLabelTemplate(id: number) {
  return request.get<LabelTemplateInfo>(`/labels/templates/${id}`)
}

// 保存标签模板
export interface SaveLabelTemplateRequest {
  id?: number
  name: string
  code?: string
  width: number
  height: number
  fieldsConfig: LabelFieldConfig[]
  barcodeType: BarcodeType
  qrcodeContent?: string
  customerId?: number
  isDefault?: number
}

export function saveLabelTemplate(data: SaveLabelTemplateRequest) {
  if (data.id) {
    return request.put<LabelTemplateInfo>(`/labels/templates/${data.id}`, data)
  }
  return request.post<LabelTemplateInfo>('/labels/templates', data)
}

// 删除标签模板
export function deleteLabelTemplate(id: number) {
  return request.delete(`/labels/templates/${id}`)
}

// 默认字段配置
export const defaultFieldsConfig: LabelFieldConfig[] = [
  { field: 'code', label: '箱码', enabled: true, order: 1 },
  { field: 'productCode', label: '成品编码', enabled: true, order: 2 },
  { field: 'productName', label: '成品名称', enabled: true, order: 3 },
  { field: 'productSpec', label: '规格', enabled: true, order: 4 },
  { field: 'quantity', label: '数量', enabled: true, order: 5 },
  { field: 'batchNo', label: '批次号', enabled: true, order: 6 },
  { field: 'productionDate', label: '生产日期', enabled: true, order: 7 },
  { field: 'deliveryDate', label: '交货日期', enabled: true, order: 8 },
  { field: 'customerName', label: '客户', enabled: false, order: 9 },
  { field: 'salesOrderNo', label: '订单号', enabled: false, order: 10 },
  { field: 'customerPo', label: '客户PO', enabled: false, order: 11 }
]

// 批量入库会话
export interface BatchInboundSession {
  sessionId: string
  salesOrderId: number
  salesOrderNo: string
  productId: number
  productCode: string
  productName: string
  customerPo: string
  totalQuantity: number
  boxCount: number
  boxCodes: string[]
  createdAt: string
}

// 创建批量入库会话
export function createBatchInboundSession(boxCodes: string[]) {
  return request.post<BatchInboundSession>('/labels/batch-inbound-session', { boxCodes })
}

// 批量入库请求
export interface ProcessBatchInboundRequest {
  boxCodes: string[]
  locationId: number
}

// 批量入库响应
export interface ProcessBatchInboundResponse {
  successCount: number
  failedCount: number
  totalQuantity: number
  failedCodes?: string[]
  message: string
}

// 处理批量入库
export function processBatchInbound(data: ProcessBatchInboundRequest) {
  return request.post<ProcessBatchInboundResponse>('/labels/batch-inbound', data)
}

// 已上架箱码列表请求
export interface OnShelfBoxCodeListRequest {
  productCode?: string
  productId?: number
  batchNo?: string
  page?: number
  pageSize?: number
}

// 已上架箱码响应
export interface OnShelfBoxCodeResponse {
  id: number
  code: string
  productId: number
  productCode: string
  productName: string
  productSpec: string
  productUnit: string
  batchNo: string
  quantity: number
  productionDate: string
  expiryDate?: string
  locationCode: string
  createdAt: string
}

// 获取已上架箱码列表（用于重新打印标签）
export function getOnShelfBoxCodes(params: OnShelfBoxCodeListRequest) {
  return request.get<{ list: OnShelfBoxCodeResponse[]; total: number }>('/box-codes/on-shelf', { params })
}

// 批量获取箱码标签数据（用于重新打印）
export function getBatchLabelDataByCodes(codes: string[]) {
  return request.post<QuickPrintLabelData[]>('/box-codes/batch-label-data', { codes })
}

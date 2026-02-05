import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 波次状态
export type PickWaveStatus = 'pending' | 'picking' | 'completed'

// 波次列表项
export interface PickWaveListItem {
  id: number
  waveNo: string
  status: PickWaveStatus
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

// 波次中的出库单
export interface PickWaveOrder {
  id: number
  orderNo: string
  salesOrderNo: string
  customerName: string
  status: string
  statusText: string
  totalQuantity: number
  pickedQuantity: number
  progress: string
}

// 波次详情
export interface PickWaveDetail {
  id: number
  waveNo: string
  status: PickWaveStatus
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
  orders: PickWaveOrder[]
}

// 波次查询参数
export interface PickWaveQueryParams extends PageParams {
  waveNo?: string
  status?: PickWaveStatus
  startDate?: string
  endDate?: string
}

// 创建波次参数
export interface CreatePickWaveParams {
  outboundOrderIds: number[]
}

// 获取波次列表
export function getPickWaveList(params: PickWaveQueryParams) {
  return request.get<PageResult<PickWaveListItem>>('/pick-waves', { params })
}

// 获取波次详情
export function getPickWaveDetail(id: number) {
  return request.get<PickWaveDetail>(`/pick-waves/${id}`)
}

// 创建波次
export function createPickWave(data: CreatePickWaveParams) {
  return request.post<{ id: number; waveNo: string }>('/pick-waves', data)
}

// 删除波次
export function deletePickWave(id: number) {
  return request.delete(`/pick-waves/${id}`)
}

// 开始波次拣货
export function startPickWave(id: number) {
  return request.post(`/pick-waves/${id}/start`)
}

// 完成波次
export function completePickWave(id: number) {
  return request.post(`/pick-waves/${id}/complete`)
}

// 获取待拣货出库单列表（用于创建波次）
export function getPendingOutboundOrders() {
  return request.get<Array<{
    id: number
    orderNo: string
    salesOrderNo: string
    customerName: string
    totalQuantity: number
    orderDate: string
  }>>('/outbound-orders/pending')
}

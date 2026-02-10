import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 设备列表项
export interface EquipmentListItem {
  id: number
  code: string
  name: string
  equipmentType: string
  model: string
  dailyCapacity: number
  maxColors: number
  status: string
  location: string
  createdAt: string
}

// 设备详情
export interface EquipmentDetail {
  id: number
  code: string
  name: string
  equipmentType: string
  model: string
  dailyCapacity: number
  maxWidth: number
  maxLength: number
  maxColors: number
  status: string
  location: string
  purchaseDate: string
  purchasePrice: number
  depreciationYears: number
  remark: string
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

// 设备查询参数
export interface EquipmentQueryParams extends PageParams {
  code?: string
  name?: string
  equipmentType?: string
  status?: string
}

// 创建设备参数
export interface CreateEquipmentParams {
  code: string
  name: string
  equipmentType: string
  model?: string
  dailyCapacity?: number
  maxWidth?: number
  maxLength?: number
  maxColors?: number
  status?: string
  location?: string
  purchaseDate?: string
  purchasePrice?: number
  depreciationYears?: number
  remark?: string
}

// 设备选项
export interface EquipmentOption {
  id: number
  code: string
  name: string
  equipmentType: string
  dailyCapacity: number
}

// 维护记录
export interface MaintenanceRecord {
  id: number
  equipmentId: number
  maintenanceType: string
  maintenanceDate: string
  description: string
  cost: number
  performedBy: string
  nextMaintenanceDate: string
  remark: string
}

// 创建维护记录参数
export interface CreateMaintenanceRecordParams {
  maintenanceType: string
  maintenanceDate: string
  description?: string
  cost?: number
  performedBy?: string
  nextMaintenanceDate?: string
  remark?: string
}

// 获取设备列表
export function getEquipmentList(params: EquipmentQueryParams) {
  return request.get<PageResult<EquipmentListItem>>('/equipments', { params })
}

// 获取设备详情
export function getEquipmentDetail(id: number) {
  return request.get<EquipmentDetail>(`/equipments/${id}`)
}

// 创建设备
export function createEquipment(data: CreateEquipmentParams) {
  return request.post<{ id: number; code: string }>('/equipments', data)
}

// 更新设备
export function updateEquipment(id: number, data: CreateEquipmentParams) {
  return request.put(`/equipments/${id}`, data)
}

// 删除设备
export function deleteEquipment(id: number) {
  return request.delete(`/equipments/${id}`)
}

// 获取设备选项
export function getEquipmentOptions(equipmentType?: string) {
  return request.get<EquipmentOption[]>('/equipments/options', { params: { equipmentType } })
}

// 获取维护记录
export function getMaintenanceRecords(equipmentId: number) {
  return request.get<MaintenanceRecord[]>(`/equipments/${equipmentId}/maintenance`)
}

// 创建维护记录
export function createMaintenanceRecord(equipmentId: number, data: CreateMaintenanceRecordParams) {
  return request.post(`/equipments/${equipmentId}/maintenance`, data)
}

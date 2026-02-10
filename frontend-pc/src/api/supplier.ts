import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 供应商列表项
export interface SupplierListItem {
  id: number
  code: string
  name: string
  shortName: string
  type: string
  contactPerson: string
  phone: string
  email: string
  grade: string
  status: string
  paymentTerms: number
  createdBy: string
  createdAt: string
}

// 供应商详情
export interface SupplierDetail {
  id: number
  code: string
  name: string
  shortName: string
  type: string
  contactPerson: string
  phone: string
  email: string
  address: string
  bankName: string
  bankAccount: string
  taxNumber: string
  grade: string
  status: string
  qualification: string
  paymentTerms: number
  remark: string
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

// 供应商查询参数
export interface SupplierQueryParams extends PageParams {
  code?: string
  name?: string
  type?: string
  grade?: string
  status?: string
}

// 创建供应商参数
export interface CreateSupplierParams {
  code: string
  name: string
  shortName?: string
  type: string
  contactPerson?: string
  phone?: string
  email?: string
  address?: string
  bankName?: string
  bankAccount?: string
  taxNumber?: string
  grade?: string
  status?: string
  qualification?: string
  paymentTerms?: number
  remark?: string
}

// 供应商选项
export interface SupplierOption {
  id: number
  code: string
  name: string
  type: string
}

// 获取供应商列表
export function getSupplierList(params: SupplierQueryParams) {
  return request.get<PageResult<SupplierListItem>>('/suppliers', { params })
}

// 获取供应商详情
export function getSupplierDetail(id: number) {
  return request.get<SupplierDetail>(`/suppliers/${id}`)
}

// 创建供应商
export function createSupplier(data: CreateSupplierParams) {
  return request.post<{ id: number; code: string }>('/suppliers', data)
}

// 更新供应商
export function updateSupplier(id: number, data: CreateSupplierParams) {
  return request.put(`/suppliers/${id}`, data)
}

// 删除供应商
export function deleteSupplier(id: number) {
  return request.delete(`/suppliers/${id}`)
}

// 获取供应商选项
export function getSupplierOptions(supplierType?: string) {
  return request.get<SupplierOption[]>('/suppliers/options', { params: { supplierType } })
}

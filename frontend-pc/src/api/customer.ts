import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 客户列表项
export interface CustomerListItem {
  id: number
  code: string
  name: string
  contact: string
  phone: string
  address: string
  createdAt: string
  createdBy: string
  updatedBy: string
  updatedAt: string
}

// 客户详情
export interface CustomerDetail {
  id: number
  code: string
  name: string
  contact: string
  phone: string
  address: string
  createdBy: number
  createdAt: string
  updatedBy: number
  updatedAt: string
}

// 客户查询参数
export interface CustomerQueryParams extends PageParams {
  code?: string
  name?: string
}

// 创建客户参数
export interface CreateCustomerParams {
  code: string
  name: string
  contact?: string
  phone?: string
  address?: string
}

// 更新客户参数
export interface UpdateCustomerParams {
  code: string
  name: string
  contact?: string
  phone?: string
  address?: string
}

// 获取客户列表
export function getCustomerList(params: CustomerQueryParams) {
  return request.get<PageResult<CustomerListItem>>('/customers', { params })
}

// 获取客户详情
export function getCustomerDetail(id: number) {
  return request.get<CustomerDetail>(`/customers/${id}`)
}

// 创建客户
export function createCustomer(data: CreateCustomerParams) {
  return request.post<{ id: number; code: string }>('/customers', data)
}

// 更新客户
export function updateCustomer(id: number, data: UpdateCustomerParams) {
  return request.put(`/customers/${id}`, data)
}

// 删除客户
export function deleteCustomer(id: number) {
  return request.delete(`/customers/${id}`)
}

import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 用户列表项
export interface UserListItem {
  id: number
  username: string
  name: string
  phone: string
  status: 0 | 1
  createdAt: string
}

// 用户详情
export interface UserDetail {
  id: number
  username: string
  name: string
  phone: string
  status: 0 | 1
  createdBy: number
  createdAt: string
  updatedBy: number
  updatedAt: string
}

// 用户查询参数
export interface UserQueryParams extends PageParams {
  username?: string
  name?: string
  status?: 0 | 1
}

// 创建用户参数
export interface CreateUserParams {
  username: string
  password: string
  name: string
  phone?: string
}

// 更新用户参数
export interface UpdateUserParams {
  name: string
  phone?: string
}

// 重置密码参数
export interface ResetPasswordParams {
  newPassword: string
}

// 获取用户列表
export function getUserList(params: UserQueryParams) {
  return request.get<PageResult<UserListItem>>('/users', { params })
}

// 获取用户详情
export function getUserDetail(id: number) {
  return request.get<UserDetail>(`/users/${id}`)
}

// 创建用户
export function createUser(data: CreateUserParams) {
  return request.post<{ id: number; username: string }>('/users', data)
}

// 更新用户
export function updateUser(id: number, data: UpdateUserParams) {
  return request.put(`/users/${id}`, data)
}

// 删除用户
export function deleteUser(id: number) {
  return request.delete(`/users/${id}`)
}

// 更新用户状态
export function updateUserStatus(id: number, status: 0 | 1) {
  return request.put(`/users/${id}/status`, { status })
}

// 重置用户密码
export function resetUserPassword(id: number, data: ResetPasswordParams) {
  return request.put(`/users/${id}/password`, data)
}

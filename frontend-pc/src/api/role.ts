import { request } from '@/utils/request'
import type { PageParams, PageResult } from '@/types'

// 角色列表项
export interface RoleListItem {
  id: number
  name: string
  description: string
  createdAt: string
}

// 角色详情
export interface RoleDetail {
  id: number
  name: string
  description: string
  permissionIds: number[]
  createdBy: number
  createdAt: string
  updatedBy: number
  updatedAt: string
}

// 角色查询参数
export interface RoleQueryParams extends PageParams {
  name?: string
}

// 创建角色参数
export interface CreateRoleParams {
  name: string
  description?: string
}

// 更新角色参数
export interface UpdateRoleParams {
  name: string
  description?: string
}

// 权限树节点
export interface PermissionTreeNode {
  id: number
  code: string
  name: string
  type: 'menu' | 'button'
  path: string
  icon: string
  sort: number
  children?: PermissionTreeNode[]
}

// 获取角色列表
export function getRoleList(params: RoleQueryParams) {
  return request.get<PageResult<RoleListItem>>('/roles', { params })
}

// 获取角色详情
export function getRoleDetail(id: number) {
  return request.get<RoleDetail>(`/roles/${id}`)
}

// 创建角色
export function createRole(data: CreateRoleParams) {
  return request.post<{ id: number; name: string }>('/roles', data)
}

// 更新角色
export function updateRole(id: number, data: UpdateRoleParams) {
  return request.put(`/roles/${id}`, data)
}

// 删除角色
export function deleteRole(id: number) {
  return request.delete(`/roles/${id}`)
}

// 分配角色权限
export function assignRolePermissions(id: number, permissionIds: number[]) {
  return request.put(`/roles/${id}/permissions`, { permissionIds })
}

// 获取所有权限（树形结构）
export function getAllPermissions() {
  return request.get<PermissionTreeNode[]>('/permissions')
}

// 获取用户角色
export function getUserRoles(userId: number) {
  return request.get<number[]>(`/users/${userId}/roles`)
}

// 分配用户角色
export function assignUserRoles(userId: number, roleIds: number[]) {
  return request.put(`/users/${userId}/roles`, { roleIds })
}

import { request } from '@/utils/request'
import type { CurrentUserInfo } from '@/types'

export interface LoginParams {
  username: string
  password: string
}

export interface LoginUser {
  id: number
  username: string
  name: string
  phone: string
}

export interface LoginResult {
  token: string
  expiresAt: number
  user: LoginUser
}

export interface ChangePasswordParams {
  oldPassword: string
  newPassword: string
}

// 用户登录
export function login(data: LoginParams) {
  return request.post<LoginResult>('/auth/login', data)
}

// 用户登出
export function logout() {
  return request.post('/auth/logout')
}

// 修改密码
export function changePassword(data: ChangePasswordParams) {
  return request.put('/auth/password', data)
}

// 获取当前用户信息（包含角色和权限）
export function getCurrentUser() {
  return request.get<CurrentUserInfo>('/auth/user')
}

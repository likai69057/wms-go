import { post, put } from '@/utils/request'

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

/**
 * 用户登录
 */
export function login(data: LoginParams) {
  return post<LoginResult>('/auth/login', data)
}

/**
 * 用户登出
 */
export function logout() {
  return post('/auth/logout')
}

/**
 * 修改密码
 */
export function changePassword(data: ChangePasswordParams) {
  return put('/auth/password', data)
}

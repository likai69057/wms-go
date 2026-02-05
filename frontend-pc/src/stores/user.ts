import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { getCurrentUser } from '@/api/auth'
import type { PermissionTreeNode } from '@/types'

export interface UserInfo {
  id: number
  username: string
  name: string
  phone: string
  roles: string[]
  permissions: PermissionTreeNode[]
}

export const useUserStore = defineStore('user', () => {
  // 状态
  const token = ref<string>(localStorage.getItem('token') || '')
  const userInfo = ref<UserInfo | null>(null)
  const permissionCodes = ref<string[]>([])

  // 计算属性
  const isLoggedIn = computed(() => !!token.value)
  const username = computed(() => userInfo.value?.username || '')
  const name = computed(() => userInfo.value?.name || '')
  const roles = computed(() => userInfo.value?.roles || [])
  const permissions = computed(() => userInfo.value?.permissions || [])

  // 方法
  function setToken(newToken: string) {
    token.value = newToken
    localStorage.setItem('token', newToken)
  }

  function setUserInfo(info: UserInfo) {
    userInfo.value = info
    // 提取所有权限码（包括子权限）
    permissionCodes.value = extractPermissionCodes(info.permissions)
  }

  // 从权限树中提取所有权限码
  function extractPermissionCodes(permissions: PermissionTreeNode[]): string[] {
    const codes: string[] = []
    function traverse(nodes: PermissionTreeNode[]) {
      for (const node of nodes) {
        codes.push(node.code)
        if (node.children && node.children.length > 0) {
          traverse(node.children)
        }
      }
    }
    traverse(permissions)
    return codes
  }

  function logout() {
    token.value = ''
    userInfo.value = null
    permissionCodes.value = []
    localStorage.removeItem('token')
  }

  // 检查是否有某个权限
  function hasPermission(permission: string): boolean {
    // 如果是超级管理员角色，拥有所有权限
    if (roles.value.includes('超级管理员')) {
      return true
    }
    return permissionCodes.value.includes(permission)
  }

  // 检查是否有某个角色
  function hasRole(role: string): boolean {
    return roles.value.includes(role)
  }

  // 检查是否有访问某个路由的权限
  function hasRoutePermission(path: string): boolean {
    // 如果是超级管理员角色，拥有所有权限
    if (roles.value.includes('超级管理员')) {
      return true
    }
    // 检查权限树中是否有匹配的路径
    return checkPathPermission(permissions.value, path)
  }

  // 递归检查路径权限
  function checkPathPermission(nodes: PermissionTreeNode[], path: string): boolean {
    for (const node of nodes) {
      if (node.path === path) {
        return true
      }
      if (node.children && node.children.length > 0) {
        if (checkPathPermission(node.children, path)) {
          return true
        }
      }
    }
    return false
  }

  // 获取用户信息（从服务器）
  async function fetchUserInfo() {
    try {
      const res = await getCurrentUser()
      setUserInfo(res.data)
      return res.data
    } catch (error) {
      logout()
      throw error
    }
  }

  return {
    token,
    userInfo,
    permissionCodes,
    isLoggedIn,
    username,
    name,
    roles,
    permissions,
    setToken,
    setUserInfo,
    logout,
    hasPermission,
    hasRole,
    hasRoutePermission,
    fetchUserInfo
  }
})

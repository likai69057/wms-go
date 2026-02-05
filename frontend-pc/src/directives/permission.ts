import type { Directive, DirectiveBinding } from 'vue'
import { useUserStore } from '@/stores/user'

/**
 * 权限指令
 * 用法：v-permission="'system:user:create'" 或 v-permission="['system:user:create', 'system:user:edit']"
 * 如果用户没有指定权限，元素将被移除
 */
export const permission: Directive = {
  mounted(el: HTMLElement, binding: DirectiveBinding) {
    const { value } = binding
    const userStore = useUserStore()

    if (value) {
      const permissions = Array.isArray(value) ? value : [value]
      const hasPermission = permissions.some(p => userStore.hasPermission(p))

      if (!hasPermission) {
        // 移除元素
        el.parentNode?.removeChild(el)
      }
    }
  }
}

/**
 * 检查是否有权限（用于在 setup 中使用）
 */
export function checkPermission(permission: string | string[]): boolean {
  const userStore = useUserStore()
  const permissions = Array.isArray(permission) ? permission : [permission]
  return permissions.some(p => userStore.hasPermission(p))
}

export default permission

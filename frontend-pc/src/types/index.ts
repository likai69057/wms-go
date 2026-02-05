// 分页请求参数
export interface PageParams {
  page: number
  pageSize: number
}

// 分页响应数据
export interface PageResult<T> {
  list: T[]
  total: number
  page: number
  pageSize: number
}

// 通用状态
export type Status = 0 | 1

// 质量状态
export type QualityStatus = 'good' | 'defective' | 'pending_check'

// 箱码状态
export type BoxCodeStatus = 'pending_putaway' | 'on_shelf' | 'picked' | 'scrapped' | 'split'

// 订单状态
export type OrderStatus = 'pending' | 'partial' | 'completed' | 'cancelled'

// 入库类型
export type InboundType = 'production' | 'return'

// 出库单状态
export type OutboundStatus = 'pending' | 'picking' | 'completed'

// 权限类型
export type PermissionType = 'menu' | 'button'

// 权限树节点
export interface PermissionTreeNode {
  id: number
  code: string
  name: string
  type: PermissionType
  path: string
  icon: string
  sort: number
  children?: PermissionTreeNode[]
}

// 当前用户信息
export interface CurrentUserInfo {
  id: number
  username: string
  name: string
  phone: string
  roles: string[]
  permissions: PermissionTreeNode[]
}

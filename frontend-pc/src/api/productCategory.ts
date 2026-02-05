import { request } from '@/utils/request'

// 成品类别
export interface ProductCategory {
  id: number
  name: string
  sort: number
  createdAt: string
}

// 创建类别参数
export interface CreateCategoryParams {
  name: string
  sort?: number
}

// 更新类别参数
export interface UpdateCategoryParams {
  name: string
  sort?: number
}

// 获取类别列表
export function getProductCategoryList() {
  return request.get<ProductCategory[]>('/product-categories')
}

// 创建类别
export function createProductCategory(data: CreateCategoryParams) {
  return request.post<{ id: number; name: string }>('/product-categories', data)
}

// 更新类别
export function updateProductCategory(id: number, data: UpdateCategoryParams) {
  return request.put(`/product-categories/${id}`, data)
}

// 删除类别
export function deleteProductCategory(id: number) {
  return request.delete(`/product-categories/${id}`)
}

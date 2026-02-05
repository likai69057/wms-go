import axios, { type AxiosInstance, type AxiosRequestConfig, type AxiosResponse } from 'axios'
import { showToast, showLoadingToast, closeToast } from 'vant'
import { useUserStore } from '@/stores/user'
import router from '@/router'

// 响应数据结构
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

// 创建 axios 实例
const service: AxiosInstance = axios.create({
  baseURL: '/api',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
service.interceptors.request.use(
  (config) => {
    const userStore = useUserStore()
    
    // 添加 token
    if (userStore.token) {
      config.headers.Authorization = `Bearer ${userStore.token}`
    }
    
    return config
  },
  (error) => {
    console.error('Request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
service.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>) => {
    const res = response.data
    
    // 业务错误处理
    if (res.code !== 200) {
      // 登录接口的错误由调用方自己处理
      const isLoginApi = response.config.url?.includes('/auth/login')
      if (!isLoginApi) {
        showToast({
          message: res.message || '请求失败',
          type: 'fail'
        })
      }
      
      // Token 过期（非登录接口）
      if (res.code === 401 && !isLoginApi) {
        const userStore = useUserStore()
        userStore.logout()
        router.push('/login')
      }
      
      return Promise.reject(new Error(res.message || 'Error'))
    }
    
    return response
  },
  (error) => {
    // 检查是否是登录接口
    const isLoginApi = error.config?.url?.includes('/auth/login')
    
    // 登录接口的错误不在这里处理，由调用方处理
    if (isLoginApi) {
      return Promise.reject(error)
    }
    
    console.error('Response error:', error)
    
    let message = '网络错误'
    if (error.response) {
      switch (error.response.status) {
        case 401:
          message = '登录已过期，请重新登录'
          const userStore = useUserStore()
          userStore.logout()
          router.push('/login')
          break
        case 403:
          message = '没有权限访问'
          break
        case 404:
          message = '请求的资源不存在'
          break
        case 500:
          message = error.response.data?.message || '服务器错误'
          break
        default:
          message = error.response.data?.message || '请求失败'
      }
    } else if (error.code === 'ECONNABORTED') {
      message = '请求超时'
    } else if (!navigator.onLine) {
      message = '网络已断开'
    }
    
    showToast({
      message,
      type: 'fail'
    })
    
    return Promise.reject(error)
  }
)

// 封装请求方法
export function request<T = unknown>(config: AxiosRequestConfig): Promise<ApiResponse<T>> {
  return service.request<unknown, AxiosResponse<ApiResponse<T>>>(config).then(res => res.data)
}

// GET 请求
export function get<T = unknown>(url: string, params?: object): Promise<ApiResponse<T>> {
  return request<T>({ method: 'GET', url, params })
}

// POST 请求
export function post<T = unknown>(url: string, data?: object): Promise<ApiResponse<T>> {
  return request<T>({ method: 'POST', url, data })
}

// PUT 请求
export function put<T = unknown>(url: string, data?: object): Promise<ApiResponse<T>> {
  return request<T>({ method: 'PUT', url, data })
}

// DELETE 请求
export function del<T = unknown>(url: string, params?: object): Promise<ApiResponse<T>> {
  return request<T>({ method: 'DELETE', url, params })
}

// 带 loading 的请求
export async function requestWithLoading<T = unknown>(
  config: AxiosRequestConfig,
  loadingMessage: string = '加载中...'
): Promise<ApiResponse<T>> {
  showLoadingToast({
    message: loadingMessage,
    forbidClick: true,
    duration: 0
  })
  
  try {
    const result = await request<T>(config)
    return result
  } finally {
    closeToast()
  }
}

export default service

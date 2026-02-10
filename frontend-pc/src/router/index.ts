import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'

// 布局组件
import Layout from '@/layouts/Layout.vue'

// 公共路由（无需登录）
const publicRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', hidden: true }
  }
]

// 需要认证的路由
const authRoutes: RouteRecordRaw[] = [
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '首页', icon: 'HomeFilled', permission: 'dashboard' }
      }
    ]
  },
  {
    path: '/basic',
    component: Layout,
    redirect: '/basic/product',
    meta: { title: '基础数据', icon: 'Files', permission: 'basic' },
    children: [
      {
        path: 'product',
        name: 'Product',
        component: () => import('@/views/basic/product/index.vue'),
        meta: { title: '成品管理', icon: 'Box', permission: 'basic:product' }
      },
      {
        path: 'warehouse',
        name: 'Warehouse',
        component: () => import('@/views/basic/warehouse/index.vue'),
        meta: { title: '仓库管理', icon: 'House', permission: 'basic:warehouse' }
      },
      {
        path: 'location',
        name: 'Location',
        component: () => import('@/views/basic/location/index.vue'),
        meta: { title: '库位管理', icon: 'Grid', permission: 'basic:location' }
      },
      {
        path: 'customer',
        name: 'Customer',
        component: () => import('@/views/basic/customer/index.vue'),
        meta: { title: '客户管理', icon: 'User', permission: 'basic:customer' }
      },
      {
        path: 'material-category',
        name: 'MaterialCategory',
        component: () => import('@/views/basic/material-category/index.vue'),
        meta: { title: '物料类别', icon: 'FolderOpened', permission: 'basic:material-category' }
      },
      {
        path: 'paper-type',
        name: 'PaperType',
        component: () => import('@/views/basic/paper-type/index.vue'),
        meta: { title: '纸质管理', icon: 'Document', permission: 'basic:paper-type' }
      }
    ]
  },
  {
    path: '/erp',
    component: Layout,
    redirect: '/erp/supplier',
    meta: { title: 'ERP基础数据', icon: 'DataBoard', permission: 'erp' },
    children: [
      {
        path: 'supplier',
        name: 'Supplier',
        component: () => import('@/views/erp/supplier/index.vue'),
        meta: { title: '供应商管理', icon: 'OfficeBuilding', permission: 'erp:supplier' }
      },
      {
        path: 'material',
        name: 'Material',
        component: () => import('@/views/erp/material/index.vue'),
        meta: { title: '物料管理', icon: 'Goods', permission: 'erp:material' }
      },
      {
        path: 'unit',
        name: 'Unit',
        component: () => import('@/views/erp/unit/index.vue'),
        meta: { title: '计量单位', icon: 'Scale', permission: 'erp:unit' }
      },
      {
        path: 'process',
        name: 'Process',
        component: () => import('@/views/erp/process/index.vue'),
        meta: { title: '工序管理', icon: 'Operation', permission: 'erp:process' }
      },
      {
        path: 'equipment',
        name: 'Equipment',
        component: () => import('@/views/erp/equipment/index.vue'),
        meta: { title: '设备管理', icon: 'Monitor', permission: 'erp:equipment' }
      }
    ]
  },
  {
    path: '/order',
    component: Layout,
    redirect: '/order/sales',
    meta: { title: '订单管理', icon: 'Document', permission: 'order' },
    children: [
      {
        path: 'sales',
        name: 'SalesOrder',
        component: () => import('@/views/order/sales/index.vue'),
        meta: { title: '销售订单', icon: 'Tickets', permission: 'order:sales' }
      }
    ]
  },
  {
    path: '/inbound',
    component: Layout,
    redirect: '/inbound/list',
    meta: { title: '入库管理', icon: 'Download', permission: 'inbound' },
    children: [
      {
        path: 'list',
        name: 'InboundList',
        component: () => import('@/views/inbound/list/index.vue'),
        meta: { title: '入库单', icon: 'List', permission: 'inbound:list' }
      },
      {
        path: 'label-print',
        name: 'LabelPrint',
        component: () => import('@/views/inbound/LabelPrint.vue'),
        meta: { title: '箱唛打印', icon: 'Printer', permission: 'inbound:label' }
      },
      {
        path: 'pre-allocate-print',
        name: 'PreAllocateLabelPrint',
        component: () => import('@/views/inbound/PreAllocateLabelPrint.vue'),
        meta: { title: '预分配标签', icon: 'Tickets', permission: 'inbound:pre-allocate' }
      }
    ]
  },
  {
    path: '/outbound',
    component: Layout,
    redirect: '/outbound/list',
    meta: { title: '出库管理', icon: 'Upload', permission: 'outbound' },
    children: [
      {
        path: 'pool',
        name: 'OutboundPool',
        component: () => import('@/views/outbound/pool/index.vue'),
        meta: { title: '待出库池', icon: 'Collection', permission: 'outbound:pool' }
      },
      {
        path: 'list',
        name: 'OutboundList',
        component: () => import('@/views/outbound/list/index.vue'),
        meta: { title: '出库单', icon: 'List', permission: 'outbound:list' }
      },
      {
        path: 'wave',
        name: 'PickWave',
        component: () => import('@/views/outbound/wave/index.vue'),
        meta: { title: '拣货波次', icon: 'Collection', permission: 'outbound:wave' }
      }
    ]
  },
  {
    path: '/inventory',
    component: Layout,
    redirect: '/inventory/stock',
    meta: { title: '库存管理', icon: 'Goods', permission: 'inventory' },
    children: [
      {
        path: 'stock',
        name: 'Stock',
        component: () => import('@/views/inventory/stock/index.vue'),
        meta: { title: '库存查询', icon: 'Search', permission: 'inventory:stock' }
      },
      {
        path: 'expiry',
        name: 'Expiry',
        component: () => import('@/views/inventory/expiry/index.vue'),
        meta: { title: '效期管理', icon: 'Timer', permission: 'inventory:expiry' }
      },
      {
        path: 'scrap',
        name: 'Scrap',
        component: () => import('@/views/inventory/scrap/index.vue'),
        meta: { title: '报损管理', icon: 'Delete', permission: 'inventory:scrap' }
      },
      {
        path: 'transfer',
        name: 'Transfer',
        component: () => import('@/views/inventory/transfer/index.vue'),
        meta: { title: '调拨管理', icon: 'Switch', permission: 'inventory:transfer' }
      },
      {
        path: 'trace',
        name: 'Trace',
        component: () => import('@/views/inventory/trace/index.vue'),
        meta: { title: '箱码追溯', icon: 'Connection', permission: 'inventory:trace' }
      },
      {
        path: 'warning',
        name: 'Warning',
        component: () => import('@/views/inventory/warning/index.vue'),
        meta: { title: '库存预警', icon: 'Warning', permission: 'inventory:warning' }
      }
    ]
  },
  {
    path: '/system',
    component: Layout,
    redirect: '/system/user',
    meta: { title: '系统管理', icon: 'Setting', permission: 'system' },
    children: [
      {
        path: 'user',
        name: 'User',
        component: () => import('@/views/system/user/index.vue'),
        meta: { title: '用户管理', icon: 'UserFilled', permission: 'system:user' }
      },
      {
        path: 'role',
        name: 'Role',
        component: () => import('@/views/system/role/index.vue'),
        meta: { title: '角色管理', icon: 'Avatar', permission: 'system:role' }
      },
      {
        path: 'log',
        name: 'Log',
        component: () => import('@/views/system/log/index.vue'),
        meta: { title: '操作日志', icon: 'Notebook', permission: 'system:log' }
      },
      {
        path: 'dictionary',
        name: 'Dictionary',
        component: () => import('@/views/system/dictionary/index.vue'),
        meta: { title: '数据字典', icon: 'Collection', permission: 'system:dictionary' }
      }
    ]
  }
]

// 404 路由
const notFoundRoute: RouteRecordRaw = {
  path: '/:pathMatch(.*)*',
  name: 'NotFound',
  component: () => import('@/views/error/404.vue'),
  meta: { title: '404', hidden: true }
}

const router = createRouter({
  history: createWebHistory(),
  routes: [...publicRoutes, ...authRoutes, notFoundRoute]
})

// 白名单路由（无需登录）
const whiteList = ['/login']

// 路由守卫
router.beforeEach(async (to, _from, next) => {
  // 设置页面标题
  document.title = `${to.meta.title || '页面'} - 成品仓储管理系统`
  
  const userStore = useUserStore()
  
  // 已登录
  if (userStore.isLoggedIn) {
    if (to.path === '/login') {
      // 已登录访问登录页，跳转到首页
      next({ path: '/' })
    } else {
      // 检查是否已获取用户信息
      if (!userStore.userInfo) {
        try {
          // 获取用户信息和权限
          await userStore.fetchUserInfo()
          next({ ...to, replace: true })
        } catch (error) {
          // 获取用户信息失败，清除 token 并跳转登录页
          userStore.logout()
          ElMessage.error('登录已过期，请重新登录')
          next(`/login?redirect=${to.path}`)
        }
      } else {
        // 检查路由权限
        const permission = to.meta.permission as string | undefined
        if (permission && !userStore.hasPermission(permission)) {
          // 无权限访问
          ElMessage.warning('您没有权限访问该页面')
          next({ path: '/dashboard' })
        } else {
          next()
        }
      }
    }
  } else {
    // 未登录
    if (whiteList.includes(to.path)) {
      // 白名单路由直接放行
      next()
    } else {
      // 跳转登录页
      next(`/login?redirect=${to.path}`)
    }
  }
})

export default router
export { authRoutes }

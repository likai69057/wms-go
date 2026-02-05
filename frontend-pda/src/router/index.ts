import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { useUserStore } from '@/stores/user'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', requiresAuth: false }
  },
  {
    path: '/',
    name: 'Home',
    component: () => import('@/views/home/index.vue'),
    meta: { title: '首页', requiresAuth: true }
  },
  {
    path: '/putaway',
    name: 'Putaway',
    component: () => import('@/views/putaway/index.vue'),
    meta: { title: '扫码上架', requiresAuth: true }
  },
  {
    path: '/batch-inbound',
    name: 'BatchInbound',
    component: () => import('@/views/batch-inbound/index.vue'),
    meta: { title: '预分配批量入库', requiresAuth: true }
  },
  {
    path: '/direct-ship',
    name: 'DirectShip',
    component: () => import('@/views/direct-ship/index.vue'),
    meta: { title: '直发出库', requiresAuth: true }
  },
  {
    path: '/pick',
    name: 'Pick',
    component: () => import('@/views/pick/index.vue'),
    meta: { title: '扫码拣货', requiresAuth: true }
  },
  {
    path: '/scan-outbound',
    name: 'ScanOutbound',
    component: () => import('@/views/scan-outbound/index.vue'),
    meta: { title: '扫码出库', requiresAuth: true }
  },
  {
    path: '/wave-pick',
    name: 'WavePick',
    component: () => import('@/views/wave-pick/index.vue'),
    meta: { title: '波次拣货', requiresAuth: true }
  },
  {
    path: '/inventory',
    name: 'Inventory',
    component: () => import('@/views/inventory/index.vue'),
    meta: { title: '扫码盘点', requiresAuth: true }
  },
  {
    path: '/inventory-ops',
    name: 'InventoryOps',
    component: () => import('@/views/inventory-ops/index.vue'),
    meta: { title: '库存操作', requiresAuth: true }
  },
  {
    path: '/inventory-ops/query',
    name: 'InventoryOpsQuery',
    component: () => import('@/views/inventory-ops/query/index.vue'),
    meta: { title: '箱码查询', requiresAuth: true }
  },
  {
    path: '/inventory-ops/split',
    name: 'InventoryOpsSplit',
    component: () => import('@/views/inventory-ops/split/index.vue'),
    meta: { title: '扫码拆箱', requiresAuth: true }
  },
  {
    path: '/inventory-ops/quality',
    name: 'InventoryOpsQuality',
    component: () => import('@/views/inventory-ops/quality/index.vue'),
    meta: { title: '质量状态', requiresAuth: true }
  },
  {
    path: '/inventory-ops/freeze',
    name: 'InventoryOpsFreeze',
    component: () => import('@/views/inventory-ops/freeze/index.vue'),
    meta: { title: '冻结/解冻', requiresAuth: true }
  },
  {
    path: '/inventory-ops/scrap',
    name: 'InventoryOpsScrap',
    component: () => import('@/views/inventory-ops/scrap/index.vue'),
    meta: { title: '扫码报损', requiresAuth: true }
  },
  {
    path: '/inventory-ops/transfer',
    name: 'InventoryOpsTransfer',
    component: () => import('@/views/inventory-ops/transfer/index.vue'),
    meta: { title: '扫码调拨', requiresAuth: true }
  },
  {
    path: '/inventory-ops/trace',
    name: 'InventoryOpsTrace',
    component: () => import('@/views/inventory-ops/trace/index.vue'),
    meta: { title: '箱码追溯', requiresAuth: true }
  },
  {
    path: '/transfer',
    name: 'Transfer',
    component: () => import('@/views/transfer/index.vue'),
    meta: { title: '扫码调拨', requiresAuth: true }
  },
  {
    path: '/split',
    name: 'Split',
    component: () => import('@/views/split/index.vue'),
    meta: { title: '扫码拆箱', requiresAuth: true }
  },
  {
    path: '/query',
    name: 'Query',
    component: () => import('@/views/query/index.vue'),
    meta: { title: '箱码查询', requiresAuth: true }
  },
  {
    path: '/exception',
    name: 'Exception',
    component: () => import('@/views/exception/index.vue'),
    meta: { title: '异常上报', requiresAuth: true }
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/404.vue'),
    meta: { title: '页面不存在', requiresAuth: false }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, _from, next) => {
  // 设置页面标题
  document.title = `${to.meta.title || 'WMS PDA'} - 仓储管理系统`

  const userStore = useUserStore()
  
  if (to.meta.requiresAuth && !userStore.isLoggedIn) {
    next({ name: 'Login', query: { redirect: to.fullPath } })
  } else {
    next()
  }
})

export default router

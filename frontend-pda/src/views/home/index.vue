<template>
  <div class="home-page">
    <van-nav-bar title="仓储管理系统" />
    
    <div class="user-info">
      <van-icon name="user-circle-o" size="48" />
      <div class="user-detail">
        <p class="user-name">{{ userStore.userInfo?.name || '用户' }}</p>
        <p class="user-role">{{ userStore.userInfo?.roles?.join(', ') || '操作员' }}</p>
      </div>
    </div>
    
    <van-grid :column-num="3" :border="false" class="menu-grid">
      <van-grid-item
        v-for="item in menuItems"
        :key="item.path"
        :icon="item.icon"
        :text="item.title"
        @click="navigateTo(item.path)"
      />
    </van-grid>
    
    <div class="sync-status" v-if="appStore.hasOfflineData">
      <van-cell
        title="离线数据"
        :value="`${appStore.offlineQueueCount} 条待同步`"
        is-link
        @click="handleSync"
      />
    </div>
    
    <div class="logout-button">
      <van-button plain type="danger" block @click="handleLogout">
        退出登录
      </van-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { showConfirmDialog, showToast, showLoadingToast, closeToast } from 'vant'
import { useUserStore } from '@/stores/user'
import { useAppStore } from '@/stores/app'
import { logout } from '@/api/auth'
import { syncAllOperations } from '@/utils/sync'

const router = useRouter()
const userStore = useUserStore()
const appStore = useAppStore()

const menuItems = [
  { path: '/putaway', title: '扫码上架', icon: 'logistics' },
  { path: '/direct-ship', title: '直发出库', icon: 'send-gift-o' },
  { path: '/scan-outbound', title: '扫码出库', icon: 'tosend' },
  { path: '/pick', title: '扫码拣货', icon: 'shopping-cart-o' },
  { path: '/wave-pick', title: '波次拣货', icon: 'cluster-o' },
  { path: '/inventory', title: '扫码盘点', icon: 'orders-o' },
  { path: '/inventory-ops', title: '库存操作', icon: 'apps-o' },
  { path: '/exception', title: '异常上报', icon: 'warning-o' }
]

function navigateTo(path: string) {
  router.push(path)
}

async function handleSync() {
  if (!navigator.onLine) {
    showToast('当前处于离线状态，无法同步')
    return
  }
  
  showLoadingToast({
    message: '同步中...',
    forbidClick: true,
    duration: 0
  })
  
  try {
    const result = await syncAllOperations()
    closeToast()
    
    if (result.failed > 0) {
      showToast({
        message: `同步完成，${result.success} 成功，${result.failed} 失败`,
        type: 'fail'
      })
    } else {
      showToast({
        message: `同步完成，${result.success} 条数据已同步`,
        type: 'success'
      })
    }
  } catch (error) {
    closeToast()
    showToast({
      message: '同步失败',
      type: 'fail'
    })
  }
}

async function handleLogout() {
  try {
    await showConfirmDialog({
      title: '确认退出',
      message: '确定要退出登录吗？'
    })
    
    await logout()
    userStore.logout()
    router.push('/login')
  } catch {
    // 用户取消
  }
}
</script>

<style scoped>
.home-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.user-info {
  display: flex;
  align-items: center;
  padding: 20px;
  background: linear-gradient(135deg, #1989fa 0%, #07c160 100%);
  color: #fff;
}

.user-detail {
  margin-left: 12px;
}

.user-name {
  font-size: 18px;
  font-weight: 500;
}

.user-role {
  font-size: 12px;
  opacity: 0.8;
  margin-top: 4px;
}

.menu-grid {
  margin: 16px;
  background: #fff;
  border-radius: 8px;
}

.menu-grid :deep(.van-grid-item__content) {
  padding: 20px 8px;
}

.menu-grid :deep(.van-grid-item__icon) {
  font-size: 32px;
  color: #1989fa;
}

.menu-grid :deep(.van-grid-item__text) {
  margin-top: 8px;
  font-size: 13px;
}

.sync-status {
  margin: 16px;
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
}

.logout-button {
  margin: 16px;
}
</style>

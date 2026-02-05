<template>
  <div class="app-container">
    <!-- 离线状态提示 -->
    <div v-if="!appStore.isOnline" class="offline-indicator">
      离线模式 - 数据将在网络恢复后同步
      <span v-if="appStore.offlineQueueCount > 0">
        ({{ appStore.offlineQueueCount }} 条待同步)
      </span>
    </div>
    
    <router-view v-slot="{ Component }">
      <keep-alive :include="['Home']">
        <component :is="Component" />
      </keep-alive>
    </router-view>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useAppStore } from '@/stores/app'
import { initDB, getUnsyncedCount } from '@/utils/db'
import { initSyncListener } from '@/utils/sync'
import { initSpeech } from '@/utils/feedback'

const appStore = useAppStore()

onMounted(async () => {
  // 初始化数据库
  await initDB()
  
  // 初始化网络状态监听
  appStore.initNetworkListener()
  
  // 初始化同步监听
  initSyncListener()
  
  // 初始化语音合成
  initSpeech()
  
  // 更新离线队列计数
  const count = await getUnsyncedCount()
  appStore.setOfflineQueueCount(count)
})
</script>

<style>
.app-container {
  height: 100%;
  width: 100%;
}
</style>

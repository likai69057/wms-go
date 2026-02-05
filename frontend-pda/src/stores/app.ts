import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useAppStore = defineStore('app', () => {
  const isOnline = ref(navigator.onLine)
  const offlineQueueCount = ref(0)

  const hasOfflineData = computed(() => offlineQueueCount.value > 0)

  function setOnlineStatus(status: boolean) {
    isOnline.value = status
  }

  function setOfflineQueueCount(count: number) {
    offlineQueueCount.value = count
  }

  // 监听网络状态变化
  function initNetworkListener() {
    window.addEventListener('online', () => {
      setOnlineStatus(true)
    })
    window.addEventListener('offline', () => {
      setOnlineStatus(false)
    })
  }

  return {
    isOnline,
    offlineQueueCount,
    hasOfflineData,
    setOnlineStatus,
    setOfflineQueueCount,
    initNetworkListener
  }
})

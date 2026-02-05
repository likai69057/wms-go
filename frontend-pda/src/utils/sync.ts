/**
 * 离线数据同步工具
 */
import { post } from './request'
import {
  getUnsyncedOperations,
  markOperationSynced,
  clearSyncedOperations,
  getUnsyncedCount,
  type OfflineOperation
} from './db'
import { useAppStore } from '@/stores/app'

// 同步状态
let isSyncing = false

/**
 * 同步单个操作
 */
async function syncOperation(operation: OfflineOperation): Promise<boolean> {
  const apiMap: Record<OfflineOperation['type'], string> = {
    putaway: '/pda/putaway',
    pick: '/pda/pick',
    inventory: '/pda/inventory',
    transfer: '/pda/transfer',
    split: '/pda/split',
    exception: '/pda/exception'
  }

  const url = apiMap[operation.type]
  if (!url) {
    console.error('Unknown operation type:', operation.type)
    return false
  }

  try {
    await post(url, operation.data)
    return true
  } catch (error) {
    console.error('Sync operation failed:', error)
    return false
  }
}

/**
 * 同步所有离线操作
 */
export async function syncAllOperations(): Promise<{
  success: number
  failed: number
  conflicts: OfflineOperation[]
}> {
  if (isSyncing) {
    return { success: 0, failed: 0, conflicts: [] }
  }

  isSyncing = true
  const result = {
    success: 0,
    failed: 0,
    conflicts: [] as OfflineOperation[]
  }

  try {
    const operations = await getUnsyncedOperations()
    
    for (const operation of operations) {
      const success = await syncOperation(operation)
      
      if (success) {
        await markOperationSynced(operation.id!)
        result.success++
      } else {
        result.failed++
        result.conflicts.push(operation)
      }
    }

    // 清理已同步的操作
    await clearSyncedOperations()

    // 更新离线队列计数
    const appStore = useAppStore()
    const count = await getUnsyncedCount()
    appStore.setOfflineQueueCount(count)

  } finally {
    isSyncing = false
  }

  return result
}

/**
 * 检查并自动同步
 */
export async function checkAndSync(): Promise<void> {
  if (!navigator.onLine) {
    return
  }

  const count = await getUnsyncedCount()
  if (count > 0) {
    console.log(`Found ${count} unsynced operations, starting sync...`)
    const result = await syncAllOperations()
    console.log('Sync result:', result)
  }
}

/**
 * 初始化同步监听
 */
export function initSyncListener(): void {
  // 网络恢复时自动同步
  window.addEventListener('online', () => {
    console.log('Network restored, checking for unsynced data...')
    checkAndSync()
  })

  // 页面可见时检查同步
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible' && navigator.onLine) {
      checkAndSync()
    }
  })
}

/**
 * 更新离线队列计数
 */
export async function updateOfflineCount(): Promise<void> {
  const appStore = useAppStore()
  const count = await getUnsyncedCount()
  appStore.setOfflineQueueCount(count)
}

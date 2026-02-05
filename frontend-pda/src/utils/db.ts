import { openDB, type IDBPDatabase } from 'idb'

const DB_NAME = 'wms_pda_db'
const DB_VERSION = 1

export interface OfflineOperation {
  id?: number
  type: 'putaway' | 'pick' | 'inventory' | 'transfer' | 'split' | 'exception'
  data: Record<string, unknown>
  createdAt: number
  synced: boolean
}

export interface CachedData {
  key: string
  data: unknown
  expiredAt: number
}

let dbInstance: IDBPDatabase | null = null

/**
 * 初始化数据库
 */
export async function initDB(): Promise<IDBPDatabase> {
  if (dbInstance) {
    return dbInstance
  }

  dbInstance = await openDB(DB_NAME, DB_VERSION, {
    upgrade(db) {
      // 离线操作队列表
      if (!db.objectStoreNames.contains('offline_operations')) {
        const offlineStore = db.createObjectStore('offline_operations', {
          keyPath: 'id',
          autoIncrement: true
        })
        offlineStore.createIndex('type', 'type')
        offlineStore.createIndex('synced', 'synced')
        offlineStore.createIndex('createdAt', 'createdAt')
      }

      // 缓存数据表
      if (!db.objectStoreNames.contains('cached_data')) {
        const cacheStore = db.createObjectStore('cached_data', {
          keyPath: 'key'
        })
        cacheStore.createIndex('expiredAt', 'expiredAt')
      }
    }
  })

  return dbInstance
}

/**
 * 添加离线操作到队列
 */
export async function addOfflineOperation(
  type: OfflineOperation['type'],
  data: Record<string, unknown>
): Promise<number> {
  const db = await initDB()
  const operation: Omit<OfflineOperation, 'id'> = {
    type,
    data,
    createdAt: Date.now(),
    synced: false
  }
  const id = await db.add('offline_operations', operation)
  return id as number
}

/**
 * 获取所有未同步的离线操作
 */
export async function getUnsyncedOperations(): Promise<OfflineOperation[]> {
  const db = await initDB()
  return await db.getAllFromIndex('offline_operations', 'synced', IDBKeyRange.only(0))
}

/**
 * 获取未同步操作数量
 */
export async function getUnsyncedCount(): Promise<number> {
  const db = await initDB()
  const operations = await db.getAllFromIndex('offline_operations', 'synced', IDBKeyRange.only(0))
  return operations.length
}

/**
 * 标记操作为已同步
 */
export async function markOperationSynced(id: number): Promise<void> {
  const db = await initDB()
  const operation = await db.get('offline_operations', id)
  if (operation) {
    operation.synced = true
    await db.put('offline_operations', operation)
  }
}

/**
 * 删除已同步的操作
 */
export async function clearSyncedOperations(): Promise<void> {
  const db = await initDB()
  const tx = db.transaction('offline_operations', 'readwrite')
  const store = tx.objectStore('offline_operations')
  const index = store.index('synced')
  
  let cursor = await index.openCursor(IDBKeyRange.only(1))
  while (cursor) {
    await cursor.delete()
    cursor = await cursor.continue()
  }
  
  await tx.done
}

/**
 * 设置缓存数据
 */
export async function setCacheData(
  key: string,
  data: unknown,
  ttlSeconds: number = 3600
): Promise<void> {
  const db = await initDB()
  const cacheItem: CachedData = {
    key,
    data,
    expiredAt: Date.now() + ttlSeconds * 1000
  }
  await db.put('cached_data', cacheItem)
}

/**
 * 获取缓存数据
 */
export async function getCacheData<T>(key: string): Promise<T | null> {
  const db = await initDB()
  const item = await db.get('cached_data', key)
  
  if (!item) {
    return null
  }
  
  // 检查是否过期
  if (item.expiredAt < Date.now()) {
    await db.delete('cached_data', key)
    return null
  }
  
  return item.data as T
}

/**
 * 删除缓存数据
 */
export async function deleteCacheData(key: string): Promise<void> {
  const db = await initDB()
  await db.delete('cached_data', key)
}

/**
 * 清理过期缓存
 */
export async function clearExpiredCache(): Promise<void> {
  const db = await initDB()
  const tx = db.transaction('cached_data', 'readwrite')
  const store = tx.objectStore('cached_data')
  const index = store.index('expiredAt')
  const now = Date.now()
  
  let cursor = await index.openCursor(IDBKeyRange.upperBound(now))
  while (cursor) {
    await cursor.delete()
    cursor = await cursor.continue()
  }
  
  await tx.done
}

/**
 * 清空所有数据
 */
export async function clearAllData(): Promise<void> {
  const db = await initDB()
  await db.clear('offline_operations')
  await db.clear('cached_data')
}

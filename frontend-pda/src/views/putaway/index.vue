<template>
  <div class="putaway-page">
    <van-nav-bar
      title="扫码上架"
      left-arrow
      @click-left="router.back()"
    />
    
    <div class="scan-content">
      <!-- 当前库位信息 -->
      <van-cell-group inset title="当前库位">
        <van-cell
          v-if="currentLocation"
          :title="currentLocation.locationCode"
          :label="`${currentLocation.warehouseName} - ${currentLocation.zone}区`"
          icon="location-o"
        >
          <template #right-icon>
            <van-button size="small" type="primary" plain @click="clearLocation">
              切换库位
            </van-button>
          </template>
        </van-cell>
        <van-cell v-else title="请扫描库位层条码" icon="scan" />
      </van-cell-group>
      
      <!-- 扫码输入 -->
      <van-cell-group inset title="扫码">
        <van-field
          ref="scanInputRef"
          v-model="scanCode"
          placeholder="扫描或输入箱码"
          clearable
          autofocus
          @keyup.enter="handleScan"
        >
          <template #button>
            <van-button size="small" type="primary" @click="handleScan" :loading="scanning">
              添加
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 批量入库提示 -->
      <van-cell-group inset title="预分配批量入库" v-if="batchInboundInfo">
        <van-cell
          :title="`待入库: ${batchInboundInfo.boxCount} 箱`"
          label="将自动入库到直发区 (DS-00-00-00)"
          icon="orders-o"
        >
          <template #right-icon>
            <van-button size="small" type="warning" @click="confirmBatchInbound" :loading="batchInboundLoading">
              确认入库
            </van-button>
          </template>
        </van-cell>
      </van-cell-group>
      
      <!-- 待上架列表 -->
      <van-cell-group inset title="待上架列表" v-if="pendingItems.length > 0">
        <div class="pending-list-wrapper">
          <van-swipe-cell v-for="(item, index) in pendingItems" :key="item.boxCode">
            <van-cell
              :title="item.boxCode"
              :label="`${item.productName} ${item.productSpec ? '(' + item.productSpec + ')' : ''}`"
            >
              <template #value>
                <div class="record-value">
                  <span class="quantity">数量: {{ item.quantity }}</span>
                  <span class="batch">批次: {{ item.batchNo }}</span>
                </div>
              </template>
            </van-cell>
            <template #right>
              <van-button square type="danger" text="删除" @click="removePendingItem(index)" />
            </template>
          </van-swipe-cell>
        </div>
        
        <!-- 确认上架按钮 -->
        <div class="confirm-btn-wrapper">
          <van-button 
            type="primary" 
            block 
            :loading="confirming"
            @click="confirmPutaway"
          >
            确认上架 ({{ pendingItems.length }}箱)
          </van-button>
        </div>
      </van-cell-group>
      
      <!-- 上架统计 -->
      <van-cell-group inset title="上架统计" v-if="currentLocation">
        <van-cell title="本次上架箱数" :value="sessionStats.boxCount.toString()" />
        <van-cell title="本次上架数量" :value="sessionStats.totalQuantity.toString()" />
        <van-cell title="库位总箱数" :value="putawayStats.boxCount.toString()" />
        <van-cell title="库位总数量" :value="putawayStats.totalQuantity.toString()" />
      </van-cell-group>
      
      <!-- 已上架记录 -->
      <van-cell-group inset title="已上架记录" v-if="putawayRecords.length > 0">
        <div class="completed-list-wrapper">
          <van-cell
            v-for="(record, index) in putawayRecords"
            :key="index"
            :title="record.boxCode"
            :label="`${record.productName} ${record.productSpec ? '(' + record.productSpec + ')' : ''}`"
          >
            <template #value>
              <div class="record-value">
                <span class="quantity">数量: {{ record.quantity }}</span>
                <span class="batch">批次: {{ record.batchNo }}</span>
              </div>
            </template>
            <template #right-icon>
              <van-icon name="success" color="#07c160" />
            </template>
          </van-cell>
        </div>
      </van-cell-group>
      
      <!-- 空状态 -->
      <van-empty
        v-if="currentLocation && pendingItems.length === 0 && putawayRecords.length === 0 && !batchInboundInfo"
        description="请扫描箱码添加到待上架列表"
        image="search"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, showConfirmDialog } from 'vant'
import { scanLocation, scanBoxCode, batchPutaway, getLocationPutawayStats, batchInbound, type LocationInfo, type BoxCodeInfo } from '@/api/pda'
import { addOfflineOperation } from '@/utils'
import { updateOfflineCount } from '@/utils/sync'
import { scanSuccess, scanError, initSpeech } from '@/utils/feedback'

const router = useRouter()

const scanInputRef = ref<HTMLInputElement | null>(null)
const scanCode = ref('')
const scanning = ref(false)
const confirming = ref(false)
const currentLocation = ref<LocationInfo | null>(null)
const batchInboundLoading = ref(false)
const batchInboundInfo = ref<{ boxCodes: string[], boxCount: number, totalQuantity: number } | null>(null)

// 待上架列表
const pendingItems = ref<Array<{
  boxCode: string
  productName: string
  productSpec: string
  quantity: number
  batchNo: string
}>>([])

// 已上架记录
const putawayRecords = ref<Array<{
  boxCode: string
  productName: string
  productSpec: string
  quantity: number
  batchNo: string
}>>([])

// 库位统计
const putawayStats = ref({
  boxCount: 0,
  totalQuantity: 0
})

// 本次会话统计
const sessionStats = ref({
  boxCount: 0,
  totalQuantity: 0
})

onMounted(() => {
  initSpeech()
  focusScanInput()
})

function focusScanInput() {
  nextTick(() => {
    if (scanInputRef.value) {
      (scanInputRef.value as unknown as { focus: () => void }).focus()
    }
  })
}

function clearLocation() {
  if (pendingItems.value.length > 0) {
    showConfirmDialog({
      title: '提示',
      message: '待上架列表中还有未确认的箱码，确定要切换库位吗？'
    }).then(() => {
      doCleanLocation()
    }).catch(() => {
      // 取消
    })
  } else {
    doCleanLocation()
  }
}

function doCleanLocation() {
  currentLocation.value = null
  putawayStats.value.boxCount = 0
  putawayStats.value.totalQuantity = 0
  putawayRecords.value = []
  pendingItems.value = []
  sessionStats.value.boxCount = 0
  sessionStats.value.totalQuantity = 0
  batchInboundInfo.value = null
  focusScanInput()
}

async function handleScan() {
  if (!scanCode.value.trim() || scanning.value) {
    return
  }
  
  const code = scanCode.value.trim()
  scanCode.value = ''
  scanning.value = true
  
  try {
    // 检查是否是批量入库二维码（支持两种格式）
    if (code.startsWith('BATCH_INBOUND:') || code.includes('/batch-inbound?codes=')) {
      await handleBatchInboundScan(code)
      return
    }
    
    if (!currentLocation.value) {
      await handleLocationScan(code)
    } else {
      await handleBoxCodeScan(code)
    }
  } catch (error: unknown) {
    if (!navigator.onLine) {
      scanError('离线模式下请先联网扫描库位')
      showToast({
        message: '离线模式下请先联网',
        type: 'fail'
      })
    } else {
      const errorMessage = error instanceof Error ? error.message : '操作失败'
      scanError(errorMessage)
      showToast({
        message: errorMessage,
        type: 'fail'
      })
    }
  } finally {
    scanning.value = false
    focusScanInput()
  }
}

// 处理批量入库二维码扫描
async function handleBatchInboundScan(code: string) {
  let boxCodes: string[] = []
  
  // 支持两种格式：
  // 1. BATCH_INBOUND:boxCode1,boxCode2,...
  // 2. URL格式: http://xxx/batch-inbound?codes=boxCode1,boxCode2,...
  if (code.startsWith('BATCH_INBOUND:')) {
    const boxCodesStr = code.replace('BATCH_INBOUND:', '')
    boxCodes = boxCodesStr.split(',').filter(c => c.trim())
  } else if (code.includes('/batch-inbound?codes=')) {
    // URL格式，提取codes参数
    try {
      const url = new URL(code)
      const codesParam = url.searchParams.get('codes')
      if (codesParam) {
        boxCodes = codesParam.split(',').filter(c => c.trim())
      }
    } catch {
      // URL解析失败，尝试简单提取
      const match = code.match(/[?&]codes=([^&]+)/)
      if (match && match[1]) {
        boxCodes = match[1].split(',').filter(c => c.trim())
      }
    }
  }
  
  if (boxCodes.length === 0) {
    scanError('无效的批量入库二维码')
    showToast({
      message: '无效的批量入库二维码',
      type: 'fail'
    })
    return
  }
  
  // 设置批量入库信息
  batchInboundInfo.value = {
    boxCodes,
    boxCount: boxCodes.length,
    totalQuantity: 0 // 暂时不知道总数量
  }
  
  scanSuccess(`已识别 ${boxCodes.length} 个预分配箱码`)
  showToast({
    message: `已识别 ${boxCodes.length} 个预分配箱码，点击确认入库`,
    type: 'success'
  })
}

// 确认批量入库
async function confirmBatchInbound() {
  if (!batchInboundInfo.value || batchInboundInfo.value.boxCodes.length === 0) {
    showToast({
      message: '没有待入库的箱码',
      type: 'fail'
    })
    return
  }
  
  batchInboundLoading.value = true
  
  try {
    // 不传locationId，后端会自动使用直发区库位
    const res = await batchInbound({
      boxCodes: batchInboundInfo.value.boxCodes,
      locationId: 0
    })
    
    const result = res.data
    
    // 更新统计
    sessionStats.value.boxCount = result.successCount
    sessionStats.value.totalQuantity = result.totalQuantity
    
    // 清除批量入库信息
    batchInboundInfo.value = null
    
    if (result.failedCount > 0) {
      scanError(`部分入库失败`)
      showToast({
        message: `成功${result.successCount}箱，失败${result.failedCount}箱\n入库到: ${result.locationCode}`,
        type: 'fail'
      })
    } else {
      scanSuccess(`批量入库成功 ${result.successCount} 箱`)
      showToast({
        message: `批量入库成功 ${result.successCount} 箱\n入库到: ${result.locationCode}`,
        type: 'success'
      })
    }
  } catch (error: unknown) {
    const errorMessage = error instanceof Error ? error.message : '批量入库失败'
    scanError(errorMessage)
    showToast({
      message: errorMessage,
      type: 'fail'
    })
  } finally {
    batchInboundLoading.value = false
    focusScanInput()
  }
}

async function handleLocationScan(barcode: string) {
  const res = await scanLocation(barcode)
  currentLocation.value = res.data
  
  await loadLocationStats()
  
  scanSuccess('库位扫描成功')
  showToast({
    message: `已选择库位: ${currentLocation.value.locationCode}`,
    type: 'success'
  })
}

async function handleBoxCodeScan(boxCode: string) {
  if (!currentLocation.value) {
    scanError('请先扫描库位')
    showToast({
      message: '请先扫描库位层条码',
      type: 'fail'
    })
    return
  }
  
  // 检查是否已在待上架列表中
  if (pendingItems.value.some(item => item.boxCode === boxCode)) {
    scanError('箱码已添加')
    showToast({
      message: '该箱码已在待上架列表中',
      type: 'fail'
    })
    return
  }
  
  // 检查是否已上架
  if (putawayRecords.value.some(item => item.boxCode === boxCode)) {
    scanError('箱码已上架')
    showToast({
      message: '该箱码已上架',
      type: 'fail'
    })
    return
  }
  
  // 调用API获取箱码信息
  const res = await scanBoxCode(boxCode)
  const data: BoxCodeInfo = res.data
  
  // 检查箱码状态
  if (data.status === 'on_shelf') {
    scanError('箱码已上架')
    showToast({
      message: '该箱码已在库位上',
      type: 'fail'
    })
    return
  }
  
  if (data.status !== 'pending_inbound' && data.status !== 'pending_putaway') {
    scanError('箱码状态不正确')
    showToast({
      message: '箱码状态不正确，无法上架',
      type: 'fail'
    })
    return
  }
  
  // 添加到待上架列表
  pendingItems.value.unshift({
    boxCode: data.boxCode,
    productName: data.productName,
    productSpec: data.productSpec,
    quantity: data.quantity,
    batchNo: data.batchNo
  })
  
  scanSuccess(`已添加 ${data.productName}`)
  showToast({
    message: `已添加: ${data.productName}`,
    type: 'success'
  })
}

function removePendingItem(index: number) {
  const item = pendingItems.value[index]
  if (item) {
    pendingItems.value.splice(index, 1)
    showToast({
      message: `已移除: ${item.boxCode}`,
      type: 'success'
    })
  }
  focusScanInput()
}

async function confirmPutaway() {
  if (pendingItems.value.length === 0) {
    showToast({
      message: '请先扫描箱码',
      type: 'fail'
    })
    return
  }
  
  if (!currentLocation.value) {
    showToast({
      message: '请先选择库位',
      type: 'fail'
    })
    return
  }
  
  confirming.value = true
  
  try {
    const boxCodes = pendingItems.value.map(item => item.boxCode)
    
    if (!navigator.onLine) {
      // 离线模式：保存到本地
      for (const boxCode of boxCodes) {
        await addOfflineOperation('putaway', {
          locationId: currentLocation.value.locationId,
          locationCode: currentLocation.value.locationCode,
          boxCode
        })
      }
      await updateOfflineCount()
      
      // 移动到已上架记录
      const items = [...pendingItems.value]
      for (const item of items) {
        putawayRecords.value.unshift({
          ...item,
          productName: item.productName + ' (离线待同步)'
        })
      }
      
      // 重置本次统计，只显示这一批的数据
      sessionStats.value.boxCount = items.length
      sessionStats.value.totalQuantity = items.reduce((sum, item) => sum + item.quantity, 0)
      pendingItems.value = []
      
      scanSuccess('已保存离线数据')
      showToast({
        message: '已保存，网络恢复后自动同步',
        type: 'success'
      })
    } else {
      // 在线模式：调用批量上架API
      const res = await batchPutaway({
        locationId: currentLocation.value.locationId,
        boxCodes
      })
      
      const result = res.data
      
      // 重置本次统计，只显示这一批的数据
      sessionStats.value.boxCount = result.successCount
      sessionStats.value.totalQuantity = result.totalQuantity
      
      // 更新库位总统计
      putawayStats.value.boxCount += result.successCount
      putawayStats.value.totalQuantity += result.totalQuantity
      
      // 移动成功的到已上架记录
      for (const item of pendingItems.value) {
        if (!result.failedBoxCodes?.includes(item.boxCode)) {
          putawayRecords.value.unshift(item)
        }
      }
      
      // 保留失败的在待上架列表
      if (result.failedBoxCodes && result.failedBoxCodes.length > 0) {
        pendingItems.value = pendingItems.value.filter(
          item => result.failedBoxCodes!.includes(item.boxCode)
        )
        showToast({
          message: `成功${result.successCount}箱，失败${result.failedBoxCodes.length}箱`,
          type: 'fail'
        })
      } else {
        pendingItems.value = []
        scanSuccess(`上架成功 ${result.successCount} 箱`)
        showToast({
          message: `上架成功 ${result.successCount} 箱`,
          type: 'success'
        })
      }
    }
    
    // 保留最近20条记录
    if (putawayRecords.value.length > 20) {
      putawayRecords.value = putawayRecords.value.slice(0, 20)
    }
  } catch (error: unknown) {
    const errorMessage = error instanceof Error ? error.message : '上架失败'
    scanError(errorMessage)
    showToast({
      message: errorMessage,
      type: 'fail'
    })
  } finally {
    confirming.value = false
    focusScanInput()
  }
}

async function loadLocationStats() {
  if (!currentLocation.value) return
  
  try {
    const res = await getLocationPutawayStats(currentLocation.value.locationId)
    putawayStats.value.boxCount = res.data.boxCount
    putawayStats.value.totalQuantity = res.data.totalQuantity
  } catch {
    console.warn('Failed to load location stats')
  }
}
</script>

<style scoped>
.putaway-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.scan-content {
  padding: 12px 0;
}

.van-cell-group {
  margin-bottom: 12px;
}

.record-value {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  font-size: 12px;
}

.record-value .quantity {
  color: #1989fa;
  font-weight: 500;
}

.record-value .batch {
  color: #969799;
  margin-top: 2px;
}

.confirm-btn-wrapper {
  padding: 12px 16px;
}

.pending-list-wrapper {
  max-height: 120px;
  overflow-y: auto;
}

.completed-list-wrapper {
  max-height: 180px;
  overflow-y: auto;
}
</style>

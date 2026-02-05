<template>
  <div class="pick-page">
    <van-nav-bar
      :title="currentView === 'list' ? '扫码拣货' : '拣货任务'"
      left-arrow
      @click-left="handleBack"
    />
    
    <!-- 出库单列表视图 -->
    <div v-if="currentView === 'list'" class="list-view">
      <van-pull-refresh v-model="refreshing" @refresh="loadPendingOrders">
        <van-list
          v-model:loading="loading"
          :finished="true"
          finished-text="没有更多了"
        >
          <van-cell-group inset title="待拣货出库单">
            <van-cell
              v-for="order in pendingOrders"
              :key="order.id"
              :title="order.orderNo"
              :label="`${order.customerName} | ${order.salesOrderNo}`"
              is-link
              @click="selectOrder(order)"
            >
              <template #value>
                <van-tag :type="order.status === 'picking' ? 'warning' : 'primary'" size="medium">
                  {{ order.progress }}
                </van-tag>
              </template>
            </van-cell>
            <van-empty v-if="pendingOrders.length === 0" description="暂无待拣货出库单" />
          </van-cell-group>
        </van-list>
      </van-pull-refresh>
    </div>
    
    <!-- 拣货任务详情视图 -->
    <div v-else-if="currentView === 'tasks'" class="tasks-view">
      <!-- 出库单信息 -->
      <van-cell-group inset title="出库单信息">
        <van-cell title="出库单号" :value="currentOrder?.orderNo" />
        <van-cell title="客户" :value="currentOrder?.customerName" />
        <van-cell title="进度" :value="currentOrder?.progress" />
      </van-cell-group>
      
      <!-- 拣货任务列表 -->
      <van-cell-group inset title="拣货任务">
        <van-cell
          v-for="task in pickTasks"
          :key="task.itemId"
          :title="task.productName"
          :label="`${task.productCode}`"
          is-link
          @click="selectTask(task)"
        >
          <template #value>
            <span :class="{ 'completed': task.pickedQty >= task.requiredQty }">
              {{ task.pickedQty }}/{{ task.requiredQty }}
            </span>
          </template>
        </van-cell>
        <van-empty v-if="pickTasks.length === 0" description="暂无拣货任务" />
      </van-cell-group>
    </div>

    <!-- 拣货操作视图 -->
    <div v-else-if="currentView === 'pick'" class="pick-view">
      <!-- 当前任务信息 -->
      <van-cell-group inset title="当前任务">
        <van-cell title="成品" :value="currentTask?.productName" />
        <van-cell title="编码" :value="currentTask?.productCode" />
        <van-cell title="需求数量" :value="currentTask?.requiredQty" />
        <van-cell title="已拣数量" :value="currentTask?.pickedQty" />
        <van-cell title="剩余数量">
          <template #value>
            <span class="remaining-qty">{{ currentTask?.remainingQty }}</span>
          </template>
        </van-cell>
      </van-cell-group>
      
      <!-- 推荐箱码列表 (滚动窗口，默认显示第一条) -->
      <van-cell-group inset title="推荐箱码 (FIFO)">
        <div class="recommended-box-container">
          <div 
            v-if="currentTask?.recommendedBoxes?.length"
            class="recommended-box-scroll"
            :class="{ 'expanded': showAllBoxes }"
          >
            <van-cell
              v-for="(box, index) in currentTask?.recommendedBoxes"
              :key="box.boxCode"
              :title="box.boxCode"
              :label="`库位: ${box.locationCode} | 批次: ${box.batchNo}`"
              :class="{ 'first-box': index === 0 }"
              @click="selectRecommendedBox(box)"
            >
              <template #value>
                <div class="box-info">
                  <span>{{ box.quantity }}</span>
                  <van-tag v-if="box.isNearExpiry" type="warning">临期</van-tag>
                </div>
              </template>
            </van-cell>
          </div>
          <van-empty v-else description="暂无推荐箱码" />
          
          <!-- 展开/收起按钮 -->
          <div 
            v-if="currentTask && currentTask.recommendedBoxes && currentTask.recommendedBoxes.length > 1" 
            class="expand-toggle"
            @click="showAllBoxes = !showAllBoxes"
          >
            <span>{{ showAllBoxes ? '收起' : `展开更多 (${currentTask.recommendedBoxes.length - 1}条)` }}</span>
            <van-icon :name="showAllBoxes ? 'arrow-up' : 'arrow-down'" />
          </div>
        </div>
      </van-cell-group>
      
      <!-- 扫码输入 -->
      <van-cell-group inset title="扫码拣货">
        <!-- 连续扫码模式开关 -->
        <van-cell center title="连续扫码模式">
          <template #label>
            <span class="continuous-mode-tip">开启后扫码自动整箱拣货</span>
          </template>
          <template #right-icon>
            <van-switch v-model="continuousMode" />
          </template>
        </van-cell>
        <van-field
          ref="scanInputRef"
          v-model="scanCode"
          placeholder="扫描箱码"
          clearable
          :autofocus="true"
          @keyup.enter="handleScan"
        >
          <template #button>
            <van-button size="small" type="primary" @click="handleScan" :loading="submitting">
              {{ continuousMode ? '扫描' : '扫描' }}
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 扫描结果 (非连续模式下显示) -->
      <van-cell-group v-if="scannedBox && !continuousMode" inset title="扫描结果">
        <van-cell title="箱码" :value="scannedBox.boxCode" />
        <van-cell title="库位" :value="scannedBox.locationCode" />
        <van-cell title="可用数量" :value="scannedBox.quantity" />
        <van-cell title="批次号" :value="scannedBox.batchNo" />
        <van-cell v-if="scannedBox.expiryDate" title="有效期" :value="scannedBox.expiryDate" />
        
        <!-- 拣货数量输入 -->
        <van-field
          v-model.number="pickQuantity"
          type="digit"
          label="拣货数量"
          placeholder="输入拣货数量"
        />
        
        <!-- 整箱拣货开关 -->
        <van-cell center title="整箱拣货">
          <template #right-icon>
            <van-switch v-model="isFullBox" @change="handleFullBoxChange" />
          </template>
        </van-cell>
      </van-cell-group>
      
      <!-- 确认拣货按钮 (非连续模式下显示) -->
      <div v-if="scannedBox && !continuousMode" class="action-buttons">
        <van-button type="primary" block @click="confirmPick" :loading="submitting">
          确认拣货
        </van-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, showConfirmDialog, type FieldInstance } from 'vant'
import {
  getPendingOutboundOrders,
  getOutboundPickTasks,
  scanBoxCode,
  pick,
  type OutboundOrderListItem,
  type PickTask,
  type RecommendedBox,
  type BoxCodeInfo
} from '@/api/pda'
import { addOfflineOperation } from '@/utils'
import { updateOfflineCount } from '@/utils/sync'
import { scanSuccess, scanError, warning } from '@/utils/feedback'

const router = useRouter()

// 视图状态: list -> tasks -> pick
type ViewType = 'list' | 'tasks' | 'pick'
const currentView = ref<ViewType>('list')

// 列表数据
const pendingOrders = ref<OutboundOrderListItem[]>([])
const pickTasks = ref<PickTask[]>([])
const loading = ref(false)
const refreshing = ref(false)

// 当前选中
const currentOrder = ref<OutboundOrderListItem | null>(null)
const currentTask = ref<PickTask | null>(null)

// 扫码相关
const scanCode = ref('')
const scannedBox = ref<BoxCodeInfo | null>(null)
const pickQuantity = ref(0)
const isFullBox = ref(false)
const submitting = ref(false)
const showAllBoxes = ref(false)
const continuousMode = ref(true) // 默认开启连续扫码模式
const scanInputRef = ref<FieldInstance | null>(null)

onMounted(async () => {
  await loadPendingOrders()
})

// 加载待拣货出库单
async function loadPendingOrders() {
  refreshing.value = true
  try {
    const res = await getPendingOutboundOrders()
    pendingOrders.value = res.data
  } catch (error) {
    console.error('Failed to load pending orders:', error)
    showToast({ message: '加载失败', type: 'fail' })
  } finally {
    refreshing.value = false
  }
}

// 选择出库单
async function selectOrder(order: OutboundOrderListItem) {
  currentOrder.value = order
  loading.value = true
  try {
    const res = await getOutboundPickTasks(order.id)
    pickTasks.value = res.data
    currentView.value = 'tasks'
  } catch (error) {
    console.error('Failed to load pick tasks:', error)
    showToast({ message: '加载拣货任务失败', type: 'fail' })
  } finally {
    loading.value = false
  }
}

// 选择拣货任务
function selectTask(task: PickTask) {
  if (task.remainingQty <= 0) {
    showToast({ message: '该任务已完成拣货', type: 'text' })
    return
  }
  currentTask.value = task
  scannedBox.value = null
  scanCode.value = ''
  pickQuantity.value = 0
  isFullBox.value = false
  showAllBoxes.value = false
  currentView.value = 'pick'
  // 进入拣货视图后自动聚焦扫码输入框
  nextTick(() => {
    setTimeout(() => {
      scanInputRef.value?.focus()
    }, 100)
  })
}

// 选择推荐箱码
function selectRecommendedBox(box: RecommendedBox) {
  scanCode.value = box.boxCode
  handleScan()
}

// 处理扫码
async function handleScan() {
  if (!scanCode.value.trim() || !currentTask.value || submitting.value) {
    return
  }
  
  const code = scanCode.value.trim()
  
  try {
    const res = await scanBoxCode(code)
    const boxInfo = res.data
    
    // 验证成品是否匹配
    if (boxInfo.productId !== currentTask.value.productId) {
      warning('成品不匹配')
      showToast({ message: '箱码成品与任务不匹配', type: 'fail' })
      scanCode.value = ''
      focusScanInput()
      return
    }
    
    // 验证箱码状态
    if (boxInfo.status !== 'on_shelf') {
      warning('状态异常')
      showToast({ message: '箱码不在货架上', type: 'fail' })
      scanCode.value = ''
      focusScanInput()
      return
    }
    
    if (boxInfo.isFrozen) {
      warning('已冻结')
      showToast({ message: '箱码已冻结', type: 'fail' })
      scanCode.value = ''
      focusScanInput()
      return
    }
    
    if (boxInfo.qualityStatus !== 'good') {
      warning('质量异常')
      showToast({ message: '箱码质量状态异常', type: 'fail' })
      scanCode.value = ''
      focusScanInput()
      return
    }
    
    // 连续扫码模式：自动整箱拣货
    if (continuousMode.value) {
      scanSuccess('扫码成功')
      // 计算拣货数量（整箱或剩余需求的较小值）
      const qty = Math.min(boxInfo.quantity, currentTask.value.remainingQty)
      const fullBox = boxInfo.quantity <= currentTask.value.remainingQty
      
      // 直接执行拣货
      await executePick(boxInfo, qty, fullBox)
    } else {
      // 普通模式：显示扫描结果，等待确认
      scannedBox.value = boxInfo
      pickQuantity.value = Math.min(boxInfo.quantity, currentTask.value.remainingQty)
      isFullBox.value = boxInfo.quantity <= currentTask.value.remainingQty
      scanSuccess('扫码成功')
    }
  } catch (error) {
    scanError('扫码失败')
    showToast({ message: '箱码不存在或无法识别', type: 'fail' })
    scanCode.value = ''
    focusScanInput()
  }
}

// 聚焦扫码输入框
function focusScanInput() {
  nextTick(() => {
    scanInputRef.value?.focus()
  })
}

// 执行拣货操作
async function executePick(boxInfo: BoxCodeInfo, qty: number, fullBox: boolean) {
  if (!currentOrder.value || !currentTask.value) {
    return
  }
  
  submitting.value = true
  try {
    const res = await pick({
      outboundOrderId: currentOrder.value.id,
      outboundItemId: currentTask.value.itemId,
      boxCode: boxInfo.boxCode,
      quantity: qty,
      isFullBox: fullBox
    })
    
    scanSuccess('拣货成功')
    showToast({ message: `已拣 ${res.data.pickedQuantity}`, type: 'success', duration: 1000 })
    
    // 更新任务进度
    currentTask.value.pickedQty += res.data.pickedQuantity
    currentTask.value.remainingQty = res.data.remainingQty
    
    // 更新出库单进度
    if (currentOrder.value) {
      currentOrder.value.pickedQuantity += res.data.pickedQuantity
      const total = currentOrder.value.totalQuantity
      const picked = currentOrder.value.pickedQuantity
      currentOrder.value.progress = total > 0 ? `${Math.round(picked / total * 100)}%` : '0%'
    }
    
    // 重置扫码状态
    scannedBox.value = null
    scanCode.value = ''
    pickQuantity.value = 0
    isFullBox.value = false
    
    // 如果任务完成
    if (currentTask.value.remainingQty <= 0) {
      await showConfirmDialog({
        title: '任务完成',
        message: '该成品拣货已完成，是否继续下一个任务？',
        confirmButtonText: '继续',
        cancelButtonText: '返回'
      }).then(() => {
        if (currentOrder.value) {
          selectOrder(currentOrder.value)
        }
      }).catch(() => {
        currentView.value = 'tasks'
      })
    } else {
      // 连续模式下自动聚焦输入框
      if (continuousMode.value) {
        focusScanInput()
      }
    }
  } catch (error) {
    if (!navigator.onLine && currentOrder.value && currentTask.value) {
      // 离线保存
      await addOfflineOperation('pick', {
        outboundOrderId: currentOrder.value.id,
        outboundItemId: currentTask.value.itemId,
        boxCode: boxInfo.boxCode,
        quantity: qty,
        isFullBox: fullBox
      })
      await updateOfflineCount()
      
      scanSuccess('已保存离线数据')
      showToast({ message: '已保存，网络恢复后自动同步', type: 'success' })
      
      scannedBox.value = null
      scanCode.value = ''
      
      if (continuousMode.value) {
        focusScanInput()
      }
    } else {
      scanError('拣货失败')
      const errMsg = (error as Error).message || '拣货失败'
      showToast({ message: errMsg, type: 'fail' })
      scanCode.value = ''
      focusScanInput()
    }
  } finally {
    submitting.value = false
  }
}

// 整箱拣货开关变化
function handleFullBoxChange(val: boolean) {
  if (val && scannedBox.value) {
    pickQuantity.value = scannedBox.value.quantity
  }
}

// 确认拣货 (非连续模式)
async function confirmPick() {
  if (!currentOrder.value || !currentTask.value || !scannedBox.value) {
    return
  }
  
  if (pickQuantity.value <= 0) {
    showToast({ message: '请输入拣货数量', type: 'fail' })
    return
  }
  
  if (pickQuantity.value > scannedBox.value.quantity) {
    showToast({ message: '拣货数量不能超过箱码数量', type: 'fail' })
    return
  }
  
  await executePick(scannedBox.value, pickQuantity.value, isFullBox.value)
}

// 返回处理
function handleBack() {
  if (currentView.value === 'pick') {
    currentView.value = 'tasks'
    scannedBox.value = null
    scanCode.value = ''
  } else if (currentView.value === 'tasks') {
    currentView.value = 'list'
    currentOrder.value = null
    pickTasks.value = []
  } else {
    router.back()
  }
}
</script>


<style scoped>
.pick-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.list-view,
.tasks-view,
.pick-view {
  padding: 12px 0;
}

.van-cell-group {
  margin-bottom: 12px;
}

.completed {
  color: #07c160;
}

.remaining-qty {
  color: #ee0a24;
  font-weight: bold;
}

.box-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.action-buttons {
  padding: 16px;
}

/* 推荐箱码滚动窗口样式 */
.recommended-box-container {
  position: relative;
}

.recommended-box-scroll {
  max-height: 100px; /* 默认只显示一条的高度 */
  overflow: hidden;
  transition: max-height 0.3s ease;
}

.recommended-box-scroll.expanded {
  max-height: 350px; /* 展开后最多显示5条 */
  overflow-y: auto;
}

.recommended-box-scroll .first-box {
  background-color: #e8f4ff;
}

.expand-toggle {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 10px;
  color: #1989fa;
  font-size: 14px;
  cursor: pointer;
  border-top: 1px solid #ebedf0;
}

.expand-toggle:active {
  background-color: #f2f3f5;
}

/* 连续扫码模式提示 */
.continuous-mode-tip {
  font-size: 12px;
  color: #969799;
}
</style>

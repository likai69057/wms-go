<template>
  <div class="wave-pick-page">
    <van-nav-bar
      :title="navTitle"
      left-arrow
      @click-left="handleBack"
    />
    
    <!-- 波次列表视图 -->
    <div v-if="currentView === 'list'" class="list-view">
      <van-pull-refresh v-model="refreshing" @refresh="loadPendingWaves">
        <van-list
          v-model:loading="loading"
          :finished="true"
          finished-text="没有更多了"
        >
          <van-cell-group inset title="待拣货波次">
            <van-cell
              v-for="wave in pendingWaves"
              :key="wave.id"
              :title="wave.waveNo"
              :label="`${wave.totalOrders}个出库单 | ${wave.totalItems}个明细`"
              is-link
              @click="selectWave(wave)"
            >
              <template #value>
                <van-tag :type="wave.status === 'picking' ? 'warning' : 'primary'" size="medium">
                  {{ wave.progress }}
                </van-tag>
              </template>
            </van-cell>
            <van-empty v-if="pendingWaves.length === 0" description="暂无待拣货波次" />
          </van-cell-group>
        </van-list>
      </van-pull-refresh>
    </div>
    
    <!-- 波次拣货任务视图 -->
    <div v-else-if="currentView === 'tasks'" class="tasks-view">
      <!-- 波次信息 -->
      <van-cell-group inset title="波次信息">
        <van-cell title="波次号" :value="currentWave?.waveNo" />
        <van-cell title="出库单数" :value="currentWave?.totalOrders" />
        <van-cell title="进度" :value="currentWave?.progress" />
      </van-cell-group>
      
      <!-- 开始拣货按钮 -->
      <div v-if="currentWave?.status === 'pending'" class="action-buttons">
        <van-button type="primary" block @click="handleStartWave" :loading="submitting">
          开始拣货
        </van-button>
      </div>
      
      <!-- 拣货任务列表 (按成品合并) -->
      <van-cell-group v-if="currentWave?.status === 'picking'" inset title="拣货任务 (按成品合并)">
        <van-cell
          v-for="task in waveTasks"
          :key="task.productId"
          :title="task.productName"
          :label="`${task.productCode} | ${task.orderItems.length}个出库单`"
          is-link
          @click="selectTask(task)"
        >
          <template #value>
            <span :class="{ 'completed': task.remainingQty <= 0 }">
              {{ task.totalPickedQty }}/{{ task.totalRequiredQty }}
            </span>
          </template>
        </van-cell>
        <van-empty v-if="waveTasks.length === 0" description="暂无拣货任务" />
      </van-cell-group>
      
      <!-- 完成波次按钮 -->
      <div v-if="currentWave?.status === 'picking' && allTasksCompleted" class="action-buttons">
        <van-button type="success" block @click="handleCompleteWave" :loading="submitting">
          完成波次
        </van-button>
      </div>
    </div>

    <!-- 拣货操作视图 -->
    <div v-else-if="currentView === 'pick'" class="pick-view">
      <!-- 当前任务信息 -->
      <van-cell-group inset title="当前任务">
        <van-cell title="成品" :value="currentTask?.productName" />
        <van-cell title="编码" :value="currentTask?.productCode" />
        <van-cell title="总需求" :value="currentTask?.totalRequiredQty" />
        <van-cell title="已拣数量" :value="currentTask?.totalPickedQty" />
        <van-cell title="剩余数量">
          <template #value>
            <span class="remaining-qty">{{ currentTask?.remainingQty }}</span>
          </template>
        </van-cell>
      </van-cell-group>
      
      <!-- 关联出库单明细 -->
      <van-cell-group inset title="关联出库单">
        <van-cell
          v-for="item in currentTask?.orderItems"
          :key="item.outboundItemId"
          :title="item.outboundOrderNo"
          :label="`明细ID: ${item.outboundItemId}`"
          :class="{ 'selected-item': selectedOrderItem?.outboundItemId === item.outboundItemId }"
          @click="selectOrderItem(item)"
        >
          <template #value>
            <span :class="{ 'completed': item.remainingQty <= 0 }">
              {{ item.pickedQty }}/{{ item.requiredQty }}
            </span>
          </template>
        </van-cell>
      </van-cell-group>
      
      <!-- 推荐箱码列表 -->
      <van-cell-group inset title="推荐箱码 (FIFO)">
        <van-cell
          v-for="box in currentTask?.recommendedBoxes"
          :key="box.boxCode"
          :title="box.boxCode"
          :label="`库位: ${box.locationCode} | 批次: ${box.batchNo}`"
          @click="selectRecommendedBox(box)"
        >
          <template #value>
            <div class="box-info">
              <span>{{ box.quantity }}</span>
              <van-tag v-if="box.isNearExpiry" type="warning">临期</van-tag>
            </div>
          </template>
        </van-cell>
        <van-empty v-if="!currentTask?.recommendedBoxes?.length" description="暂无推荐箱码" />
      </van-cell-group>
      
      <!-- 扫码输入 -->
      <van-cell-group inset title="扫码拣货">
        <van-field
          v-model="scanCode"
          placeholder="扫描箱码"
          clearable
          autofocus
          @keyup.enter="handleScan"
        >
          <template #button>
            <van-button size="small" type="primary" @click="handleScan">
              扫描
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 扫描结果 -->
      <van-cell-group v-if="scannedBox" inset title="扫描结果">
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
      
      <!-- 确认拣货按钮 -->
      <div v-if="scannedBox && selectedOrderItem" class="action-buttons">
        <van-button type="primary" block @click="confirmPick" :loading="submitting">
          确认拣货
        </van-button>
      </div>
      <div v-else-if="scannedBox && !selectedOrderItem" class="action-buttons">
        <van-button type="warning" block disabled>
          请先选择出库单明细
        </van-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, showConfirmDialog } from 'vant'
import {
  getPendingWaves,
  getWavePickTasks,
  startWave,
  completeWave,
  scanBoxCode,
  wavePick,
  type PickWaveListItem,
  type WavePickTask,
  type WavePickOrderItem,
  type RecommendedBox,
  type BoxCodeInfo
} from '@/api/pda'
import { scanSuccess, scanError, warning } from '@/utils/feedback'

const router = useRouter()

// 视图状态
type ViewType = 'list' | 'tasks' | 'pick'
const currentView = ref<ViewType>('list')

// 列表数据
const pendingWaves = ref<PickWaveListItem[]>([])
const waveTasks = ref<WavePickTask[]>([])
const loading = ref(false)
const refreshing = ref(false)
const submitting = ref(false)

// 当前选中
const currentWave = ref<PickWaveListItem | null>(null)
const currentTask = ref<WavePickTask | null>(null)
const selectedOrderItem = ref<WavePickOrderItem | null>(null)

// 扫码相关
const scanCode = ref('')
const scannedBox = ref<BoxCodeInfo | null>(null)
const pickQuantity = ref(0)
const isFullBox = ref(false)

// 计算属性
const navTitle = computed(() => {
  if (currentView.value === 'list') return '波次拣货'
  if (currentView.value === 'tasks') return currentWave.value?.waveNo || '波次详情'
  return currentTask.value?.productName || '拣货'
})

const allTasksCompleted = computed(() => {
  return waveTasks.value.every(task => task.remainingQty <= 0)
})

onMounted(async () => {
  await loadPendingWaves()
})

// 加载待拣货波次
async function loadPendingWaves() {
  refreshing.value = true
  try {
    const res = await getPendingWaves()
    pendingWaves.value = res.data
  } catch (error) {
    console.error('Failed to load pending waves:', error)
    showToast({ message: '加载失败', type: 'fail' })
  } finally {
    refreshing.value = false
  }
}

// 选择波次
async function selectWave(wave: PickWaveListItem) {
  currentWave.value = wave
  loading.value = true
  try {
    if (wave.status === 'picking') {
      const res = await getWavePickTasks(wave.id)
      waveTasks.value = res.data
    } else {
      waveTasks.value = []
    }
    currentView.value = 'tasks'
  } catch (error) {
    console.error('Failed to load wave tasks:', error)
    showToast({ message: '加载拣货任务失败', type: 'fail' })
  } finally {
    loading.value = false
  }
}

// 开始波次拣货
async function handleStartWave() {
  if (!currentWave.value) return
  
  submitting.value = true
  try {
    await startWave(currentWave.value.id)
    showToast({ message: '开始拣货', type: 'success' })
    
    // 更新状态并加载任务
    currentWave.value.status = 'picking'
    currentWave.value.statusText = '拣货中'
    
    const res = await getWavePickTasks(currentWave.value.id)
    waveTasks.value = res.data
  } catch (error) {
    const errMsg = (error as Error).message || '操作失败'
    showToast({ message: errMsg, type: 'fail' })
  } finally {
    submitting.value = false
  }
}

// 完成波次
async function handleCompleteWave() {
  if (!currentWave.value) return
  
  try {
    await showConfirmDialog({
      title: '确认完成',
      message: '确定要完成该波次吗？'
    })
    
    submitting.value = true
    await completeWave(currentWave.value.id)
    showToast({ message: '波次已完成', type: 'success' })
    
    // 返回列表并刷新
    currentView.value = 'list'
    currentWave.value = null
    waveTasks.value = []
    await loadPendingWaves()
  } catch (error) {
    if ((error as Error).message !== 'cancel') {
      const errMsg = (error as Error).message || '操作失败'
      showToast({ message: errMsg, type: 'fail' })
    }
  } finally {
    submitting.value = false
  }
}

// 选择拣货任务
function selectTask(task: WavePickTask) {
  if (task.remainingQty <= 0) {
    showToast({ message: '该任务已完成拣货', type: 'text' })
    return
  }
  currentTask.value = task
  // 自动选择第一个未完成的出库单明细
  selectedOrderItem.value = task.orderItems.find(item => item.remainingQty > 0) || null
  scannedBox.value = null
  scanCode.value = ''
  pickQuantity.value = 0
  isFullBox.value = false
  currentView.value = 'pick'
}

// 选择出库单明细
function selectOrderItem(item: WavePickOrderItem) {
  if (item.remainingQty <= 0) {
    showToast({ message: '该明细已完成拣货', type: 'text' })
    return
  }
  selectedOrderItem.value = item
}

// 选择推荐箱码
function selectRecommendedBox(box: RecommendedBox) {
  scanCode.value = box.boxCode
  handleScan()
}

// 处理扫码
async function handleScan() {
  if (!scanCode.value.trim() || !currentTask.value) {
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
      return
    }
    
    // 验证箱码状态
    if (boxInfo.status !== 'on_shelf') {
      warning('状态异常')
      showToast({ message: '箱码不在货架上', type: 'fail' })
      return
    }
    
    if (boxInfo.isFrozen) {
      warning('已冻结')
      showToast({ message: '箱码已冻结', type: 'fail' })
      return
    }
    
    if (boxInfo.qualityStatus !== 'good') {
      warning('质量异常')
      showToast({ message: '箱码质量状态异常', type: 'fail' })
      return
    }
    
    scannedBox.value = boxInfo
    
    // 计算默认拣货数量
    const maxQty = selectedOrderItem.value 
      ? Math.min(boxInfo.quantity, selectedOrderItem.value.remainingQty)
      : Math.min(boxInfo.quantity, currentTask.value.remainingQty)
    pickQuantity.value = maxQty
    isFullBox.value = boxInfo.quantity <= maxQty
    
    scanSuccess('扫码成功')
  } catch (error) {
    scanError('扫码失败')
    showToast({ message: '箱码不存在或无法识别', type: 'fail' })
  }
}

// 整箱拣货开关变化
function handleFullBoxChange(val: boolean) {
  if (val && scannedBox.value) {
    pickQuantity.value = scannedBox.value.quantity
  }
}

// 确认拣货
async function confirmPick() {
  if (!currentWave.value || !currentTask.value || !scannedBox.value || !selectedOrderItem.value) {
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
  
  submitting.value = true
  try {
    const res = await wavePick({
      waveId: currentWave.value.id,
      outboundItemId: selectedOrderItem.value.outboundItemId,
      boxCode: scannedBox.value.boxCode,
      quantity: pickQuantity.value,
      isFullBox: isFullBox.value
    })
    
    scanSuccess('拣货成功')
    showToast({ message: res.data.message, type: 'success' })
    
    // 更新任务进度
    currentTask.value.totalPickedQty += res.data.pickedQuantity
    currentTask.value.remainingQty -= res.data.pickedQuantity
    
    // 更新出库单明细进度
    selectedOrderItem.value.pickedQty += res.data.pickedQuantity
    selectedOrderItem.value.remainingQty = res.data.remainingQty
    
    // 更新波次进度
    currentWave.value.progress = res.data.waveProgress
    currentWave.value.pickedQuantity += res.data.pickedQuantity
    
    // 重置扫码状态
    scannedBox.value = null
    scanCode.value = ''
    pickQuantity.value = 0
    isFullBox.value = false
    
    // 如果当前明细完成，自动选择下一个
    if (selectedOrderItem.value.remainingQty <= 0) {
      const nextItem = currentTask.value.orderItems.find(item => item.remainingQty > 0)
      if (nextItem) {
        selectedOrderItem.value = nextItem
        showToast({ message: '已切换到下一个出库单', type: 'text' })
      }
    }
    
    // 如果任务完成，提示并返回任务列表
    if (currentTask.value.remainingQty <= 0) {
      await showConfirmDialog({
        title: '任务完成',
        message: '该成品拣货已完成，是否继续下一个任务？',
        confirmButtonText: '继续',
        cancelButtonText: '返回'
      }).then(() => {
        // 刷新任务列表
        if (currentWave.value) {
          selectWave(currentWave.value)
        }
      }).catch(() => {
        currentView.value = 'tasks'
      })
    }
  } catch (error) {
    scanError('拣货失败')
    const errMsg = (error as Error).message || '拣货失败'
    showToast({ message: errMsg, type: 'fail' })
  } finally {
    submitting.value = false
  }
}

// 返回处理
function handleBack() {
  if (currentView.value === 'pick') {
    currentView.value = 'tasks'
    scannedBox.value = null
    scanCode.value = ''
    selectedOrderItem.value = null
  } else if (currentView.value === 'tasks') {
    currentView.value = 'list'
    currentWave.value = null
    waveTasks.value = []
  } else {
    router.back()
  }
}
</script>

<style scoped>
.wave-pick-page {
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

.selected-item {
  background-color: #e6f7ff;
}
</style>

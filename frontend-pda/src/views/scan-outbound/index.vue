<template>
  <div class="scan-outbound-page">
    <van-nav-bar
      :title="currentView === 'scan' ? '扫码出库' : '生成结果'"
      left-arrow
      @click-left="handleBack"
    >
      <template v-if="currentView === 'scan' && session" #right>
        <van-icon name="delete-o" size="20" @click="handleClearSession" />
      </template>
    </van-nav-bar>

    <!-- 扫码视图 -->
    <div v-if="currentView === 'scan'" class="scan-view">
      <!-- 会话状态 -->
      <van-cell-group v-if="!session" inset>
        <van-cell center>
          <template #title>
            <span class="no-session-text">点击开始新的扫码出库会话</span>
          </template>
          <template #right-icon>
            <van-button type="primary" size="small" @click="startSession" :loading="starting">
              开始扫码
            </van-button>
          </template>
        </van-cell>
      </van-cell-group>

      <!-- 扫码输入 -->
      <van-cell-group v-if="session" inset title="扫描箱码">
        <van-field
          ref="scanInputRef"
          v-model="scanCode"
          placeholder="扫描箱码"
          clearable
          :autofocus="true"
          @keyup.enter="handleScan"
        >
          <template #button>
            <van-button size="small" type="primary" @click="handleScan" :loading="scanning">
              扫描
            </van-button>
          </template>
        </van-field>
      </van-cell-group>

      <!-- 汇总统计 -->
      <van-cell-group v-if="session && scannedBoxes.length > 0" inset title="扫码汇总">
        <van-grid :column-num="4" :border="false">
          <van-grid-item>
            <div class="stat-value">{{ summary.totalBoxes }}</div>
            <div class="stat-label">箱数</div>
          </van-grid-item>
          <van-grid-item>
            <div class="stat-value">{{ summary.totalQuantity }}</div>
            <div class="stat-label">总数量</div>
          </van-grid-item>
          <van-grid-item>
            <div class="stat-value">{{ summary.customerCount }}</div>
            <div class="stat-label">客户数</div>
          </van-grid-item>
          <van-grid-item>
            <div class="stat-value">{{ summary.productCount }}</div>
            <div class="stat-label">产品数</div>
          </van-grid-item>
        </van-grid>
      </van-cell-group>

      <!-- 已扫描列表 -->
      <van-cell-group v-if="session" inset title="已扫描箱码">
        <div class="scanned-list-wrapper">
          <van-swipe-cell v-for="box in scannedBoxes" :key="box.boxCode">
            <van-cell
              :title="box.boxCode"
              :label="`${box.productCode} - ${box.productName}`"
              @click="showBoxDetail(box)"
            >
              <template #value>
                <div class="box-value">
                  <span class="quantity">{{ box.quantity }}</span>
                  <van-tag v-if="box.matchedOrder" type="primary">{{ box.matchedOrder.customerName }}</van-tag>
                </div>
              </template>
            </van-cell>
            <template #right>
              <van-button
                square
                type="danger"
                text="删除"
                class="delete-button"
                @click="handleRemoveBox(box.boxCode)"
              />
            </template>
          </van-swipe-cell>
        </div>
        <van-empty v-if="scannedBoxes.length === 0" description="暂无扫描记录" />
      </van-cell-group>

      <!-- 生成出库单按钮 -->
      <div v-if="session && scannedBoxes.length > 0" class="action-buttons">
        <van-button type="primary" block @click="handleGenerate" :loading="generating">
          生成出库单 ({{ summary.customerCount }} 个客户)
        </van-button>
      </div>
    </div>

    <!-- 生成结果视图 -->
    <div v-else-if="currentView === 'result'" class="result-view">
      <van-cell-group inset title="生成结果">
        <van-cell
          v-for="order in generatedOrders"
          :key="order.orderId"
          :title="order.orderNo"
          :label="order.customerName"
        >
          <template #value>
            <div class="order-value">
              <span>{{ order.itemCount }} 项</span>
              <span>{{ order.totalQuantity }} 件</span>
            </div>
          </template>
        </van-cell>
      </van-cell-group>

      <div class="action-buttons">
        <van-button type="primary" block @click="handleNewSession">
          继续扫码
        </van-button>
      </div>
    </div>

    <!-- 箱码详情弹窗 -->
    <van-popup v-model:show="showDetail" position="bottom" round style="height: 60%">
      <div class="detail-popup">
        <div class="detail-header">
          <span>箱码详情</span>
          <van-icon name="cross" @click="showDetail = false" />
        </div>
        <van-cell-group v-if="detailBox" inset>
          <van-cell title="箱码" :value="detailBox.boxCode" />
          <van-cell title="产品编码" :value="detailBox.productCode" />
          <van-cell title="产品名称" :value="detailBox.productName" />
          <van-cell title="数量" :value="detailBox.quantity" />
          <van-cell title="批次号" :value="detailBox.batchNo || '-'" />
          <van-cell title="库位" :value="detailBox.locationCode || '-'" />
          <van-cell title="客户" :value="detailBox.matchedOrder?.customerName || '-'" />
        </van-cell-group>
        <van-cell-group v-if="detailBox?.matchedOrder" inset title="匹配订单">
          <van-cell
            :title="detailBox.matchedOrder.salesOrderNo"
            :label="`PO: ${detailBox.matchedOrder.customerPo || '-'}`"
          >
            <template #value>
              <span>{{ detailBox.matchedOrder.pendingQuantity }} 件待出</span>
            </template>
          </van-cell>
        </van-cell-group>
      </div>
    </van-popup>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { showSuccessToast, showFailToast, showConfirmDialog, type FieldInstance } from 'vant'
import {
  createSession,
  getSession,
  closeSession,
  scanBox,
  removeBox,
  generateOrders,
  calculateSummary,
  type ScanSession,
  type ScannedBoxInfo,
  type GeneratedOrder
} from '@/api/scanSession'
import { scanSuccess, scanError } from '@/utils/feedback'

const router = useRouter()

type ViewType = 'scan' | 'result'
const currentView = ref<ViewType>('scan')

const session = ref<ScanSession | null>(null)
const scannedBoxes = ref<ScannedBoxInfo[]>([])
const generatedOrders = ref<GeneratedOrder[]>([])

const scanCode = ref('')
const scanInputRef = ref<FieldInstance | null>(null)

const starting = ref(false)
const scanning = ref(false)
const generating = ref(false)

const showDetail = ref(false)
const detailBox = ref<ScannedBoxInfo | null>(null)

const summary = computed(() => calculateSummary(scannedBoxes.value))

onMounted(() => {
  // 尝试恢复会话
  const savedSessionId = localStorage.getItem('scan_session_id')
  if (savedSessionId) {
    restoreSession(savedSessionId)
  }
})

onUnmounted(() => {
  // 保存会话ID以便恢复
  if (session.value) {
    localStorage.setItem('scan_session_id', session.value.sessionId)
  }
})

async function restoreSession(sessionId: string) {
  try {
    const res = await getSession(sessionId)
    if (res.data.status === 'active') {
      session.value = res.data
      scannedBoxes.value = res.data.scannedBoxes || []
      focusScanInput()
    } else {
      localStorage.removeItem('scan_session_id')
    }
  } catch {
    localStorage.removeItem('scan_session_id')
  }
}

async function startSession() {
  starting.value = true
  try {
    const res = await createSession()
    session.value = res.data
    scannedBoxes.value = []
    localStorage.setItem('scan_session_id', res.data.sessionId)
    focusScanInput()
    showSuccessToast('会话已创建')
  } catch (error) {
    showFailToast('创建会话失败')
  } finally {
    starting.value = false
  }
}

async function handleScan() {
  if (!session.value || !scanCode.value.trim() || scanning.value) return

  const code = scanCode.value.trim()
  scanning.value = true

  try {
    const res = await scanBox(session.value.sessionId, code)
    
    if (res.data.success) {
      if (res.data.scannedBox) {
        scannedBoxes.value.unshift(res.data.scannedBox)
        scanSuccess('扫码成功')
        showSuccessToast(res.data.message)
      }
    } else {
      scanError('扫码失败')
      showFailToast(res.data.message)
    }
  } catch (error) {
    scanError('扫码失败')
    const errMsg = (error as Error).message || '扫码失败'
    showFailToast(errMsg)
  } finally {
    scanning.value = false
    scanCode.value = ''
    focusScanInput()
  }
}

async function handleRemoveBox(boxCode: string) {
  if (!session.value) return

  try {
    await removeBox(session.value.sessionId, boxCode)
    scannedBoxes.value = scannedBoxes.value.filter(b => b.boxCode !== boxCode)
    showSuccessToast('已移除')
  } catch (error) {
    showFailToast('移除失败')
  }
}

async function handleGenerate() {
  if (!session.value || scannedBoxes.value.length === 0) return

  try {
    await showConfirmDialog({
      title: '确认生成',
      message: `将为 ${summary.value.customerCount} 个客户生成出库单，共 ${summary.value.totalQuantity} 件产品`,
      confirmButtonText: '确认',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }

  generating.value = true
  try {
    const res = await generateOrders(session.value.sessionId)
    
    if (res.data.success) {
      generatedOrders.value = res.data.orders
      currentView.value = 'result'
      localStorage.removeItem('scan_session_id')
      session.value = null
      scannedBoxes.value = []
      showSuccessToast(`成功生成 ${res.data.totalOrders} 个出库单`)
    } else {
      showFailToast(res.data.message || '生成失败')
    }
  } catch (error) {
    const errMsg = (error as Error).message || '生成失败'
    showFailToast(errMsg)
  } finally {
    generating.value = false
  }
}

async function handleClearSession() {
  if (!session.value) return

  try {
    await showConfirmDialog({
      title: '清空会话',
      message: '确定要清空当前扫码会话吗？所有已扫描的箱码将被清除。',
      confirmButtonText: '确定',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }

  try {
    await closeSession(session.value.sessionId)
    localStorage.removeItem('scan_session_id')
    session.value = null
    scannedBoxes.value = []
    showSuccessToast('会话已清空')
  } catch (error) {
    showFailToast('清空失败')
  }
}

function handleNewSession() {
  currentView.value = 'scan'
  generatedOrders.value = []
  startSession()
}

function showBoxDetail(box: ScannedBoxInfo) {
  detailBox.value = box
  showDetail.value = true
}

function focusScanInput() {
  nextTick(() => {
    scanInputRef.value?.focus()
  })
}

function handleBack() {
  if (currentView.value === 'result') {
    currentView.value = 'scan'
  } else {
    router.back()
  }
}
</script>

<style scoped>
.scan-outbound-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.scan-view,
.result-view {
  padding: 12px 0;
}

.van-cell-group {
  margin-bottom: 12px;
}

.no-session-text {
  color: #969799;
  font-size: 14px;
}

.stat-value {
  font-size: 20px;
  font-weight: bold;
  color: #323233;
}

.stat-label {
  font-size: 12px;
  color: #969799;
  margin-top: 4px;
}

.scanned-list-wrapper {
  max-height: 110px;
  overflow-y: auto;
}

.box-value {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

.box-value .quantity {
  font-weight: bold;
  color: #323233;
}

.delete-button {
  height: 100%;
}

.order-value {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 2px;
  font-size: 12px;
  color: #969799;
}

.action-buttons {
  padding: 16px;
}

.detail-popup {
  padding: 16px;
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  font-size: 16px;
  font-weight: bold;
}
</style>

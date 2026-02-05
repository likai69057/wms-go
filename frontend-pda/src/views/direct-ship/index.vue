<template>
  <div class="direct-ship-page">
    <van-nav-bar
      title="直发出库"
      left-arrow
      @click-left="router.back()"
    />
    
    <div class="scan-content">
      <!-- 扫码输入 -->
      <van-cell-group inset title="扫描预分配箱码">
        <van-field
          ref="scanInputRef"
          v-model="scanCode"
          placeholder="扫描或输入预分配箱码"
          clearable
          autofocus
          @keyup.enter="handleScan"
        >
          <template #button>
            <van-button size="small" type="primary" @click="handleScan" :loading="scanning">
              确认
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 当前箱码信息（扫码后显示） -->
      <van-cell-group inset title="箱码信息" v-if="currentBoxInfo">
        <van-cell title="箱码" :value="currentBoxInfo.boxCode" />
        <van-cell title="成品" :value="`${currentBoxInfo.productName} ${currentBoxInfo.productSpec ? '(' + currentBoxInfo.productSpec + ')' : ''}`" />
        <van-cell title="数量" :value="currentBoxInfo.quantity.toString()" />
        <van-cell title="批次号" :value="currentBoxInfo.batchNo" />
      </van-cell-group>
      
      <!-- 订单信息（扫码后显示） -->
      <van-cell-group inset title="订单信息" v-if="currentBoxInfo">
        <van-cell title="销售订单" :value="currentBoxInfo.salesOrderNo" />
        <van-cell title="客户" :value="currentBoxInfo.customerName" />
        <van-cell title="客户PO" :value="currentBoxInfo.customerPo || '-'" />
      </van-cell-group>
      
      <!-- 确认直发按钮 -->
      <div class="confirm-button" v-if="currentBoxInfo">
        <van-button 
          type="primary" 
          block 
          size="large"
          :loading="confirming"
          @click="confirmDirectShip"
        >
          确认直发出库
        </van-button>
      </div>
      
      <!-- 出库统计 -->
      <van-cell-group inset title="本次出库统计" v-if="shipRecords.length > 0">
        <van-cell title="已出库箱数" :value="shipStats.boxCount.toString()" />
        <van-cell title="已出库数量" :value="shipStats.totalQuantity.toString()" />
      </van-cell-group>
      
      <!-- 出库记录 -->
      <van-cell-group inset title="出库记录" v-if="shipRecords.length > 0">
        <van-cell
          v-for="(record, index) in shipRecords"
          :key="index"
          :title="record.boxCode"
          :label="`${record.productName} | 订单: ${record.salesOrderNo}`"
        >
          <template #value>
            <div class="record-value">
              <span class="quantity">数量: {{ record.quantity }}</span>
              <span class="customer">{{ record.customerName }}</span>
            </div>
          </template>
        </van-cell>
      </van-cell-group>
      
      <!-- 空状态 -->
      <van-empty
        v-if="!currentBoxInfo && shipRecords.length === 0"
        description="请扫描预分配箱码进行直发出库"
        image="search"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, showConfirmDialog } from 'vant'
import { directShip, scanBoxCode, type DirectShipResponse, type BoxCodeInfo } from '@/api/pda'
import { scanSuccess, scanError, initSpeech } from '@/utils/feedback'

const router = useRouter()

const scanInputRef = ref<HTMLInputElement | null>(null)
const scanCode = ref('')
const scanning = ref(false)
const confirming = ref(false)

// Current scanned box info (before confirmation)
const currentBoxInfo = ref<{
  boxCode: string
  productCode: string
  productName: string
  productSpec: string
  quantity: number
  batchNo: string
  salesOrderNo: string
  customerName: string
  customerPo: string
} | null>(null)

// Ship statistics
const shipStats = ref({
  boxCount: 0,
  totalQuantity: 0
})

// Ship records
const shipRecords = ref<Array<{
  boxCode: string
  productName: string
  productSpec: string
  quantity: number
  batchNo: string
  salesOrderNo: string
  customerName: string
}>>([])

onMounted(() => {
  // Initialize speech synthesis
  initSpeech()
  // Focus on scan input
  focusScanInput()
})

function focusScanInput() {
  nextTick(() => {
    if (scanInputRef.value) {
      (scanInputRef.value as unknown as { focus: () => void }).focus()
    }
  })
}

function clearCurrentBox() {
  currentBoxInfo.value = null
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
    // First, scan the box code to get its info
    const res = await scanBoxCode(code)
    const boxInfo: BoxCodeInfo = res.data
    
    // Check if it's a pre-allocated box code
    if (!boxInfo.isPreAllocated) {
      scanError('此箱码不是预分配箱码')
      showToast({
        message: '此箱码不是预分配箱码，请使用普通上架流程',
        type: 'fail'
      })
      focusScanInput()
      return
    }
    
    // Check box code status
    if (boxInfo.status !== 'pending_inbound') {
      scanError('箱码状态不正确')
      showToast({
        message: `箱码状态不正确: ${getStatusText(boxInfo.status)}`,
        type: 'fail'
      })
      focusScanInput()
      return
    }
    
    // Set current box info for confirmation
    currentBoxInfo.value = {
      boxCode: boxInfo.boxCode,
      productCode: boxInfo.productCode,
      productName: boxInfo.productName,
      productSpec: boxInfo.productSpec,
      quantity: boxInfo.quantity,
      batchNo: boxInfo.batchNo,
      salesOrderNo: boxInfo.salesOrderNo || '',
      customerName: boxInfo.customerName || '',
      customerPo: boxInfo.customerPo || ''
    }
    
    scanSuccess('扫码成功，请确认直发出库')
    showToast({
      message: '扫码成功，请确认直发出库',
      type: 'success'
    })
    
  } catch (error: unknown) {
    const errorMessage = error instanceof Error ? error.message : '扫码失败'
    scanError(errorMessage)
    showToast({
      message: errorMessage,
      type: 'fail'
    })
  } finally {
    scanning.value = false
    focusScanInput()
  }
}

async function confirmDirectShip() {
  if (!currentBoxInfo.value || confirming.value) {
    return
  }
  
  try {
    // Show confirmation dialog
    await showConfirmDialog({
      title: '确认直发出库',
      message: `确定将箱码 ${currentBoxInfo.value.boxCode} 直发出库？\n\n成品: ${currentBoxInfo.value.productName}\n数量: ${currentBoxInfo.value.quantity}\n订单: ${currentBoxInfo.value.salesOrderNo}\n客户: ${currentBoxInfo.value.customerName}`
    })
  } catch {
    // User cancelled
    return
  }
  
  confirming.value = true
  
  try {
    const res = await directShip({ boxCode: currentBoxInfo.value.boxCode })
    const data: DirectShipResponse = res.data
    
    // Update stats
    shipStats.value.boxCount++
    shipStats.value.totalQuantity += data.quantity
    
    // Add record to list
    shipRecords.value.unshift({
      boxCode: data.boxCode,
      productName: data.productName,
      productSpec: data.productSpec,
      quantity: data.quantity,
      batchNo: data.batchNo,
      salesOrderNo: data.salesOrderNo,
      customerName: data.customerName
    })
    
    // Keep only last 20 records
    if (shipRecords.value.length > 20) {
      shipRecords.value = shipRecords.value.slice(0, 20)
    }
    
    // Clear current box info
    clearCurrentBox()
    
    scanSuccess(`直发出库成功，数量 ${data.quantity}`)
    showToast({
      message: `直发出库成功\n入库单: ${data.inboundOrderNo}\n出库单: ${data.outboundOrderNo}`,
      type: 'success',
      duration: 3000
    })
    
  } catch (error: unknown) {
    const errorMessage = error instanceof Error ? error.message : '直发出库失败'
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

function getStatusText(status: string): string {
  const statusMap: Record<string, string> = {
    'pending_inbound': '待入库',
    'pending_putaway': '待上架',
    'on_shelf': '已上架',
    'picked': '已出库',
    'scrapped': '已报损',
    'split': '已拆箱'
  }
  return statusMap[status] || status
}
</script>

<style scoped>
.direct-ship-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.scan-content {
  padding: 12px 0;
}

.van-cell-group {
  margin-bottom: 12px;
}

.confirm-button {
  margin: 16px;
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

.record-value .customer {
  color: #969799;
  margin-top: 2px;
}
</style>

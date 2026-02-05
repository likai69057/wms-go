<template>
  <div class="scrap-page">
    <van-nav-bar
      title="扫码报损"
      left-arrow
      @click-left="router.back()"
    />
    
    <div class="scan-content">
      <!-- 扫码输入 -->
      <van-cell-group inset title="扫码">
        <van-field
          v-model="scanCode"
          placeholder="扫描箱码"
          clearable
          @keyup.enter="handleScan"
        >
          <template #button>
            <van-button size="small" type="primary" @click="handleScan" :loading="scanning">
              确认
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 箱码信息 -->
      <van-cell-group inset title="箱码信息" v-if="currentBoxCode">
        <van-cell title="箱码" :value="currentBoxCode.boxCode" />
        <van-cell title="成品" :value="currentBoxCode.productName" />
        <van-cell title="规格" :value="currentBoxCode.productSpec" />
        <van-cell title="数量">
          <template #value>
            <span class="quantity-value">{{ currentBoxCode.quantity }}</span>
          </template>
        </van-cell>
        <van-cell title="库位" :value="currentBoxCode.locationCode || '-'" />
        <van-cell title="批次号" :value="currentBoxCode.batchNo" />
        <van-cell title="状态">
          <template #value>
            <van-tag :type="getStatusType(currentBoxCode.status)">
              {{ getStatusText(currentBoxCode.status) }}
            </van-tag>
          </template>
        </van-cell>
      </van-cell-group>
      
      <!-- 报损信息 -->
      <van-cell-group inset title="报损信息" v-if="currentBoxCode">
        <!-- 报损方式选择 -->
        <van-cell title="报损方式" is-link @click="showScrapTypePicker = true">
          <template #value>
            {{ scrapType === 'full' ? '整箱报损' : '部分报损' }}
          </template>
        </van-cell>
        
        <!-- 部分报损时显示数量输入 -->
        <van-field
          v-if="scrapType === 'partial'"
          v-model.number="scrapQuantity"
          type="digit"
          label="报损数量"
          :placeholder="`最大 ${currentBoxCode.quantity}`"
          :rules="[{ validator: validateQuantity, message: '数量无效' }]"
        >
          <template #extra>
            <span class="remaining-hint">剩余: {{ remainingQuantity }}</span>
          </template>
        </van-field>
        
        <van-cell title="报损原因" is-link @click="showReasonPicker = true">
          <template #value>
            {{ getReasonText(scrapReason) || '请选择' }}
          </template>
        </van-cell>
        
        <van-field
          v-model="reasonDetail"
          type="textarea"
          label="详细说明"
          placeholder="请输入详细说明（选填）"
          rows="2"
          autosize
        />
        
        <div class="action-buttons">
          <van-button type="danger" block @click="confirmScrap" :disabled="!canSubmit" :loading="submitting">
            {{ scrapType === 'full' ? '确认整箱报损' : `确认报损 ${scrapQuantity || 0} 个` }}
          </van-button>
        </div>
      </van-cell-group>
      
      <!-- 报损记录 -->
      <van-cell-group inset title="报损记录" v-if="scrapRecords.length > 0">
        <van-cell
          v-for="(record, index) in scrapRecords"
          :key="index"
          :title="record.boxCode"
          :label="`${record.productName} | 报损: ${record.quantity}${record.isPartialScrap ? ` | 剩余: ${record.remainingQty}` : ''}`"
        >
          <template #value>
            <div class="record-info">
              <van-tag type="danger">{{ getReasonText(record.reason) }}</van-tag>
              <span class="order-no">{{ record.orderNo }}</span>
            </div>
          </template>
        </van-cell>
      </van-cell-group>
    </div>
    
    <!-- 报损方式选择器 -->
    <van-popup v-model:show="showScrapTypePicker" position="bottom">
      <van-picker
        :columns="scrapTypeOptions"
        @confirm="onScrapTypeConfirm"
        @cancel="showScrapTypePicker = false"
      />
    </van-popup>
    
    <!-- 报损原因选择器 -->
    <van-popup v-model:show="showReasonPicker" position="bottom">
      <van-picker
        :columns="reasonOptions"
        @confirm="onReasonConfirm"
        @cancel="showReasonPicker = false"
      />
    </van-popup>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, showConfirmDialog } from 'vant'
import { scanBoxCode, pdaScrapBoxCode, type BoxCodeInfo } from '@/api/pda'
import { scanSuccess, scanError } from '@/utils/feedback'

const router = useRouter()

const scanCode = ref('')
const currentBoxCode = ref<BoxCodeInfo | null>(null)
const scrapType = ref<'full' | 'partial'>('full')
const scrapQuantity = ref<number | undefined>(undefined)
const scrapReason = ref<'damaged' | 'expired' | 'quality' | 'other'>('damaged')
const reasonDetail = ref('')
const scanning = ref(false)
const submitting = ref(false)
const showScrapTypePicker = ref(false)
const showReasonPicker = ref(false)
const scrapRecords = ref<Array<{
  boxCode: string
  productName: string
  quantity: number
  remainingQty: number
  isPartialScrap: boolean
  reason: string
  orderNo: string
}>>([])

const scrapTypeOptions = [
  { text: '整箱报损', value: 'full' },
  { text: '部分报损', value: 'partial' }
]

const reasonOptions = [
  { text: '破损', value: 'damaged' },
  { text: '过期', value: 'expired' },
  { text: '质量问题', value: 'quality' },
  { text: '其他', value: 'other' }
]

const remainingQuantity = computed(() => {
  if (!currentBoxCode.value) return 0
  const qty = scrapQuantity.value || 0
  return Math.max(0, currentBoxCode.value.quantity - qty)
})

const canSubmit = computed(() => {
  if (!currentBoxCode.value || !scrapReason.value) return false
  if (scrapType.value === 'partial') {
    const qty = scrapQuantity.value || 0
    return qty > 0 && qty < currentBoxCode.value.quantity
  }
  return true
})

function validateQuantity(val: number): boolean {
  if (!currentBoxCode.value) return false
  return val > 0 && val < currentBoxCode.value.quantity
}

async function handleScan() {
  if (!scanCode.value.trim()) {
    return
  }
  
  const code = scanCode.value.trim()
  scanCode.value = ''
  scanning.value = true
  
  try {
    const res = await scanBoxCode(code)
    
    // 检查箱码状态
    if (res.data.status === 'scrapped') {
      scanError('已报损')
      showToast({
        message: '该箱码已报损',
        type: 'fail'
      })
      return
    }
    
    if (res.data.status === 'picked') {
      scanError('已出库')
      showToast({
        message: '该箱码已出库，无法报损',
        type: 'fail'
      })
      return
    }
    
    currentBoxCode.value = res.data
    scrapType.value = 'full'
    scrapQuantity.value = undefined
    scrapReason.value = 'damaged'
    reasonDetail.value = ''
    scanSuccess('扫码成功')
  } catch (error) {
    scanError('箱码不存在')
    showToast({
      message: '箱码不存在',
      type: 'fail'
    })
  } finally {
    scanning.value = false
  }
}

function onScrapTypeConfirm({ selectedOptions }: { selectedOptions: Array<{ text: string; value: string }> }) {
  if (selectedOptions && selectedOptions.length > 0 && selectedOptions[0]) {
    scrapType.value = selectedOptions[0].value as 'full' | 'partial'
    if (scrapType.value === 'full') {
      scrapQuantity.value = undefined
    }
  }
  showScrapTypePicker.value = false
}

function onReasonConfirm({ selectedOptions }: { selectedOptions: Array<{ text: string; value: string }> }) {
  if (selectedOptions && selectedOptions.length > 0 && selectedOptions[0]) {
    scrapReason.value = selectedOptions[0].value as 'damaged' | 'expired' | 'quality' | 'other'
  }
  showReasonPicker.value = false
}

async function confirmScrap() {
  if (!currentBoxCode.value || !canSubmit.value) {
    return
  }
  
  const isPartial = scrapType.value === 'partial'
  const qty = isPartial ? scrapQuantity.value : currentBoxCode.value.quantity
  
  try {
    await showConfirmDialog({
      title: isPartial ? '确认部分报损' : '确认整箱报损',
      message: isPartial 
        ? `确定报损箱码 ${currentBoxCode.value.boxCode} 中的 ${qty} 个吗？\n剩余 ${remainingQuantity.value} 个将保留\n原因: ${getReasonText(scrapReason.value)}`
        : `确定报损箱码 ${currentBoxCode.value.boxCode} 吗？\n数量: ${qty}\n原因: ${getReasonText(scrapReason.value)}`
    })
  } catch {
    return
  }
  
  submitting.value = true
  try {
    const res = await pdaScrapBoxCode({
      boxCode: currentBoxCode.value.boxCode,
      reason: scrapReason.value,
      reasonDetail: reasonDetail.value.trim() || undefined,
      quantity: isPartial ? scrapQuantity.value : undefined
    })
    
    // 记录报损
    scrapRecords.value.unshift({
      boxCode: res.data.boxCode,
      productName: res.data.productName || currentBoxCode.value.productName,
      quantity: res.data.quantity,
      remainingQty: res.data.remainingQty,
      isPartialScrap: res.data.isPartialScrap,
      reason: scrapReason.value,
      orderNo: res.data.orderNo
    })
    
    scanSuccess('报损成功')
    showToast({
      message: res.data.message || '报损成功',
      type: 'success'
    })
    
    // 清空当前箱码
    currentBoxCode.value = null
    scrapQuantity.value = undefined
    reasonDetail.value = ''
  } catch (error) {
    scanError('报损失败')
    const errMsg = (error as Error).message || '报损失败'
    showToast({
      message: errMsg,
      type: 'fail'
    })
  } finally {
    submitting.value = false
  }
}

function getStatusType(status: string): 'primary' | 'success' | 'warning' | 'danger' {
  const map: Record<string, 'primary' | 'success' | 'warning' | 'danger'> = {
    pending_inbound: 'warning',
    pending_putaway: 'warning',
    on_shelf: 'success',
    picked: 'primary',
    scrapped: 'danger',
    split: 'warning'
  }
  return map[status] || 'primary'
}

function getStatusText(status: string): string {
  const map: Record<string, string> = {
    pending_inbound: '待入库',
    pending_putaway: '待上架',
    on_shelf: '已上架',
    picked: '已出库',
    scrapped: '已报损',
    split: '已拆完'
  }
  return map[status] || status
}

function getReasonText(reason: string): string {
  const map: Record<string, string> = {
    damaged: '破损',
    expired: '过期',
    quality: '质量问题',
    other: '其他'
  }
  return map[reason] || reason
}
</script>

<style scoped>
.scrap-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.scan-content {
  padding: 12px 0;
}

.van-cell-group {
  margin-bottom: 12px;
}

.action-buttons {
  padding: 12px 16px;
}

.quantity-value {
  font-size: 16px;
  font-weight: bold;
  color: #ee0a24;
}

.remaining-hint {
  font-size: 12px;
  color: #969799;
  margin-left: 8px;
}

.record-info {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

.order-no {
  font-size: 12px;
  color: #969799;
}
</style>

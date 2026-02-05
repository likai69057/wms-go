<template>
  <div class="transfer-page">
    <van-nav-bar
      title="扫码调拨"
      left-arrow
      @click-left="router.back()"
    />
    
    <div class="scan-content">
      <!-- 目标库位 -->
      <van-cell-group inset title="目标库位">
        <van-cell
          v-if="targetLocation"
          :title="targetLocation.locationCode"
          :label="`${targetLocation.warehouseName} - ${targetLocation.zone}区`"
          icon="location-o"
        >
          <template #right-icon>
            <van-button size="small" type="primary" plain @click="clearLocation">
              切换库位
            </van-button>
          </template>
        </van-cell>
        <van-cell v-else title="请扫描目标库位条码" icon="scan" />
      </van-cell-group>
      
      <!-- 扫码输入 -->
      <van-cell-group inset title="扫码">
        <van-field
          v-model="scanCode"
          :placeholder="targetLocation ? '扫描箱码' : '扫描目标库位'"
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
        <van-cell title="数量">
          <template #value>
            <span class="quantity-value">{{ currentBoxCode.quantity }}</span>
          </template>
        </van-cell>
        <van-cell title="当前库位" :value="currentBoxCode.locationCode || '-'" />
        <van-cell title="批次号" :value="currentBoxCode.batchNo" />
        
        <div class="action-buttons">
          <van-button type="primary" block @click="confirmTransfer" :disabled="!canSubmit" :loading="submitting">
            确认调拨
          </van-button>
        </div>
      </van-cell-group>
      
      <!-- 调拨记录 -->
      <van-cell-group inset title="调拨记录" v-if="transferRecords.length > 0">
        <van-cell
          v-for="(record, index) in transferRecords"
          :key="index"
          :title="record.boxCode"
          :label="`${record.productName} | 数量: ${record.quantity}`"
        >
          <template #value>
            <div class="record-info">
              <span class="location-change">{{ record.sourceLocName }} → {{ record.targetLocName }}</span>
              <span class="order-no">{{ record.orderNo }}</span>
            </div>
          </template>
        </van-cell>
      </van-cell-group>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, showConfirmDialog } from 'vant'
import { scanParse, pdaTransferBoxCode, type LocationInfo, type BoxCodeInfo } from '@/api/pda'
import { scanSuccess, scanError, warning } from '@/utils/feedback'

const router = useRouter()

const scanCode = ref('')
const targetLocation = ref<LocationInfo | null>(null)
const currentBoxCode = ref<BoxCodeInfo | null>(null)
const scanning = ref(false)
const submitting = ref(false)
const transferRecords = ref<Array<{
  boxCode: string
  productName: string
  quantity: number
  sourceLocName: string
  targetLocName: string
  orderNo: string
}>>([])

const canSubmit = computed(() => {
  return targetLocation.value && currentBoxCode.value
})

function clearLocation() {
  targetLocation.value = null
  currentBoxCode.value = null
}

async function handleScan() {
  if (!scanCode.value.trim()) {
    return
  }
  
  const code = scanCode.value.trim()
  scanCode.value = ''
  scanning.value = true
  
  try {
    const res = await scanParse(code)
    
    if (res.data.type === 'location') {
      // 扫描到库位
      targetLocation.value = res.data.data as LocationInfo
      currentBoxCode.value = null
      scanSuccess('目标库位已选择')
      showToast({
        message: `目标库位: ${targetLocation.value.locationCode}`,
        type: 'success'
      })
    } else if (res.data.type === 'box_code') {
      // 扫描到箱码
      if (!targetLocation.value) {
        warning('请先扫描目标库位')
        showToast({
          message: '请先扫描目标库位条码',
          type: 'fail'
        })
        return
      }
      
      const boxCode = res.data.data as BoxCodeInfo
      
      // 检查箱码状态
      if (boxCode.status !== 'on_shelf') {
        warning('状态异常')
        showToast({
          message: '箱码未上架，无法调拨',
          type: 'fail'
        })
        return
      }
      
      // 检查是否调拨到同一库位
      if (boxCode.locationCode === targetLocation.value.locationCode) {
        warning('库位相同')
        showToast({
          message: '箱码已在目标库位',
          type: 'fail'
        })
        return
      }
      
      currentBoxCode.value = boxCode
      scanSuccess('扫码成功')
    }
  } catch (error) {
    scanError('扫码失败')
    showToast({
      message: '无效的条码',
      type: 'fail'
    })
  } finally {
    scanning.value = false
  }
}

async function confirmTransfer() {
  if (!targetLocation.value || !currentBoxCode.value) {
    return
  }
  
  try {
    await showConfirmDialog({
      title: '确认调拨',
      message: `确定将箱码 ${currentBoxCode.value.boxCode} 调拨到 ${targetLocation.value.locationCode} 吗？`
    })
  } catch {
    return
  }
  
  submitting.value = true
  try {
    const res = await pdaTransferBoxCode({
      boxCode: currentBoxCode.value.boxCode,
      targetLocCode: targetLocation.value.locationCode
    })
    
    // 记录调拨
    transferRecords.value.unshift({
      boxCode: currentBoxCode.value.boxCode,
      productName: currentBoxCode.value.productName,
      quantity: currentBoxCode.value.quantity,
      sourceLocName: res.data.sourceLocName,
      targetLocName: res.data.targetLocName,
      orderNo: res.data.orderNo
    })
    
    scanSuccess('调拨成功')
    showToast({
      message: `调拨成功，单号: ${res.data.orderNo}`,
      type: 'success'
    })
    
    // 清空当前箱码，保留目标库位以便继续调拨
    currentBoxCode.value = null
  } catch (error) {
    scanError('调拨失败')
    const errMsg = (error as Error).message || '调拨失败'
    showToast({
      message: errMsg,
      type: 'fail'
    })
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.transfer-page {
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
  color: #1989fa;
}

.record-info {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

.location-change {
  font-size: 12px;
  color: #07c160;
}

.order-no {
  font-size: 12px;
  color: #969799;
}
</style>

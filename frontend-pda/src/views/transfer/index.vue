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
      <van-cell-group inset title="扫码调拨">
        <van-field
          v-model="scanCode"
          placeholder="扫描库位或箱码"
          clearable
          @keyup.enter="handleScan"
        >
          <template #button>
            <van-button size="small" type="primary" @click="handleScan">
              确认
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 调拨记录 -->
      <van-cell-group inset title="调拨记录" v-if="transferRecords.length > 0">
        <van-cell
          v-for="(record, index) in transferRecords"
          :key="index"
          :title="record.boxCode"
          :label="`${record.fromLocation} → ${record.toLocation}`"
        />
      </van-cell-group>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { scanParse, transfer, type LocationInfo, type BoxCodeInfo } from '@/api/pda'
import { addOfflineOperation } from '@/utils'
import { updateOfflineCount } from '@/utils/sync'
import { scanSuccess, scanError } from '@/utils/feedback'

const router = useRouter()

const scanCode = ref('')
const targetLocation = ref<LocationInfo | null>(null)
const transferRecords = ref<Array<{
  boxCode: string
  fromLocation: string
  toLocation: string
}>>([])

function clearLocation() {
  targetLocation.value = null
}

async function handleScan() {
  if (!scanCode.value.trim()) {
    return
  }
  
  const code = scanCode.value.trim()
  scanCode.value = ''
  
  try {
    const res = await scanParse(code)
    
    if (res.data.type === 'location') {
      targetLocation.value = res.data.data as LocationInfo
      scanSuccess('目标库位已选择')
      showToast({
        message: `目标库位: ${targetLocation.value.locationCode}`,
        type: 'success'
      })
    } else if (res.data.type === 'box_code') {
      if (!targetLocation.value) {
        scanError('请先扫描目标库位')
        showToast({
          message: '请先扫描目标库位条码',
          type: 'fail'
        })
        return
      }
      
      const boxCode = res.data.data as BoxCodeInfo
      await doTransfer(boxCode)
    }
  } catch (error) {
    scanError('扫码失败')
  }
}

async function doTransfer(boxCode: BoxCodeInfo) {
  try {
    await transfer({
      transferOrderId: 0,
      boxCode: boxCode.boxCode,
      targetLocationCode: targetLocation.value!.locationCode
    })
    
    transferRecords.value.unshift({
      boxCode: boxCode.boxCode,
      fromLocation: boxCode.locationCode,
      toLocation: targetLocation.value!.locationCode
    })
    
    scanSuccess('调拨成功')
    showToast({
      message: '调拨成功',
      type: 'success'
    })
  } catch (error) {
    if (!navigator.onLine) {
      await addOfflineOperation('transfer', {
        boxCode: boxCode.boxCode,
        targetLocationCode: targetLocation.value!.locationCode
      })
      await updateOfflineCount()
      
      transferRecords.value.unshift({
        boxCode: boxCode.boxCode,
        fromLocation: boxCode.locationCode || '(离线)',
        toLocation: targetLocation.value!.locationCode
      })
      
      scanSuccess('已保存离线数据')
      showToast({
        message: '已保存，网络恢复后自动同步',
        type: 'success'
      })
    } else {
      scanError('调拨失败')
    }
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
</style>

<template>
  <div class="inventory-page">
    <van-nav-bar
      title="扫码盘点"
      left-arrow
      @click-left="router.back()"
    />
    
    <div class="scan-content">
      <van-cell-group inset title="扫码盘点">
        <van-field
          v-model="scanCode"
          placeholder="扫描箱码"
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
      
      <!-- 箱码信息 -->
      <van-cell-group inset title="箱码信息" v-if="currentBoxCode">
        <van-cell title="箱码" :value="currentBoxCode.boxCode" />
        <van-cell title="成品" :value="currentBoxCode.productName" />
        <van-cell title="系统数量" :value="currentBoxCode.quantity" />
        <van-field
          v-model.number="actualQty"
          type="digit"
          label="实盘数量"
          placeholder="输入实际数量"
        />
        <div class="action-buttons">
          <van-button type="primary" block @click="confirmInventory">
            确认盘点
          </van-button>
        </div>
      </van-cell-group>
      
      <!-- 盘点记录 -->
      <van-cell-group inset title="盘点记录" v-if="inventoryRecords.length > 0">
        <van-cell
          v-for="(record, index) in inventoryRecords"
          :key="index"
          :title="record.boxCode"
          :label="`系统: ${record.systemQty} / 实盘: ${record.actualQty}`"
        >
          <template #value>
            <van-tag :type="record.diff === 0 ? 'success' : 'danger'">
              {{ record.diff > 0 ? '+' : '' }}{{ record.diff }}
            </van-tag>
          </template>
        </van-cell>
      </van-cell-group>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { scanParse, inventory, type BoxCodeInfo } from '@/api/pda'
import { addOfflineOperation } from '@/utils'
import { updateOfflineCount } from '@/utils/sync'
import { scanSuccess, scanError } from '@/utils/feedback'

const router = useRouter()

const scanCode = ref('')
const currentBoxCode = ref<BoxCodeInfo | null>(null)
const actualQty = ref(0)
const inventoryRecords = ref<Array<{
  boxCode: string
  systemQty: number
  actualQty: number
  diff: number
}>>([])

async function handleScan() {
  if (!scanCode.value.trim()) {
    return
  }
  
  const code = scanCode.value.trim()
  scanCode.value = ''
  
  try {
    const res = await scanParse(code)
    
    if (res.data.type === 'box_code') {
      currentBoxCode.value = res.data.data as BoxCodeInfo
      actualQty.value = currentBoxCode.value.quantity
      scanSuccess('扫码成功')
    } else {
      scanError('请扫描箱码')
      showToast({
        message: '请扫描箱码',
        type: 'fail'
      })
    }
  } catch (error) {
    scanError('扫码失败')
  }
}

async function confirmInventory() {
  if (!currentBoxCode.value) {
    return
  }
  
  try {
    await inventory({
      inventoryOrderId: 0, // 临时盘点
      boxCode: currentBoxCode.value.boxCode,
      actualQty: actualQty.value
    })
    
    // 添加记录
    inventoryRecords.value.unshift({
      boxCode: currentBoxCode.value.boxCode,
      systemQty: currentBoxCode.value.quantity,
      actualQty: actualQty.value,
      diff: actualQty.value - currentBoxCode.value.quantity
    })
    
    scanSuccess('盘点成功')
    showToast({
      message: '盘点成功',
      type: 'success'
    })
    
    currentBoxCode.value = null
    actualQty.value = 0
  } catch (error) {
    if (!navigator.onLine && currentBoxCode.value) {
      await addOfflineOperation('inventory', {
        boxCode: currentBoxCode.value.boxCode,
        actualQty: actualQty.value
      })
      await updateOfflineCount()
      
      inventoryRecords.value.unshift({
        boxCode: currentBoxCode.value.boxCode,
        systemQty: currentBoxCode.value.quantity,
        actualQty: actualQty.value,
        diff: actualQty.value - currentBoxCode.value.quantity
      })
      
      scanSuccess('已保存离线数据')
      showToast({
        message: '已保存，网络恢复后自动同步',
        type: 'success'
      })
      
      currentBoxCode.value = null
      actualQty.value = 0
    } else {
      scanError('盘点失败')
    }
  }
}
</script>

<style scoped>
.inventory-page {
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
</style>

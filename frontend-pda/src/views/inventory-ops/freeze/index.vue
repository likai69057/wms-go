<template>
  <div class="freeze-page">
    <van-nav-bar
      title="冻结/解冻"
      left-arrow
      @click-left="router.back()"
    />
    
    <!-- 操作模式切换 -->
    <van-tabs v-model:active="activeTab" sticky>
      <van-tab title="冻结" name="freeze" />
      <van-tab title="解冻" name="unfreeze" />
    </van-tabs>
    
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
              添加
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 已扫描箱码列表 -->
      <van-cell-group inset title="已扫描箱码" v-if="scannedBoxCodes.length > 0">
        <van-swipe-cell v-for="(box, index) in scannedBoxCodes" :key="box.boxCode">
          <van-cell
            :title="box.boxCode"
            :label="`${box.productName} | 数量: ${box.quantity}`"
          >
            <template #value>
              <van-tag :type="box.isFrozen ? 'danger' : 'success'">
                {{ box.isFrozen ? '已冻结' : '正常' }}
              </van-tag>
            </template>
          </van-cell>
          <template #right>
            <van-button square type="danger" text="删除" @click="removeBoxCode(index)" />
          </template>
        </van-swipe-cell>
        <van-cell :title="`共 ${scannedBoxCodes.length} 个箱码`" />
      </van-cell-group>
      
      <!-- 冻结原因 -->
      <van-cell-group inset :title="activeTab === 'freeze' ? '冻结原因' : '解冻备注'" v-if="scannedBoxCodes.length > 0">
        <van-field
          v-model="reason"
          type="textarea"
          :label="activeTab === 'freeze' ? '原因' : '备注'"
          :placeholder="activeTab === 'freeze' ? '请输入冻结原因（必填）' : '请输入解冻备注（选填）'"
          rows="2"
          autosize
        />
        
        <div class="action-buttons">
          <van-button 
            :type="activeTab === 'freeze' ? 'danger' : 'success'" 
            block 
            @click="confirmAction" 
            :disabled="!canSubmit" 
            :loading="submitting"
          >
            {{ activeTab === 'freeze' ? '确认冻结' : '确认解冻' }}
          </van-button>
        </div>
      </van-cell-group>
      
      <!-- 操作记录 -->
      <van-cell-group inset title="操作记录" v-if="operationRecords.length > 0">
        <van-cell
          v-for="(record, index) in operationRecords"
          :key="index"
          :title="`${record.count} 个箱码`"
          :label="record.reason"
        >
          <template #value>
            <van-tag :type="record.action === 'freeze' ? 'danger' : 'success'">
              {{ record.action === 'freeze' ? '冻结' : '解冻' }}
            </van-tag>
          </template>
        </van-cell>
      </van-cell-group>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, showConfirmDialog } from 'vant'
import { scanBoxCode, pdaFreezeBoxCodes, pdaUnfreezeBoxCodes, type BoxCodeInfo } from '@/api/pda'
import { scanSuccess, scanError, warning } from '@/utils/feedback'

const router = useRouter()

const activeTab = ref<'freeze' | 'unfreeze'>('freeze')
const scanCode = ref('')
const scannedBoxCodes = ref<BoxCodeInfo[]>([])
const reason = ref('')
const scanning = ref(false)
const submitting = ref(false)
const operationRecords = ref<Array<{
  count: number
  action: 'freeze' | 'unfreeze'
  reason: string
  time: string
}>>([])

// 切换标签时清空已扫描列表
watch(activeTab, () => {
  scannedBoxCodes.value = []
  reason.value = ''
})

const canSubmit = computed(() => {
  if (scannedBoxCodes.value.length === 0) return false
  // 冻结操作必须填写原因
  if (activeTab.value === 'freeze' && reason.value.trim() === '') return false
  return true
})

async function handleScan() {
  if (!scanCode.value.trim()) {
    return
  }
  
  const code = scanCode.value.trim()
  scanCode.value = ''
  
  // 检查是否已扫描
  if (scannedBoxCodes.value.some(b => b.boxCode === code)) {
    scanError('重复扫描')
    showToast({
      message: '该箱码已添加',
      type: 'fail'
    })
    return
  }
  
  scanning.value = true
  try {
    const res = await scanBoxCode(code)
    const boxCode = res.data
    
    // 检查箱码状态是否符合当前操作
    if (activeTab.value === 'freeze' && boxCode.isFrozen) {
      warning('已冻结')
      showToast({
        message: '该箱码已经是冻结状态',
        type: 'fail'
      })
      return
    }
    
    if (activeTab.value === 'unfreeze' && !boxCode.isFrozen) {
      warning('未冻结')
      showToast({
        message: '该箱码未冻结，无需解冻',
        type: 'fail'
      })
      return
    }
    
    scannedBoxCodes.value.push(boxCode)
    scanSuccess('添加成功')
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

function removeBoxCode(index: number) {
  scannedBoxCodes.value.splice(index, 1)
}

async function confirmAction() {
  if (!canSubmit.value) {
    return
  }
  
  const actionText = activeTab.value === 'freeze' ? '冻结' : '解冻'
  
  try {
    await showConfirmDialog({
      title: `确认${actionText}`,
      message: `确定${actionText} ${scannedBoxCodes.value.length} 个箱码吗？`
    })
  } catch {
    return
  }
  
  submitting.value = true
  try {
    const boxCodes = scannedBoxCodes.value.map(b => b.boxCode)
    
    if (activeTab.value === 'freeze') {
      await pdaFreezeBoxCodes({
        boxCodes,
        reason: reason.value.trim()
      })
    } else {
      await pdaUnfreezeBoxCodes({
        boxCodes,
        reason: reason.value.trim() || undefined
      })
    }
    
    // 记录操作
    operationRecords.value.unshift({
      count: scannedBoxCodes.value.length,
      action: activeTab.value,
      reason: reason.value.trim() || '-',
      time: new Date().toLocaleTimeString()
    })
    
    scanSuccess(`${actionText}成功`)
    showToast({
      message: `${actionText}成功`,
      type: 'success'
    })
    
    // 清空已扫描列表
    scannedBoxCodes.value = []
    reason.value = ''
  } catch (error) {
    scanError(`${actionText}失败`)
    const errMsg = (error as Error).message || `${actionText}失败`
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
.freeze-page {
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

<template>
  <div class="quality-page">
    <van-nav-bar
      title="质量状态修改"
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
              <van-tag :type="getQualityType(box.qualityStatus)">
                {{ getQualityText(box.qualityStatus) }}
              </van-tag>
            </template>
          </van-cell>
          <template #right>
            <van-button square type="danger" text="删除" @click="removeBoxCode(index)" />
          </template>
        </van-swipe-cell>
        <van-cell :title="`共 ${scannedBoxCodes.length} 个箱码`" />
      </van-cell-group>
      
      <!-- 质量状态选择 -->
      <van-cell-group inset title="修改为" v-if="scannedBoxCodes.length > 0">
        <van-radio-group v-model="newQualityStatus">
          <van-cell-group>
            <van-cell title="良品" clickable @click="newQualityStatus = 'good'">
              <template #right-icon>
                <van-radio name="good" />
              </template>
            </van-cell>
            <van-cell title="次品" clickable @click="newQualityStatus = 'defective'">
              <template #right-icon>
                <van-radio name="defective" />
              </template>
            </van-cell>
            <van-cell title="待检" clickable @click="newQualityStatus = 'pending_check'">
              <template #right-icon>
                <van-radio name="pending_check" />
              </template>
            </van-cell>
          </van-cell-group>
        </van-radio-group>
        
        <van-field
          v-model="reason"
          type="textarea"
          label="变更原因"
          placeholder="请输入变更原因（必填）"
          rows="2"
          autosize
        />
        
        <div class="action-buttons">
          <van-button type="primary" block @click="confirmUpdate" :disabled="!canSubmit" :loading="submitting">
            确认修改
          </van-button>
        </div>
      </van-cell-group>
      
      <!-- 操作记录 -->
      <van-cell-group inset title="操作记录" v-if="operationRecords.length > 0">
        <van-cell
          v-for="(record, index) in operationRecords"
          :key="index"
          :title="`${record.count} 个箱码`"
          :label="`${getQualityText(record.oldStatus)} → ${getQualityText(record.newStatus)}`"
          :value="record.time"
        />
      </van-cell-group>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, showConfirmDialog } from 'vant'
import { scanBoxCode, pdaUpdateQualityStatus, type BoxCodeInfo } from '@/api/pda'
import { scanSuccess, scanError } from '@/utils/feedback'

const router = useRouter()

const scanCode = ref('')
const scannedBoxCodes = ref<BoxCodeInfo[]>([])
const newQualityStatus = ref<'good' | 'defective' | 'pending_check'>('good')
const reason = ref('')
const scanning = ref(false)
const submitting = ref(false)
const operationRecords = ref<Array<{
  count: number
  oldStatus: string
  newStatus: string
  time: string
}>>([])

const canSubmit = computed(() => {
  return scannedBoxCodes.value.length > 0 && reason.value.trim() !== ''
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
    scannedBoxCodes.value.push(res.data)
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

async function confirmUpdate() {
  if (!canSubmit.value) {
    return
  }
  
  try {
    await showConfirmDialog({
      title: '确认修改',
      message: `确定将 ${scannedBoxCodes.value.length} 个箱码的质量状态修改为"${getQualityText(newQualityStatus.value)}"吗？`
    })
  } catch {
    return
  }
  
  submitting.value = true
  try {
    await pdaUpdateQualityStatus({
      boxCodes: scannedBoxCodes.value.map(b => b.boxCode),
      qualityStatus: newQualityStatus.value,
      reason: reason.value.trim()
    })
    
    // 记录操作
    const oldStatus = scannedBoxCodes.value[0]?.qualityStatus || 'unknown'
    operationRecords.value.unshift({
      count: scannedBoxCodes.value.length,
      oldStatus: oldStatus,
      newStatus: newQualityStatus.value,
      time: new Date().toLocaleTimeString()
    })
    
    scanSuccess('修改成功')
    showToast({
      message: '质量状态修改成功',
      type: 'success'
    })
    
    // 清空已扫描列表
    scannedBoxCodes.value = []
    reason.value = ''
  } catch (error) {
    scanError('修改失败')
    const errMsg = (error as Error).message || '修改失败'
    showToast({
      message: errMsg,
      type: 'fail'
    })
  } finally {
    submitting.value = false
  }
}

function getQualityType(status: string): 'success' | 'warning' | 'danger' {
  const map: Record<string, 'success' | 'warning' | 'danger'> = {
    good: 'success',
    defective: 'danger',
    pending_check: 'warning'
  }
  return map[status] || 'warning'
}

function getQualityText(status: string): string {
  const map: Record<string, string> = {
    good: '良品',
    defective: '次品',
    pending_check: '待检'
  }
  return map[status] || status
}
</script>

<style scoped>
.quality-page {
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

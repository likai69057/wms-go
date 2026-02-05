<template>
  <div class="trace-page">
    <van-nav-bar
      title="箱码追溯"
      left-arrow
      @click-left="router.back()"
    />
    
    <div class="scan-content">
      <!-- 扫码输入 -->
      <van-cell-group inset title="扫码查询">
        <van-field
          v-model="scanCode"
          placeholder="扫描或输入箱码"
          clearable
          @keyup.enter="handleScan"
        >
          <template #button>
            <van-button size="small" type="primary" @click="handleScan" :loading="loading">
              查询
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 箱码基本信息 -->
      <van-cell-group inset title="箱码信息" v-if="traceData">
        <van-cell title="箱码" :value="traceData.boxCode" />
        <van-cell title="成品编码" :value="traceData.productCode" />
        <van-cell title="成品名称" :value="traceData.productName" />
        <van-cell title="批次号" :value="traceData.batchNo" />
      </van-cell-group>
      
      <!-- 流转时间线 -->
      <van-cell-group inset title="流转记录" v-if="traceData && traceData.traces.length > 0">
        <div class="timeline-container">
          <van-steps direction="vertical" :active="traceData.traces.length">
            <van-step v-for="(trace, index) in traceData.traces" :key="index">
              <div class="trace-item">
                <div class="trace-header">
                  <van-tag :type="getTraceTypeColor(trace.action)">
                    {{ trace.actionText }}
                  </van-tag>
                  <span class="trace-time">{{ formatTime(trace.createdAt) }}</span>
                </div>
                <p class="trace-desc" v-if="trace.remark">{{ trace.remark }}</p>
                <div class="trace-detail" v-if="trace.fromLocation || trace.toLocation">
                  <span v-if="trace.fromLocation">{{ trace.fromLocation }}</span>
                  <van-icon v-if="trace.fromLocation && trace.toLocation" name="arrow" />
                  <span v-if="trace.toLocation">{{ trace.toLocation }}</span>
                </div>
                <div class="trace-qty" v-if="trace.quantityBefore !== null || trace.quantityAfter !== null">
                  <span>数量: </span>
                  <span v-if="trace.quantityBefore !== null">{{ trace.quantityBefore }}</span>
                  <van-icon v-if="trace.quantityBefore !== null && trace.quantityAfter !== null" name="arrow" />
                  <span v-if="trace.quantityAfter !== null">{{ trace.quantityAfter }}</span>
                </div>
                <p class="trace-order" v-if="trace.relatedOrderNo">单号: {{ trace.relatedOrderNo }}</p>
              </div>
            </van-step>
          </van-steps>
        </div>
      </van-cell-group>
      
      <!-- 空状态 -->
      <van-empty v-if="traceData && traceData.traces.length === 0" description="暂无流转记录" />
      <van-empty v-if="!traceData && searched" description="未找到箱码信息" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { pdaGetTraceByCode, type TraceByCodeResponse } from '@/api/pda'
import { scanSuccess, scanError } from '@/utils/feedback'

const router = useRouter()

const scanCode = ref('')
const traceData = ref<TraceByCodeResponse | null>(null)
const loading = ref(false)
const searched = ref(false)

async function handleScan() {
  if (!scanCode.value.trim()) {
    return
  }
  
  const code = scanCode.value.trim()
  loading.value = true
  searched.value = true
  
  try {
    const res = await pdaGetTraceByCode(code)
    traceData.value = res.data
    scanSuccess('查询成功')
  } catch (error) {
    scanError('查询失败')
    showToast({
      message: '箱码不存在或查询失败',
      type: 'fail'
    })
    traceData.value = null
  } finally {
    loading.value = false
  }
}

function getTraceTypeColor(action: string): 'primary' | 'success' | 'warning' | 'danger' {
  const map: Record<string, 'primary' | 'success' | 'warning' | 'danger'> = {
    inbound: 'primary',
    putaway: 'success',
    transfer: 'primary',
    split: 'warning',
    quality_change: 'warning',
    freeze: 'danger',
    unfreeze: 'success',
    pick: 'primary',
    scrap: 'danger',
    cancel_pick: 'warning'
  }
  return map[action] || 'primary'
}

function formatTime(timeStr: string): string {
  if (!timeStr) return ''
  const date = new Date(timeStr)
  return date.toLocaleString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}
</script>

<style scoped>
.trace-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.scan-content {
  padding: 12px 0;
}

.van-cell-group {
  margin-bottom: 12px;
}

.timeline-container {
  padding: 12px 16px;
}

.trace-item {
  padding-bottom: 8px;
}

.trace-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}

.trace-time {
  font-size: 12px;
  color: #969799;
}

.trace-desc {
  font-size: 14px;
  color: #323233;
  margin: 4px 0;
}

.trace-detail {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #646566;
  margin: 4px 0;
}

.trace-operator {
  font-size: 12px;
  color: #969799;
  margin: 4px 0;
}

.trace-qty {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #646566;
  margin: 4px 0;
}

.trace-order {
  font-size: 12px;
  color: #969799;
  margin: 4px 0;
}

.van-step {
  padding-bottom: 16px;
}
</style>

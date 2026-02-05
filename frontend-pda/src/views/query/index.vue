<template>
  <div class="query-page">
    <van-nav-bar
      title="箱码查询"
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
            <van-button size="small" type="primary" @click="handleScan">
              查询
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 箱码详情 -->
      <van-cell-group inset title="箱码详情" v-if="boxCodeInfo">
        <van-cell title="箱码" :value="boxCodeInfo.boxCode" />
        <van-cell title="成品编码" :value="boxCodeInfo.productCode" />
        <van-cell title="成品名称" :value="boxCodeInfo.productName" />
        <van-cell title="规格" :value="boxCodeInfo.productSpec" />
        <van-cell title="数量" :value="boxCodeInfo.quantity" />
        <van-cell title="批次号" :value="boxCodeInfo.batchNo" />
        <van-cell title="库位" :value="boxCodeInfo.locationCode" />
        <van-cell title="状态">
          <template #value>
            <van-tag :type="getStatusType(boxCodeInfo.status)">
              {{ getStatusText(boxCodeInfo.status) }}
            </van-tag>
          </template>
        </van-cell>
        <van-cell title="质量状态">
          <template #value>
            <van-tag :type="getQualityType(boxCodeInfo.qualityStatus)">
              {{ getQualityText(boxCodeInfo.qualityStatus) }}
            </van-tag>
          </template>
        </van-cell>
        <van-cell title="生产日期" :value="boxCodeInfo.productionDate" />
        <van-cell title="过期日期" :value="boxCodeInfo.expiryDate || '-'" />
        <van-cell title="是否冻结">
          <template #value>
            <van-tag :type="boxCodeInfo.isFrozen ? 'danger' : 'success'">
              {{ boxCodeInfo.isFrozen ? '已冻结' : '正常' }}
            </van-tag>
          </template>
        </van-cell>
      </van-cell-group>
      
      <!-- 流转记录 -->
      <van-cell-group inset title="流转记录" v-if="traceRecords.length > 0">
        <van-steps direction="vertical" :active="traceRecords.length">
          <van-step v-for="(record, index) in traceRecords" :key="index">
            <h3>{{ getActionText(record.action) }}</h3>
            <p>{{ record.createdAt }}</p>
            <p v-if="record.fromLocation || record.toLocation">
              {{ record.fromLocation }} → {{ record.toLocation }}
            </p>
            <p v-if="record.quantityChange">数量变化: {{ record.quantityChange }}</p>
            <p v-if="record.relatedOrderNo">关联单号: {{ record.relatedOrderNo }}</p>
            <p>操作人: {{ record.operatorName }}</p>
          </van-step>
        </van-steps>
      </van-cell-group>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { getBoxCodeDetail, getBoxCodeTrace, type BoxCodeInfo } from '@/api/pda'
import { scanSuccess, scanError } from '@/utils/feedback'

const router = useRouter()

const scanCode = ref('')
const boxCodeInfo = ref<BoxCodeInfo | null>(null)
const traceRecords = ref<Array<{
  id: number
  action: string
  fromLocation: string
  toLocation: string
  quantityChange: number
  relatedOrderNo: string
  operatorName: string
  createdAt: string
  remark: string
}>>([])

async function handleScan() {
  if (!scanCode.value.trim()) {
    return
  }
  
  const code = scanCode.value.trim()
  
  try {
    // 获取箱码详情
    const detailRes = await getBoxCodeDetail(code)
    boxCodeInfo.value = detailRes.data
    
    // 获取流转记录
    const traceRes = await getBoxCodeTrace(code)
    traceRecords.value = traceRes.data
    
    scanSuccess('查询成功')
  } catch (error) {
    scanError('查询失败')
    showToast({
      message: '箱码不存在或查询失败',
      type: 'fail'
    })
    boxCodeInfo.value = null
    traceRecords.value = []
  }
}

function getStatusType(status: string): 'primary' | 'success' | 'warning' | 'danger' {
  const map: Record<string, 'primary' | 'success' | 'warning' | 'danger'> = {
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
    pending_putaway: '待上架',
    on_shelf: '已上架',
    picked: '已出库',
    scrapped: '已报损',
    split: '已拆完'
  }
  return map[status] || status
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

function getActionText(action: string): string {
  const map: Record<string, string> = {
    inbound: '入库',
    putaway: '上架',
    pick: '拣货',
    transfer: '调拨',
    split: '拆箱',
    scrap: '报损',
    freeze: '冻结',
    unfreeze: '解冻',
    quality_change: '质量状态变更'
  }
  return map[action] || action
}
</script>

<style scoped>
.query-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.scan-content {
  padding: 12px 0;
}

.van-cell-group {
  margin-bottom: 12px;
}

.van-step h3 {
  font-size: 14px;
  margin-bottom: 4px;
}

.van-step p {
  font-size: 12px;
  color: #969799;
  margin: 2px 0;
}
</style>

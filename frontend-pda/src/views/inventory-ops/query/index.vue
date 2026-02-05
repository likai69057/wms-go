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
            <van-button size="small" type="primary" @click="handleScan" :loading="loading">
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
        <van-cell title="单位" :value="boxCodeInfo.productUnit" />
        <van-cell title="数量">
          <template #value>
            <span class="quantity-value">{{ boxCodeInfo.quantity }}</span>
          </template>
        </van-cell>
        <van-cell title="批次号" :value="boxCodeInfo.batchNo" />
        <van-cell title="库位" :value="boxCodeInfo.locationCode || '-'" />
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
        <van-cell title="冻结状态">
          <template #value>
            <van-tag :type="boxCodeInfo.isFrozen ? 'danger' : 'success'">
              {{ boxCodeInfo.isFrozen ? '已冻结' : '正常' }}
            </van-tag>
          </template>
        </van-cell>
        <van-cell title="生产日期" :value="boxCodeInfo.productionDate" />
        <van-cell title="过期日期" :value="boxCodeInfo.expiryDate || '-'" />
        <van-cell v-if="boxCodeInfo.isPreAllocated" title="预分配">
          <template #value>
            <van-tag type="warning">已预分配</van-tag>
          </template>
        </van-cell>
        <van-cell v-if="boxCodeInfo.salesOrderNo" title="销售订单" :value="boxCodeInfo.salesOrderNo" />
        <van-cell v-if="boxCodeInfo.customerName" title="客户" :value="boxCodeInfo.customerName" />
      </van-cell-group>
      
      <!-- 空状态 -->
      <van-empty v-if="!boxCodeInfo && searched" description="未找到箱码信息" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { scanBoxCode, type BoxCodeInfo } from '@/api/pda'
import { scanSuccess, scanError } from '@/utils/feedback'

const router = useRouter()

const scanCode = ref('')
const boxCodeInfo = ref<BoxCodeInfo | null>(null)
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
    const res = await scanBoxCode(code)
    boxCodeInfo.value = res.data
    scanSuccess('查询成功')
  } catch (error) {
    scanError('查询失败')
    showToast({
      message: '箱码不存在或查询失败',
      type: 'fail'
    })
    boxCodeInfo.value = null
  } finally {
    loading.value = false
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

.quantity-value {
  font-size: 16px;
  font-weight: bold;
  color: #1989fa;
}
</style>

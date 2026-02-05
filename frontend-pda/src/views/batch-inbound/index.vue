<template>
  <div class="batch-inbound-page">
    <van-nav-bar
      title="预分配批量入库"
      left-arrow
      @click-left="router.back()"
    />
    
    <div class="content">
      <!-- 加载中 -->
      <div v-if="loading" class="loading-container">
        <van-loading size="48px" vertical>正在处理入库...</van-loading>
      </div>
      
      <!-- 成功状态 -->
      <div v-else-if="result" class="result-container">
        <van-icon 
          :name="result.failedCount > 0 ? 'warning-o' : 'checked'" 
          :color="result.failedCount > 0 ? '#ff976a' : '#07c160'"
          size="64"
        />
        <h2 class="result-title">{{ result.failedCount > 0 ? '部分入库成功' : '批量入库成功' }}</h2>
        
        <van-cell-group inset style="margin-top: 20px;">
          <van-cell title="成功箱数" :value="`${result.successCount} 箱`" />
          <van-cell title="失败箱数" :value="`${result.failedCount} 箱`" v-if="result.failedCount > 0" />
          <van-cell title="入库总数量" :value="result.totalQuantity.toString()" />
          <van-cell title="入库库位" :value="result.locationCode" />
        </van-cell-group>
        
        <div v-if="result.failedCodes && result.failedCodes.length > 0" style="margin-top: 16px;">
          <van-cell-group inset title="失败箱码">
            <van-cell v-for="code in result.failedCodes" :key="code" :title="code" />
          </van-cell-group>
        </div>
        
        <div class="action-buttons">
          <van-button type="primary" block @click="router.push('/')">返回首页</van-button>
        </div>
      </div>
      
      <!-- 错误状态 -->
      <div v-else-if="error" class="error-container">
        <van-icon name="cross" color="#ee0a24" size="64" />
        <h2 class="error-title">入库失败</h2>
        <p class="error-message">{{ error }}</p>
        
        <div class="action-buttons">
          <van-button type="primary" block @click="router.push('/')">返回首页</van-button>
          <van-button block @click="retry" style="margin-top: 12px;">重试</van-button>
        </div>
      </div>
      
      <!-- 无效参数 -->
      <div v-else-if="!boxCodes.length" class="error-container">
        <van-icon name="info-o" color="#969799" size="64" />
        <h2 class="error-title">无效的入库请求</h2>
        <p class="error-message">未找到有效的箱码信息</p>
        
        <div class="action-buttons">
          <van-button type="primary" block @click="router.push('/')">返回首页</van-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { showToast } from 'vant'
import { batchInbound, type BatchInboundResponse } from '@/api/pda'

const router = useRouter()
const route = useRoute()

const loading = ref(false)
const result = ref<BatchInboundResponse | null>(null)
const error = ref('')
const boxCodes = ref<string[]>([])

onMounted(() => {
  // 从URL参数获取箱码列表
  const codesParam = route.query.codes as string
  if (codesParam) {
    boxCodes.value = codesParam.split(',').filter(c => c.trim())
    if (boxCodes.value.length > 0) {
      processBatchInbound()
    }
  }
})

async function processBatchInbound() {
  if (boxCodes.value.length === 0) {
    error.value = '没有有效的箱码'
    return
  }
  
  loading.value = true
  error.value = ''
  result.value = null
  
  try {
    const res = await batchInbound({
      boxCodes: boxCodes.value,
      locationId: 0  // 自动使用直发区库位
    })
    
    result.value = res.data
    
    if (res.data.failedCount > 0) {
      showToast({
        message: `成功${res.data.successCount}箱，失败${res.data.failedCount}箱`,
        type: 'fail'
      })
    } else {
      showToast({
        message: `批量入库成功 ${res.data.successCount} 箱`,
        type: 'success'
      })
    }
  } catch (err: unknown) {
    error.value = err instanceof Error ? err.message : '批量入库失败'
    showToast({
      message: error.value,
      type: 'fail'
    })
  } finally {
    loading.value = false
  }
}

function retry() {
  processBatchInbound()
}
</script>

<style scoped>
.batch-inbound-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.content {
  padding: 20px 16px;
}

.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
}

.result-container,
.error-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 40px;
}

.result-title,
.error-title {
  margin-top: 16px;
  font-size: 20px;
  font-weight: 500;
  color: #323233;
}

.error-message {
  margin-top: 8px;
  font-size: 14px;
  color: #969799;
  text-align: center;
}

.action-buttons {
  width: 100%;
  margin-top: 32px;
  padding: 0 16px;
}
</style>

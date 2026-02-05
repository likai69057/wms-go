<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>箱码追溯</span>
          <div class="header-buttons">
            <el-button
              v-if="currentTraceData"
              type="success"
              icon="Download"
              @click="handleExport"
            >导出报告</el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryForm" inline class="search-form">
        <el-form-item label="查询方式">
          <el-radio-group v-model="queryType" @change="handleQueryTypeChange">
            <el-radio-button value="code">按箱码</el-radio-button>
            <el-radio-button value="batch">按批次</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="queryType === 'code'" label="箱码">
          <el-input
            v-model="queryForm.boxCode"
            placeholder="请输入箱码"
            clearable
            style="width: 280px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item v-else label="批次号">
          <el-input
            v-model="queryForm.batchNo"
            placeholder="请输入批次号"
            clearable
            style="width: 200px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">查询</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 查询结果 - 按箱码 -->
      <div v-if="queryType === 'code' && codeTraceData" class="trace-result">
        <!-- 箱码基本信息 -->
        <el-descriptions :column="4" border size="small" class="trace-info">
          <el-descriptions-item label="箱码">{{ codeTraceData.boxCode }}</el-descriptions-item>
          <el-descriptions-item label="成品编码">{{ codeTraceData.productCode }}</el-descriptions-item>
          <el-descriptions-item label="成品名称">{{ codeTraceData.productName }}</el-descriptions-item>
          <el-descriptions-item label="批次号">{{ codeTraceData.batchNo }}</el-descriptions-item>
        </el-descriptions>

        <!-- 流转时间线 -->
        <div class="timeline-container">
          <div class="timeline-header">
            <span>流转时间线</span>
            <span class="trace-count">共 {{ codeTraceData.traces.length }} 条记录</span>
          </div>
          <el-timeline v-if="codeTraceData.traces.length > 0">
            <el-timeline-item
              v-for="trace in codeTraceData.traces"
              :key="trace.id"
              :timestamp="trace.createdAt"
              :type="getTimelineType(trace.action)"
              placement="top"
            >
              <el-card shadow="hover" class="trace-card">
                <div class="trace-card-header">
                  <el-tag :type="getActionTagType(trace.action)" size="small">
                    {{ trace.actionText }}
                  </el-tag>
                  <span v-if="trace.relatedOrderNo" class="related-order">
                    关联单号: {{ trace.relatedOrderNo }}
                  </span>
                </div>
                <div class="trace-card-content">
                  <!-- 库位变更 -->
                  <div v-if="trace.fromLocation || trace.toLocation" class="trace-detail">
                    <span class="detail-label">库位:</span>
                    <span v-if="trace.fromLocation">{{ trace.fromLocation }}</span>
                    <span v-if="trace.fromLocation && trace.toLocation"> → </span>
                    <span v-if="trace.toLocation">{{ trace.toLocation }}</span>
                  </div>
                  <!-- 数量变更 -->
                  <div v-if="trace.quantityBefore !== null || trace.quantityAfter !== null" class="trace-detail">
                    <span class="detail-label">数量:</span>
                    <span v-if="trace.quantityBefore !== null">{{ trace.quantityBefore }}</span>
                    <span v-if="trace.quantityBefore !== null && trace.quantityAfter !== null"> → </span>
                    <span v-if="trace.quantityAfter !== null">{{ trace.quantityAfter }}</span>
                    <span v-if="trace.quantityChange !== null" class="quantity-change" :class="{ positive: trace.quantityChange > 0, negative: trace.quantityChange < 0 }">
                      ({{ trace.quantityChange > 0 ? '+' : '' }}{{ trace.quantityChange }})
                    </span>
                  </div>
                  <!-- 备注 -->
                  <div v-if="trace.remark" class="trace-detail">
                    <span class="detail-label">备注:</span>
                    <span>{{ trace.remark }}</span>
                  </div>
                </div>
              </el-card>
            </el-timeline-item>
          </el-timeline>
          <el-empty v-else description="暂无流转记录" />
        </div>
      </div>

      <!-- 查询结果 - 按批次 -->
      <div v-else-if="queryType === 'batch' && batchTraceData" class="trace-result">
        <!-- 批次基本信息 -->
        <el-descriptions :column="4" border size="small" class="trace-info">
          <el-descriptions-item label="批次号">{{ batchTraceData.batchNo }}</el-descriptions-item>
          <el-descriptions-item label="成品编码">{{ batchTraceData.productCode || '-' }}</el-descriptions-item>
          <el-descriptions-item label="成品名称">{{ batchTraceData.productName || '-' }}</el-descriptions-item>
          <el-descriptions-item label="总记录数">{{ batchTraceData.totalTraces }}</el-descriptions-item>
        </el-descriptions>

        <!-- 箱码列表 -->
        <div class="batch-box-codes">
          <div class="batch-header">
            <span>批次箱码列表</span>
            <span class="box-count">共 {{ batchTraceData.boxCodes.length }} 个箱码</span>
          </div>
          <el-collapse v-if="batchTraceData.boxCodes.length > 0" v-model="activeBoxCodes">
            <el-collapse-item
              v-for="boxCodeItem in batchTraceData.boxCodes"
              :key="boxCodeItem.boxCode"
              :name="boxCodeItem.boxCode"
            >
              <template #title>
                <div class="collapse-title">
                  <span class="box-code-label">{{ boxCodeItem.boxCode }}</span>
                  <el-tag size="small" type="info">{{ boxCodeItem.traces.length }} 条记录</el-tag>
                </div>
              </template>
              <el-timeline v-if="boxCodeItem.traces.length > 0" class="inner-timeline">
                <el-timeline-item
                  v-for="trace in boxCodeItem.traces"
                  :key="trace.id"
                  :timestamp="trace.createdAt"
                  :type="getTimelineType(trace.action)"
                  placement="top"
                >
                  <div class="trace-item-simple">
                    <el-tag :type="getActionTagType(trace.action)" size="small">
                      {{ trace.actionText }}
                    </el-tag>
                    <span v-if="trace.fromLocation || trace.toLocation" class="location-info">
                      <span v-if="trace.fromLocation">{{ trace.fromLocation }}</span>
                      <span v-if="trace.fromLocation && trace.toLocation"> → </span>
                      <span v-if="trace.toLocation">{{ trace.toLocation }}</span>
                    </span>
                    <span v-if="trace.relatedOrderNo" class="order-info">
                      {{ trace.relatedOrderNo }}
                    </span>
                    <span v-if="trace.remark" class="remark-info">
                      {{ trace.remark }}
                    </span>
                  </div>
                </el-timeline-item>
              </el-timeline>
            </el-collapse-item>
          </el-collapse>
          <el-empty v-else description="该批次暂无箱码记录" />
        </div>
      </div>

      <!-- 空状态 -->
      <el-empty v-else-if="!loading && searched" description="未找到追溯记录，请检查输入的箱码或批次号" />
      <el-empty v-else-if="!loading && !searched" description="请输入箱码或批次号进行查询" />

      <!-- 加载状态 -->
      <div v-if="loading" class="loading-container">
        <el-skeleton :rows="5" animated />
      </div>
    </el-card>
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { ElMessage } from 'element-plus'
import {
  getTraceByCode,
  getTraceByBatch,
  exportTraceReport,
  type TraceByCodeResponse,
  type TraceByBatchResponse,
  type TraceAction
} from '@/api/inventory'

// 查询类型
const queryType = ref<'code' | 'batch'>('code')

// 查询表单
const queryForm = reactive({
  boxCode: '',
  batchNo: ''
})

// 状态
const loading = ref(false)
const searched = ref(false)

// 查询结果
const codeTraceData = ref<TraceByCodeResponse | null>(null)
const batchTraceData = ref<TraceByBatchResponse | null>(null)

// 当前追溯数据（用于导出）
const currentTraceData = computed(() => {
  if (queryType.value === 'code') {
    return codeTraceData.value
  }
  return batchTraceData.value
})

// 批次箱码展开状态
const activeBoxCodes = ref<string[]>([])

// 查询类型变化
function handleQueryTypeChange() {
  codeTraceData.value = null
  batchTraceData.value = null
  searched.value = false
}

// 搜索
async function handleSearch() {
  if (queryType.value === 'code') {
    if (!queryForm.boxCode.trim()) {
      ElMessage.warning('请输入箱码')
      return
    }
    await searchByCode()
  } else {
    if (!queryForm.batchNo.trim()) {
      ElMessage.warning('请输入批次号')
      return
    }
    await searchByBatch()
  }
}

// 按箱码搜索
async function searchByCode() {
  loading.value = true
  searched.value = true
  codeTraceData.value = null
  
  try {
    const res = await getTraceByCode(queryForm.boxCode.trim())
    codeTraceData.value = res.data
  } catch (error: any) {
    console.error('查询追溯记录失败:', error)
    if (error.response?.status === 404) {
      ElMessage.warning('箱码不存在')
    } else {
      ElMessage.error(error.response?.data?.message || '查询追溯记录失败')
    }
  } finally {
    loading.value = false
  }
}

// 按批次搜索
async function searchByBatch() {
  loading.value = true
  searched.value = true
  batchTraceData.value = null
  activeBoxCodes.value = []
  
  try {
    const res = await getTraceByBatch(queryForm.batchNo.trim())
    batchTraceData.value = res.data
    // 默认展开第一个箱码
    if (res.data.boxCodes.length > 0) {
      activeBoxCodes.value = [res.data.boxCodes[0].boxCode]
    }
  } catch (error: any) {
    console.error('查询批次追溯记录失败:', error)
    ElMessage.error(error.response?.data?.message || '查询批次追溯记录失败')
  } finally {
    loading.value = false
  }
}

// 重置
function handleReset() {
  queryForm.boxCode = ''
  queryForm.batchNo = ''
  codeTraceData.value = null
  batchTraceData.value = null
  searched.value = false
  activeBoxCodes.value = []
}

// 导出报告
async function handleExport() {
  if (queryType.value === 'code' && codeTraceData.value) {
    try {
      const res = await exportTraceReport(codeTraceData.value.boxCode)
      // 创建下载链接
      const blob = new Blob([res.data as BlobPart], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' })
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `追溯报告_${codeTraceData.value.boxCode}_${new Date().toISOString().slice(0, 10)}.xlsx`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      window.URL.revokeObjectURL(url)
      ElMessage.success('导出成功')
    } catch (error: any) {
      console.error('导出追溯报告失败:', error)
      ElMessage.error('导出追溯报告失败')
    }
  } else {
    ElMessage.info('批次追溯报告导出功能开发中')
  }
}

// 获取时间线类型
function getTimelineType(action: string): 'primary' | 'success' | 'warning' | 'danger' | 'info' {
  switch (action as TraceAction) {
    case 'inbound':
      return 'primary'
    case 'putaway':
      return 'success'
    case 'transfer':
      return 'info'
    case 'split':
      return 'warning'
    case 'quality_change':
      return 'warning'
    case 'freeze':
      return 'danger'
    case 'unfreeze':
      return 'success'
    case 'pick':
      return 'primary'
    case 'scrap':
      return 'danger'
    case 'cancel_pick':
      return 'info'
    default:
      return 'info'
  }
}

// 获取操作标签类型
function getActionTagType(action: string): 'primary' | 'success' | 'warning' | 'danger' | 'info' {
  switch (action as TraceAction) {
    case 'inbound':
      return 'primary'
    case 'putaway':
      return 'success'
    case 'transfer':
      return 'info'
    case 'split':
      return 'warning'
    case 'quality_change':
      return 'warning'
    case 'freeze':
      return 'danger'
    case 'unfreeze':
      return 'success'
    case 'pick':
      return 'primary'
    case 'scrap':
      return 'danger'
    case 'cancel_pick':
      return 'info'
    default:
      return 'info'
  }
}
</script>


<style scoped>
.page-container {
  height: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-buttons {
  display: flex;
  gap: 10px;
}

.search-form {
  margin-bottom: 16px;
}

.trace-result {
  margin-top: 16px;
}

.trace-info {
  margin-bottom: 20px;
}

.timeline-container {
  background: #fafafa;
  border-radius: 8px;
  padding: 20px;
}

.timeline-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  font-weight: bold;
  font-size: 16px;
}

.trace-count {
  font-weight: normal;
  font-size: 14px;
  color: #909399;
}

.trace-card {
  max-width: 500px;
}

.trace-card-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}

.related-order {
  font-size: 12px;
  color: #909399;
}

.trace-card-content {
  font-size: 14px;
}

.trace-detail {
  margin-bottom: 4px;
  color: #606266;
}

.detail-label {
  color: #909399;
  margin-right: 8px;
}

.quantity-change {
  margin-left: 8px;
  font-weight: bold;
}

.quantity-change.positive {
  color: #67c23a;
}

.quantity-change.negative {
  color: #f56c6c;
}

.batch-box-codes {
  background: #fafafa;
  border-radius: 8px;
  padding: 20px;
}

.batch-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  font-weight: bold;
  font-size: 16px;
}

.box-count {
  font-weight: normal;
  font-size: 14px;
  color: #909399;
}

.collapse-title {
  display: flex;
  align-items: center;
  gap: 12px;
}

.box-code-label {
  font-family: monospace;
  font-weight: 500;
}

.inner-timeline {
  padding: 10px 0 0 20px;
}

.trace-item-simple {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.location-info {
  color: #606266;
  font-size: 13px;
}

.order-info {
  color: #909399;
  font-size: 12px;
}

.remark-info {
  color: #909399;
  font-size: 12px;
  font-style: italic;
}

.loading-container {
  padding: 20px;
}

:deep(.el-timeline-item__timestamp) {
  font-size: 12px;
}

:deep(.el-collapse-item__header) {
  font-size: 14px;
}
</style>

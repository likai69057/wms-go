<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>效期管理</span>
          <div class="header-buttons">
            <el-button type="success" icon="Download" @click="handleExport">导出报表</el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="查询类型">
          <el-radio-group v-model="queryType" @change="handleQueryTypeChange">
            <el-radio-button value="warning">临期成品</el-radio-button>
            <el-radio-button value="expired">已过期成品</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="queryType === 'warning'" label="临期天数">
          <el-select v-model="queryParams.warningDays" style="width: 120px" @change="handleSearch">
            <el-option label="7天内" :value="7" />
            <el-option label="15天内" :value="15" />
            <el-option label="30天内" :value="30" />
            <el-option label="60天内" :value="60" />
            <el-option label="90天内" :value="90" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="queryType === 'warning'" label="天数范围">
          <el-input-number
            v-model="queryParams.minDays"
            :min="0"
            :max="queryParams.maxDays || 999"
            placeholder="最小"
            style="width: 100px"
            controls-position="right"
          />
          <span style="margin: 0 8px">-</span>
          <el-input-number
            v-model="queryParams.maxDays"
            :min="queryParams.minDays || 0"
            :max="999"
            placeholder="最大"
            style="width: 100px"
            controls-position="right"
          />
        </el-form-item>
        <el-form-item label="仓库">
          <el-select v-model="queryParams.warehouseId" placeholder="全部" clearable style="width: 150px">
            <el-option v-for="w in warehouseOptions" :key="w.id" :label="w.name" :value="w.id" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 统计信息 -->
      <div class="summary-container">
        <el-descriptions :column="3" border size="small">
          <el-descriptions-item label="查询类型">
            <el-tag :type="queryType === 'warning' ? 'warning' : 'danger'" size="small">
              {{ queryType === 'warning' ? '临期成品' : '已过期成品' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="记录总数">
            <span class="summary-value">{{ total }}</span>
          </el-descriptions-item>
          <el-descriptions-item v-if="queryType === 'warning'" label="临期天数">
            <span class="summary-value warning">{{ queryParams.warningDays }}天内</span>
          </el-descriptions-item>
        </el-descriptions>
      </div>

      <!-- 效期列表 -->
      <el-table v-loading="loading" :data="expiryList" border stripe>
        <el-table-column prop="code" label="箱码" width="200" show-overflow-tooltip />
        <el-table-column prop="productCode" label="成品编码" width="120" />
        <el-table-column prop="productName" label="成品名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="productSpec" label="规格" width="100" show-overflow-tooltip />
        <el-table-column prop="batchNo" label="批次号" width="120" />
        <el-table-column prop="quantity" label="数量" width="80" align="right" />
        <el-table-column prop="locationCode" label="库位" width="100">
          <template #default="{ row }">
            {{ row.locationCode || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="productionDate" label="生产日期" width="110" />
        <el-table-column prop="expiryDate" label="过期日期" width="110" />
        <el-table-column label="距过期天数" width="110" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.daysToExpiry < 0" type="danger" size="small">
              已过期{{ Math.abs(row.daysToExpiry) }}天
            </el-tag>
            <el-tag v-else-if="row.daysToExpiry <= 7" type="danger" size="small">
              {{ row.daysToExpiry }}天
            </el-tag>
            <el-tag v-else-if="row.daysToExpiry <= 30" type="warning" size="small">
              {{ row.daysToExpiry }}天
            </el-tag>
            <el-tag v-else type="info" size="small">
              {{ row.daysToExpiry }}天
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="qualityStatus" label="质量状态" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="getQualityStatusType(row.qualityStatus)" size="small">
              {{ getQualityStatusText(row.qualityStatus) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="isFrozen" label="冻结" width="70" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.isFrozen" type="danger" size="small">是</el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="queryParams.page"
          v-model:page-size="queryParams.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import {
  getExpiryWarning,
  getExpiredList,
  exportExpiryReport,
  type ExpiryQueryParams,
  type ExpiryBoxCodeItem
} from '@/api/inventory'
import { getWarehouseOptions, type WarehouseOption } from '@/api/warehouse'

// 查询类型
const queryType = ref<'warning' | 'expired'>('warning')

// 查询参数
const queryParams = reactive<ExpiryQueryParams>({
  page: 1,
  pageSize: 20,
  warningDays: 30,
  minDays: undefined,
  maxDays: undefined,
  warehouseId: undefined
})

// 列表数据
const loading = ref(false)
const expiryList = ref<ExpiryBoxCodeItem[]>([])
const total = ref(0)

// 下拉选项
const warehouseOptions = ref<WarehouseOption[]>([])

// 获取仓库选项
async function fetchWarehouseOptions() {
  try {
    const res = await getWarehouseOptions()
    warehouseOptions.value = res.data || []
  } catch (error) {
    console.error('获取仓库选项失败:', error)
  }
}

// 获取效期列表
async function fetchExpiryList() {
  loading.value = true
  try {
    let res
    if (queryType.value === 'warning') {
      res = await getExpiryWarning(queryParams)
    } else {
      res = await getExpiredList(queryParams)
    }
    expiryList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取效期列表失败:', error)
    ElMessage.error('获取效期列表失败')
  } finally {
    loading.value = false
  }
}

// 查询类型变化
function handleQueryTypeChange() {
  queryParams.page = 1
  fetchExpiryList()
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchExpiryList()
}

// 重置搜索
function handleReset() {
  queryParams.warningDays = 30
  queryParams.minDays = undefined
  queryParams.maxDays = undefined
  queryParams.warehouseId = undefined
  queryParams.page = 1
  fetchExpiryList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchExpiryList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchExpiryList()
}

// 导出报表
async function handleExport() {
  try {
    const res = await exportExpiryReport({
      ...queryParams,
      type: queryType.value
    })
    downloadBlob(res as unknown as Blob, `效期报表_${queryType.value === 'warning' ? '临期' : '过期'}_${formatDate(new Date())}.xlsx`)
    ElMessage.success('导出成功')
  } catch (error: any) {
    console.error('导出失败:', error)
    if (error.response?.status === 404) {
      ElMessage.warning('导出功能暂未开放')
    } else {
      ElMessage.error('导出失败')
    }
  }
}

// 下载Blob文件
function downloadBlob(blob: Blob, filename: string) {
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.URL.revokeObjectURL(url)
}

// 格式化日期
function formatDate(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  const seconds = String(date.getSeconds()).padStart(2, '0')
  return `${year}${month}${day}${hours}${minutes}${seconds}`
}

// 获取质量状态类型
function getQualityStatusType(status: string): 'success' | 'warning' | 'info' | 'danger' {
  switch (status) {
    case 'good':
      return 'success'
    case 'defective':
      return 'danger'
    case 'pending_check':
      return 'warning'
    default:
      return 'info'
  }
}

// 获取质量状态文本
function getQualityStatusText(status: string): string {
  switch (status) {
    case 'good':
      return '良品'
    case 'defective':
      return '次品'
    case 'pending_check':
      return '待检'
    default:
      return status
  }
}

// 初始化
onMounted(() => {
  fetchWarehouseOptions()
  fetchExpiryList()
})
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

.summary-container {
  margin-bottom: 16px;
}

.summary-value {
  font-weight: bold;
  font-size: 16px;
}

.summary-value.warning {
  color: #e6a23c;
}

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>

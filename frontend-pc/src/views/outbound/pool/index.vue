<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>待出库池</span>
          <div class="header-actions">
            <el-button
              v-if="selectedItems.length > 0"
              type="primary"
              icon="Merge"
              @click="handleMerge"
            >
              智能合单 ({{ selectedItems.length }})
            </el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <div class="search-fields">
          <el-form-item label="客户">
            <el-select
              v-model="queryParams.customerId"
              placeholder="全部客户"
              clearable
              filterable
              style="width: 180px"
            >
              <el-option
                v-for="c in customerList"
                :key="c.id"
                :label="c.name"
                :value="c.id"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="客户PO">
            <el-input
              v-model="queryParams.customerPo"
              placeholder="请输入客户PO"
              clearable
              style="width: 150px"
            />
          </el-form-item>
          <el-form-item label="产品编码">
            <el-input
              v-model="queryParams.productCode"
              placeholder="请输入产品编码"
              clearable
              style="width: 150px"
            />
          </el-form-item>
          <el-form-item label="交货日期">
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              value-format="YYYY-MM-DD"
              style="width: 240px"
            />
          </el-form-item>
          <el-form-item label="库存状态">
            <el-select v-model="queryParams.stockStatus" placeholder="全部" clearable style="width: 120px">
              <el-option label="库存充足" value="sufficient" />
              <el-option label="库存不足" value="insufficient" />
              <el-option label="无库存" value="none" />
              <el-option label="已拣货" value="picked" />
            </el-select>
          </el-form-item>
          <el-form-item label="分配状态">
            <el-select v-model="queryParams.allocationStatus" placeholder="全部" clearable style="width: 120px">
              <el-option label="待分配" value="pending" />
              <el-option label="已分配" value="allocated" />
              <el-option label="部分分配" value="partial" />
            </el-select>
          </el-form-item>
        </div>
        <div class="search-buttons">
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </div>
      </el-form>

      <!-- 汇总统计 -->
      <div class="summary-bar">
        <div class="summary-item">
          <span class="label">总产品数:</span>
          <span class="value">{{ summary.totalItems }}</span>
        </div>
        <div class="summary-item">
          <span class="label">待出库总量:</span>
          <span class="value">{{ summary.totalQuantity }}</span>
        </div>
        <div class="summary-item pending">
          <span class="label">待分配:</span>
          <span class="value">{{ summary.pendingItems }}</span>
        </div>
        <div class="summary-item allocated">
          <span class="label">已分配:</span>
          <span class="value">{{ summary.allocatedItems }}</span>
        </div>
        <div class="summary-item sufficient">
          <span class="label">库存充足:</span>
          <span class="value">{{ summary.sufficientItems }}</span>
        </div>
        <div class="summary-item insufficient">
          <span class="label">库存不足:</span>
          <span class="value">{{ summary.insufficientItems }}</span>
        </div>
        <div v-if="selectedItems.length > 0" class="summary-item selected">
          <span class="label">已选择:</span>
          <span class="value">{{ selectedItems.length }} 项 / {{ selectedTotalQuantity }} 件</span>
        </div>
      </div>

      <!-- 待出库池列表 -->
      <el-table
        ref="tableRef"
        v-loading="loading"
        :data="poolList"
        border
        stripe
        style="width: 100%"
        :row-key="(row: PoolItem) => row.salesOrderItemId"
        :row-class-name="getRowClassName"
        @selection-change="handleSelectionChange"
        @select="handleSelect"
      >
        <el-table-column type="selection" width="55" :reserve-selection="true" :selectable="isRowSelectable" />
        <el-table-column prop="salesOrderNo" label="销售订单号" width="150" align="center" />
        <el-table-column prop="customerName" label="客户" min-width="120" show-overflow-tooltip />
        <el-table-column prop="customerPo" label="客户PO" width="120" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.customerPo || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="productCode" label="产品编码" width="120" align="center" />
        <el-table-column prop="productName" label="产品名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="pendingQuantity" label="待出库" width="90" align="right" />
        <el-table-column prop="allocatedQuantity" label="已分配" width="90" align="right">
          <template #default="{ row }">
            <span :class="{ 'text-warning': row.allocatedQuantity > 0 }">{{ row.allocatedQuantity }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="availableQuantity" label="可分配" width="90" align="right">
          <template #default="{ row }">
            <span :class="{ 'text-success': row.availableQuantity > 0, 'text-muted': row.availableQuantity === 0 }">
              {{ row.availableQuantity }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="reservedQuantity" label="占用库存" width="90" align="right">
          <template #default="{ row }">
            <span :class="{ 'text-success': row.reservedQuantity > 0, 'text-muted': row.reservedQuantity === 0 }">
              {{ row.reservedQuantity }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="preAllocatedQty" label="预分配入库" width="100" align="right">
          <template #default="{ row }">
            <span :class="{ 'text-primary': row.preAllocatedQty > 0, 'text-muted': row.preAllocatedQty === 0 }">
              {{ row.preAllocatedQty }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="totalReadyQuantity" label="总可用" width="90" align="right">
          <template #default="{ row }">
            <el-tooltip :content="`占用库存(${row.reservedQuantity}) + 预分配入库(${row.preAllocatedQty})`" placement="top">
              <span :class="{ 'text-success': row.totalReadyQuantity >= row.pendingQuantity, 'text-warning': row.totalReadyQuantity > 0 && row.totalReadyQuantity < row.pendingQuantity, 'text-muted': row.totalReadyQuantity === 0 }">
                {{ row.totalReadyQuantity }}
              </span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column prop="stockQuantity" label="实际库存" width="90" align="right" />
        <el-table-column prop="allocationStatus" label="分配状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getAllocationStatusType(row.allocationStatus)" size="small">
              {{ getAllocationStatusText(row.allocationStatus) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="stockStatus" label="库存状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getStockStatusType(row.stockStatus)" size="small">
              {{ getStockStatusText(row.stockStatus) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="outboundOrderNo" label="关联出库单" width="140" align="center">
          <template #default="{ row }">
            <el-link 
              v-if="row.outboundOrderNo" 
              type="primary" 
              @click="goToOutboundOrder(row.outboundOrderId)"
            >
              {{ row.outboundOrderNo }}
            </el-link>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column prop="deliveryDate" label="交货日期" width="110" align="center">
          <template #default="{ row }">
            {{ formatDate(row.deliveryDate) }}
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

    <!-- 智能合单对话框 -->
    <MergeDialog
      v-model:visible="mergeDialogVisible"
      :items="selectedItems"
      @success="handleMergeSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  getPoolItems,
  getPoolSummary,
  type PoolItem,
  type PoolSummary,
  type PoolQueryParams,
  type StockStatus,
  type AllocationStatus
} from '@/api/pool'
import { getCustomerList } from '@/api/customer'
import MergeDialog from './components/MergeDialog.vue'

const router = useRouter()

const queryParams = reactive<PoolQueryParams>({
  page: 1,
  pageSize: 20,
  customerId: undefined,
  productId: undefined,
  customerPo: undefined,
  productCode: undefined,
  deliveryDateStart: undefined,
  deliveryDateEnd: undefined,
  stockStatus: undefined,
  allocationStatus: undefined
})

const dateRange = ref<[string, string] | null>(null)
const loading = ref(false)
const poolList = ref<PoolItem[]>([])
const total = ref(0)
const selectedItems = ref<PoolItem[]>([])
const selectedMap = ref<Map<number, PoolItem>>(new Map()) // 用于跨页保持选择
const tableRef = ref<InstanceType<typeof import('element-plus')['ElTable']> | null>(null)
const lastClickedIndex = ref<number>(-1) // Shift多选：记录上次点击的行索引
const shiftKeyPressed = ref(false) // 跟踪 Shift 键状态

// 监听 Shift 键
function handleKeyDown(e: KeyboardEvent) {
  if (e.key === 'Shift') shiftKeyPressed.value = true
}
function handleKeyUp(e: KeyboardEvent) {
  if (e.key === 'Shift') shiftKeyPressed.value = false
}

const summary = ref<PoolSummary>({
  totalItems: 0,
  totalQuantity: 0,
  sufficientItems: 0,
  insufficientItems: 0,
  pendingItems: 0,
  allocatedItems: 0,
  partialItems: 0,
  totalCustomers: 0,
  totalSalesOrders: 0
})

const customerList = ref<{ id: number; name: string }[]>([])

const mergeDialogVisible = ref(false)

const selectedTotalQuantity = computed(() => {
  return selectedItems.value.reduce((sum, item) => sum + item.availableQuantity, 0)
})

function getStockStatusType(status: StockStatus) {
  const map: Record<StockStatus, string> = {
    sufficient: 'success',
    insufficient: 'warning',
    none: 'danger',
    picked: 'success'
  }
  return map[status] || 'info'
}

function getStockStatusText(status: StockStatus) {
  const map: Record<StockStatus, string> = {
    sufficient: '充足',
    insufficient: '不足',
    none: '无库存',
    picked: '已拣货'
  }
  return map[status] || status
}

function getAllocationStatusType(status: AllocationStatus) {
  const map: Record<AllocationStatus, string> = {
    pending: 'info',
    allocated: 'success',
    partial: 'warning'
  }
  return map[status] || 'info'
}

function getAllocationStatusText(status: AllocationStatus) {
  const map: Record<AllocationStatus, string> = {
    pending: '待分配',
    allocated: '已分配',
    partial: '部分分配'
  }
  return map[status] || status
}

function getRowClassName({ row }: { row: PoolItem }) {
  if (row.allocationStatus === 'allocated') {
    return 'row-allocated'
  }
  return ''
}

function isRowSelectable(row: PoolItem) {
  // 已完全分配的行不可选择
  return row.availableQuantity > 0
}

function formatDate(dateStr: string | null): string {
  if (!dateStr) return '-'
  // Handle ISO date format like "2026-01-03T00:00:00+08:00"
  const date = new Date(dateStr)
  if (isNaN(date.getTime())) return '-'
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function goToOutboundOrder(orderId: number) {
  if (orderId) {
    router.push(`/outbound/list?id=${orderId}`)
  }
}

async function fetchPoolList() {
  loading.value = true
  try {
    if (dateRange.value && dateRange.value.length === 2) {
      queryParams.deliveryDateStart = dateRange.value[0]
      queryParams.deliveryDateEnd = dateRange.value[1]
    } else {
      queryParams.deliveryDateStart = undefined
      queryParams.deliveryDateEnd = undefined
    }
    const res = await getPoolItems(queryParams)
    poolList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取待出库池列表失败:', error)
  } finally {
    loading.value = false
  }
}

async function fetchSummary() {
  try {
    const res = await getPoolSummary(queryParams)
    summary.value = res.data
  } catch (error) {
    console.error('获取汇总信息失败:', error)
  }
}

async function fetchCustomers() {
  try {
    const res = await getCustomerList({ page: 1, pageSize: 1000 })
    customerList.value = res.data.list || []
  } catch (error) {
    console.error('获取客户列表失败:', error)
  }
}

function handleSearch() {
  queryParams.page = 1
  fetchPoolList()
  fetchSummary()
}

function handleReset() {
  queryParams.customerId = undefined
  queryParams.productId = undefined
  queryParams.customerPo = undefined
  queryParams.productCode = undefined
  queryParams.stockStatus = undefined
  queryParams.allocationStatus = undefined
  dateRange.value = null
  queryParams.deliveryDateStart = undefined
  queryParams.deliveryDateEnd = undefined
  queryParams.page = 1
  fetchPoolList()
  fetchSummary()
}

function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchPoolList()
}

function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchPoolList()
}

function handleSelectionChange(selection: PoolItem[]) {
  // 更新当前页的选择到 map
  const currentPageIds = new Set(poolList.value.map(item => item.salesOrderItemId))
  
  // 移除当前页取消选择的项
  for (const id of currentPageIds) {
    if (!selection.find(s => s.salesOrderItemId === id)) {
      selectedMap.value.delete(id)
    }
  }
  
  // 添加当前页新选择的项（只添加可选择的）
  for (const item of selection) {
    if (item.availableQuantity > 0) {
      selectedMap.value.set(item.salesOrderItemId, item)
    }
  }
  
  // 更新 selectedItems
  selectedItems.value = Array.from(selectedMap.value.values())
}

function handleSelect(selection: PoolItem[], row: PoolItem) {
  // 获取当前行索引
  const currentIndex = poolList.value.findIndex(item => item.salesOrderItemId === row.salesOrderItemId)
  // 检查当前行是否被选中（在新的selection中）
  const isSelected = selection.some(item => item.salesOrderItemId === row.salesOrderItemId)
  
  // 检测 Shift 键 - 通过监听全局事件
  if (shiftKeyPressed.value && lastClickedIndex.value !== -1 && lastClickedIndex.value !== currentIndex && isSelected) {
    // Shift + 点击勾选框：选中范围内的所有行
    const start = Math.min(lastClickedIndex.value, currentIndex)
    const end = Math.max(lastClickedIndex.value, currentIndex)
    
    for (let i = start; i <= end; i++) {
      const item = poolList.value[i]
      if (item && isRowSelectable(item)) {
        tableRef.value?.toggleRowSelection(item, true)
      }
    }
  }
  
  lastClickedIndex.value = currentIndex
}

function handleMerge() {
  if (selectedItems.value.length === 0) {
    ElMessage.warning('请先选择要合单的产品')
    return
  }
  mergeDialogVisible.value = true
}

function handleMergeSuccess() {
  mergeDialogVisible.value = false
  selectedItems.value = []
  selectedMap.value.clear()
  // 清除表格选择状态
  tableRef.value?.clearSelection()
  fetchPoolList()
  fetchSummary()
}

onMounted(() => {
  fetchPoolList()
  fetchSummary()
  fetchCustomers()
  // 监听键盘事件
  window.addEventListener('keydown', handleKeyDown)
  window.addEventListener('keyup', handleKeyUp)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeyDown)
  window.removeEventListener('keyup', handleKeyUp)
})
</script>

<style scoped>
.page-container { height: 100%; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.header-actions { display: flex; gap: 8px; }
.search-form {
  margin-bottom: 16px;
}
.search-fields {
  display: flex;
  flex-wrap: wrap;
  gap: 0;
}
.search-buttons {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 8px;
}
.summary-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
  padding: 12px 16px;
  background: #f5f7fa;
  border-radius: 4px;
  margin-bottom: 16px;
}
.summary-item {
  display: flex;
  align-items: center;
  gap: 8px;
}
.summary-item .label { color: #606266; }
.summary-item .value { font-weight: 600; color: #303133; }
.summary-item.sufficient .value { color: #67c23a; }
.summary-item.insufficient .value { color: #e6a23c; }
.summary-item.none .value { color: #f56c6c; }
.summary-item.pending .value { color: #909399; }
.summary-item.allocated .value { color: #67c23a; }
.summary-item.selected .value { color: #409eff; }
.pagination-container { display: flex; justify-content: flex-end; margin-top: 16px; }

/* 已分配行样式 */
:deep(.row-allocated) {
  background-color: #f5f5f5 !important;
  color: #909399;
}
:deep(.row-allocated:hover > td) {
  background-color: #f0f0f0 !important;
}

/* 文字颜色 */
.text-success { color: #67c23a; }
.text-warning { color: #e6a23c; }
.text-primary { color: #409eff; }
.text-muted { color: #c0c4cc; }
</style>

<template>
  <div class="wave-management">
    <!-- 搜索表单 -->
    <el-card class="search-card" shadow="never">
      <el-form :model="queryParams" inline>
        <el-form-item label="波次号">
          <el-input v-model="queryParams.waveNo" placeholder="请输入波次号" clearable />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable>
            <el-option label="待拣货" value="pending" />
            <el-option label="拣货中" value="picking" />
            <el-option label="已完成" value="completed" />
          </el-select>
        </el-form-item>
        <el-form-item label="创建日期">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            @change="handleDateChange"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 操作栏 -->
    <el-card class="table-card" shadow="never">
      <template #header>
        <div class="card-header">
          <span>波次列表</span>
          <el-button type="primary" @click="handleCreate">
            <el-icon><Plus /></el-icon>
            创建波次
          </el-button>
        </div>
      </template>

      <!-- 数据表格 -->
      <el-table :data="tableData" v-loading="loading" stripe>
        <el-table-column prop="waveNo" label="波次号" width="160" />
        <el-table-column prop="statusText" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ row.statusText }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="totalOrders" label="出库单数" width="100" align="center" />
        <el-table-column prop="totalItems" label="明细数" width="100" align="center" />
        <el-table-column prop="totalQuantity" label="总数量" width="100" align="center" />
        <el-table-column prop="progress" label="拣货进度" width="120" align="center">
          <template #default="{ row }">
            <el-progress 
              :percentage="parseProgress(row.progress)" 
              :status="row.status === 'completed' ? 'success' : ''"
              :stroke-width="6"
            />
          </template>
        </el-table-column>
        <el-table-column prop="createdBy" label="创建人" width="100" />
        <el-table-column prop="createdAt" label="创建时间" width="170" />
        <el-table-column prop="startedAt" label="开始时间" width="170" />
        <el-table-column prop="completedAt" label="完成时间" width="170" />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="handleView(row)">查看</el-button>
            <el-button 
              v-if="row.status === 'pending'" 
              link 
              type="success" 
              @click="handleStart(row)"
            >
              开始拣货
            </el-button>
            <el-button 
              v-if="row.status === 'pending'" 
              link 
              type="danger" 
              @click="handleDelete(row)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <el-pagination
        v-model:current-page="queryParams.page"
        v-model:page-size="queryParams.pageSize"
        :page-sizes="[10, 20, 50, 100]"
        :total="total"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </el-card>

    <!-- 创建波次对话框 -->
    <el-dialog v-model="createDialogVisible" title="创建波次" width="800px">
      <el-alert 
        title="请选择要加入波次的出库单（仅显示待拣货状态的出库单）" 
        type="info" 
        :closable="false"
        style="margin-bottom: 16px"
      />
      <el-table
        ref="orderTableRef"
        :data="pendingOrders"
        v-loading="loadingOrders"
        @selection-change="handleSelectionChange"
        max-height="400"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="orderNo" label="出库单号" width="160" />
        <el-table-column prop="salesOrderNo" label="销售订单号" width="160" />
        <el-table-column prop="customerName" label="客户" />
        <el-table-column prop="totalQuantity" label="数量" width="100" align="center" />
        <el-table-column prop="orderDate" label="出库日期" width="120" />
      </el-table>
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button 
          type="primary" 
          @click="handleConfirmCreate" 
          :loading="submitting"
          :disabled="selectedOrders.length === 0"
        >
          创建波次 ({{ selectedOrders.length }})
        </el-button>
      </template>
    </el-dialog>

    <!-- 波次详情对话框 -->
    <el-dialog v-model="detailDialogVisible" title="波次详情" width="900px">
      <el-descriptions :column="3" border v-if="currentWave">
        <el-descriptions-item label="波次号">{{ currentWave.waveNo }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusType(currentWave.status)">{{ currentWave.statusText }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="拣货进度">{{ currentWave.progress }}</el-descriptions-item>
        <el-descriptions-item label="出库单数">{{ currentWave.totalOrders }}</el-descriptions-item>
        <el-descriptions-item label="明细数">{{ currentWave.totalItems }}</el-descriptions-item>
        <el-descriptions-item label="总数量">{{ currentWave.totalQuantity }}</el-descriptions-item>
        <el-descriptions-item label="创建人">{{ currentWave.createdBy }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ currentWave.createdAt }}</el-descriptions-item>
        <el-descriptions-item label="开始时间">{{ currentWave.startedAt || '-' }}</el-descriptions-item>
        <el-descriptions-item label="完成时间" :span="3">{{ currentWave.completedAt || '-' }}</el-descriptions-item>
      </el-descriptions>

      <el-divider content-position="left">关联出库单</el-divider>
      
      <el-table :data="currentWave?.orders || []" stripe max-height="300">
        <el-table-column prop="orderNo" label="出库单号" width="160" />
        <el-table-column prop="salesOrderNo" label="销售订单号" width="160" />
        <el-table-column prop="customerName" label="客户" />
        <el-table-column prop="statusText" label="状态" width="100">
          <template #default="{ row }">
            <el-tag size="small">{{ row.statusText }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="progress" label="拣货进度" width="120" align="center">
          <template #default="{ row }">
            <el-progress 
              :percentage="parseProgress(row.progress)" 
              :stroke-width="6"
            />
          </template>
        </el-table-column>
      </el-table>

      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
        <el-button 
          v-if="currentWave?.status === 'picking'" 
          type="success" 
          @click="handleComplete"
          :loading="submitting"
        >
          完成波次
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import {
  getPickWaveList,
  getPickWaveDetail,
  createPickWave,
  deletePickWave,
  startPickWave,
  completePickWave,
  getPendingOutboundOrders,
  type PickWaveListItem,
  type PickWaveDetail,
  type PickWaveStatus
} from '@/api/pickWave'

// 查询参数
const queryParams = reactive({
  waveNo: '',
  status: undefined as PickWaveStatus | undefined,
  startDate: '',
  endDate: '',
  page: 1,
  pageSize: 10
})

const dateRange = ref<[string, string] | null>(null)
const tableData = ref<PickWaveListItem[]>([])
const total = ref(0)
const loading = ref(false)

// 创建波次相关
const createDialogVisible = ref(false)
const pendingOrders = ref<Array<{
  id: number
  orderNo: string
  salesOrderNo: string
  customerName: string
  totalQuantity: number
  orderDate: string
}>>([])
const loadingOrders = ref(false)
const selectedOrders = ref<number[]>([])
const submitting = ref(false)

// 详情相关
const detailDialogVisible = ref(false)
const currentWave = ref<PickWaveDetail | null>(null)

onMounted(() => {
  loadData()
})

// 加载数据
async function loadData() {
  loading.value = true
  try {
    const res = await getPickWaveList(queryParams)
    tableData.value = res.data.list
    total.value = res.data.total
  } catch (error) {
    console.error('Failed to load pick waves:', error)
    ElMessage.error('加载波次列表失败')
  } finally {
    loading.value = false
  }
}

// 日期范围变化
function handleDateChange(val: [string, string] | null) {
  if (val) {
    queryParams.startDate = val[0]
    queryParams.endDate = val[1]
  } else {
    queryParams.startDate = ''
    queryParams.endDate = ''
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  loadData()
}

// 重置
function handleReset() {
  queryParams.waveNo = ''
  queryParams.status = undefined
  queryParams.startDate = ''
  queryParams.endDate = ''
  dateRange.value = null
  queryParams.page = 1
  loadData()
}

// 分页
function handleSizeChange() {
  queryParams.page = 1
  loadData()
}

function handleCurrentChange() {
  loadData()
}

// 获取状态类型
function getStatusType(status: PickWaveStatus): 'info' | 'warning' | 'success' {
  switch (status) {
    case 'pending': return 'info'
    case 'picking': return 'warning'
    case 'completed': return 'success'
    default: return 'info'
  }
}

// 解析进度百分比
function parseProgress(progress: string): number {
  return parseInt(progress.replace('%', '')) || 0
}

// 创建波次
async function handleCreate() {
  createDialogVisible.value = true
  loadingOrders.value = true
  selectedOrders.value = []
  try {
    const res = await getPendingOutboundOrders()
    pendingOrders.value = res.data
  } catch (error) {
    console.error('Failed to load pending orders:', error)
    ElMessage.error('加载待拣货出库单失败')
  } finally {
    loadingOrders.value = false
  }
}

// 选择变化
function handleSelectionChange(selection: Array<{ id: number }>) {
  selectedOrders.value = selection.map(item => item.id)
}

// 确认创建
async function handleConfirmCreate() {
  if (selectedOrders.value.length === 0) {
    ElMessage.warning('请选择出库单')
    return
  }

  submitting.value = true
  try {
    const res = await createPickWave({ outboundOrderIds: selectedOrders.value })
    ElMessage.success(`波次 ${res.data.waveNo} 创建成功`)
    createDialogVisible.value = false
    loadData()
  } catch (error) {
    console.error('Failed to create pick wave:', error)
    ElMessage.error('创建波次失败')
  } finally {
    submitting.value = false
  }
}

// 查看详情
async function handleView(row: PickWaveListItem) {
  try {
    const res = await getPickWaveDetail(row.id)
    currentWave.value = res.data
    detailDialogVisible.value = true
  } catch (error) {
    console.error('Failed to load wave detail:', error)
    ElMessage.error('加载波次详情失败')
  }
}

// 开始拣货
async function handleStart(row: PickWaveListItem) {
  try {
    await ElMessageBox.confirm('确定要开始该波次的拣货吗？', '确认', {
      type: 'warning'
    })
    
    await startPickWave(row.id)
    ElMessage.success('已开始拣货')
    loadData()
  } catch (error) {
    if ((error as Error).message !== 'cancel') {
      console.error('Failed to start pick wave:', error)
      ElMessage.error('操作失败')
    }
  }
}

// 完成波次
async function handleComplete() {
  if (!currentWave.value) return

  try {
    await ElMessageBox.confirm('确定要完成该波次吗？请确保所有出库单已完成拣货。', '确认', {
      type: 'warning'
    })
    
    submitting.value = true
    await completePickWave(currentWave.value.id)
    ElMessage.success('波次已完成')
    detailDialogVisible.value = false
    loadData()
  } catch (error) {
    if ((error as Error).message !== 'cancel') {
      console.error('Failed to complete pick wave:', error)
      ElMessage.error('操作失败')
    }
  } finally {
    submitting.value = false
  }
}

// 删除波次
async function handleDelete(row: PickWaveListItem) {
  try {
    await ElMessageBox.confirm('确定要删除该波次吗？', '确认', {
      type: 'warning'
    })
    
    await deletePickWave(row.id)
    ElMessage.success('删除成功')
    loadData()
  } catch (error) {
    if ((error as Error).message !== 'cancel') {
      console.error('Failed to delete pick wave:', error)
      ElMessage.error('删除失败')
    }
  }
}
</script>

<style scoped>
.wave-management {
  padding: 20px;
}

.search-card {
  margin-bottom: 16px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.el-pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>

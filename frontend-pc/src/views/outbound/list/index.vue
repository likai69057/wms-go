<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>出库单管理</span>
          <div class="header-actions">
            <el-button 
              v-if="selectedOrders.length > 0" 
              type="info" 
              icon="Printer" 
              @click="handleBatchPrint"
            >
              批量打印 ({{ selectedOrders.length }})
            </el-button>
            <el-button 
              v-if="selectedOrders.filter(o => o.status === 'picked').length > 0" 
              type="warning" 
              icon="Van" 
              @click="handleBatchShip"
            >
              批量出库 ({{ selectedOrders.filter(o => o.status === 'picked').length }})
            </el-button>
            <el-button type="primary" icon="Plus" @click="handleCreate">新增出库单</el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="出库单号">
          <el-input
            v-model="queryParams.orderNo"
            placeholder="请输入出库单号"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="销售订单号">
          <el-input
            v-model="queryParams.salesOrderNo"
            placeholder="请输入销售订单号"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="产品编码">
          <el-input
            v-model="queryParams.productCode"
            placeholder="请输入产品编码"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 120px">
            <el-option label="草稿" value="draft" />
            <el-option label="待拣货" value="pending" />
            <el-option label="拣货中" value="picking" />
            <el-option label="待出库" value="picked" />
            <el-option label="已出库" value="shipped" />
            <el-option label="已取消" value="cancelled" />
          </el-select>
        </el-form-item>
        <el-form-item label="出库日期">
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
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 出库单列表 -->
      <el-table 
        v-loading="loading" 
        :data="orderList" 
        border 
        stripe 
        style="width: 100%"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" :selectable="canSelect" />
        <el-table-column prop="id" label="ID" width="70" align="center" />
        <el-table-column prop="orderNo" label="出库单号" width="170" align="center" />
        <el-table-column prop="salesOrderNo" label="销售订单号" width="170" align="center" />
        <el-table-column prop="customerName" label="客户" min-width="120" show-overflow-tooltip />
        <el-table-column prop="orderDate" label="出库日期" width="110" align="center" />
        <el-table-column prop="status" label="状态" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">{{ row.statusText }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="拣货进度" width="140" align="center">
          <template #default="{ row }">
            <el-progress
              :percentage="getPickProgress(row)"
              :status="row.pickedQuantity >= row.totalQuantity ? 'success' : ''"
              :stroke-width="10"
            />
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="120" show-overflow-tooltip />
        <el-table-column prop="createdBy" label="创建人" width="90" align="center" />
        <el-table-column prop="createdAt" label="创建时间" width="160" align="center" />
        <el-table-column label="操作" width="220" fixed="right" align="center">
          <template #default="{ row }">
            <el-button type="primary" link icon="View" @click="handleView(row)">详情</el-button>
            <el-button v-if="row.status === 'draft'" type="primary" link icon="Edit" @click="handleEdit(row)">编辑</el-button>
            <el-button v-if="row.status === 'draft'" type="success" link icon="Check" @click="handleConfirm(row)">确认</el-button>
            <el-button v-if="row.status === 'picked'" type="warning" link icon="Van" @click="handleShip(row)">出库</el-button>
            <el-button v-if="canCancel(row.status)" type="danger" link icon="Close" @click="handleCancel(row)">取消</el-button>
            <el-button v-if="row.status === 'draft'" type="danger" link icon="Delete" @click="handleDelete(row)">删除</el-button>
            <el-button v-if="canPrintPickList(row.status)" type="info" link icon="Printer" @click="handlePrintPickList(row)">拣货单</el-button>
            <el-button v-if="canPrintShippingNote(row.status)" type="info" link icon="Printer" @click="handlePrintShippingNote(row)">发货单</el-button>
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

    <!-- 新增/编辑对话框 -->
    <OutboundOrderForm
      v-model:visible="dialogVisible"
      :is-edit="isEdit"
      :order-id="editingId"
      @success="handleFormSuccess"
    />

    <!-- 详情对话框 -->
    <OutboundOrderDetail
      v-model:visible="detailDialogVisible"
      :order-id="detailOrderId"
      @success="handleDetailSuccess"
    />

    <!-- 拣货单打印 -->
    <PickListPrint
      v-model:visible="pickListPrintVisible"
      :order-id="pickListPrintOrderId"
    />

    <!-- 发货单打印 -->
    <ShippingNotePrint
      v-model:visible="shippingNotePrintVisible"
      :order-id="shippingNotePrintOrderId"
    />

    <!-- 批量打印 -->
    <BatchPrint
      v-model:visible="batchPrintVisible"
      :orders="batchPrintOrders"
    />
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getOutboundOrderList,
  deleteOutboundOrder,
  confirmOutboundOrder,
  shipOutboundOrder,
  cancelOutboundOrder,
  batchShipOutboundOrders,
  type OutboundOrderListItem,
  type OutboundStatus
} from '@/api/outboundOrder'
import OutboundOrderForm from './components/OutboundOrderForm.vue'
import OutboundOrderDetail from './components/OutboundOrderDetail.vue'
import PickListPrint from './components/PickListPrint.vue'
import ShippingNotePrint from './components/ShippingNotePrint.vue'
import BatchPrint from './components/BatchPrint.vue'

const queryParams = reactive({
  page: 1,
  pageSize: 10,
  orderNo: '',
  salesOrderNo: '',
  productCode: '',
  status: undefined as OutboundStatus | undefined,
  startDate: undefined as string | undefined,
  endDate: undefined as string | undefined
})

const dateRange = ref<[string, string] | null>(null)
const loading = ref(false)
const orderList = ref<OutboundOrderListItem[]>([])
const total = ref(0)
const selectedOrders = ref<OutboundOrderListItem[]>([])

const dialogVisible = ref(false)
const isEdit = ref(false)
const editingId = ref<number | null>(null)

const detailDialogVisible = ref(false)
const detailOrderId = ref<number | null>(null)

const pickListPrintVisible = ref(false)
const pickListPrintOrderId = ref<number | null>(null)

const shippingNotePrintVisible = ref(false)
const shippingNotePrintOrderId = ref<number | null>(null)

const batchPrintVisible = ref(false)
const batchPrintOrders = ref<OutboundOrderListItem[]>([])

function getStatusType(status: string) {
  const map: Record<string, string> = {
    draft: 'info',
    pending: 'warning',
    picking: 'primary',
    picked: 'success',
    shipped: '',
    cancelled: 'danger'
  }
  return map[status] || 'info'
}

function getPickProgress(row: OutboundOrderListItem) {
  if (!row.totalQuantity) return 0
  return Math.round((row.pickedQuantity / row.totalQuantity) * 100)
}

function canCancel(status: string) {
  return ['draft', 'pending', 'picking'].includes(status)
}

// 判断是否可以打印拣货单（待拣货、拣货中、待出库状态）
function canPrintPickList(status: string) {
  return ['pending', 'picking', 'picked'].includes(status)
}

// 判断是否可以打印发货单（已出库状态）
function canPrintShippingNote(status: string) {
  return ['shipped'].includes(status)
}

// 判断是否可以选择（只有待出库状态可以批量出库）
function canSelect(row: OutboundOrderListItem) {
  // 允许选择可打印的订单（待拣货、拣货中、待出库、已出库）
  return ['pending', 'picking', 'picked', 'shipped'].includes(row.status)
}

// 选择变化
function handleSelectionChange(selection: OutboundOrderListItem[]) {
  selectedOrders.value = selection
}

// 批量出库
async function handleBatchShip() {
  const pickedOrders = selectedOrders.value.filter(o => o.status === 'picked')
  if (pickedOrders.length === 0) {
    ElMessage.warning('请选择待出库状态的出库单')
    return
  }

  try {
    await ElMessageBox.confirm(
      `确定要批量出库选中的 ${pickedOrders.length} 个出库单吗？`,
      '提示',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    )
    
    const orderIds = pickedOrders.map(o => o.id)
    const res = await batchShipOutboundOrders({ orderIds })
    
    if (res.data.failedCount > 0) {
      ElMessage.warning(`成功 ${res.data.successCount} 个，失败 ${res.data.failedCount} 个`)
    } else {
      ElMessage.success(`成功出库 ${res.data.successCount} 个`)
    }
    
    selectedOrders.value = []
    fetchOrderList()
  } catch (error: any) {
    if (error !== 'cancel') console.error('批量出库失败:', error)
  }
}

async function fetchOrderList() {
  loading.value = true
  try {
    if (dateRange.value && dateRange.value.length === 2) {
      queryParams.startDate = dateRange.value[0]
      queryParams.endDate = dateRange.value[1]
    } else {
      queryParams.startDate = undefined
      queryParams.endDate = undefined
    }
    const res = await getOutboundOrderList(queryParams)
    orderList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取出库单列表失败:', error)
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  queryParams.page = 1
  fetchOrderList()
}

function handleReset() {
  queryParams.orderNo = ''
  queryParams.salesOrderNo = ''
  queryParams.productCode = ''
  queryParams.status = undefined
  dateRange.value = null
  queryParams.startDate = undefined
  queryParams.endDate = undefined
  queryParams.page = 1
  fetchOrderList()
}

function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchOrderList()
}

function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchOrderList()
}

function handleCreate() {
  isEdit.value = false
  editingId.value = null
  dialogVisible.value = true
}

function handleEdit(row: OutboundOrderListItem) {
  isEdit.value = true
  editingId.value = row.id
  dialogVisible.value = true
}

function handleView(row: OutboundOrderListItem) {
  detailOrderId.value = row.id
  detailDialogVisible.value = true
}


async function handleConfirm(row: OutboundOrderListItem) {
  try {
    await ElMessageBox.confirm(
      `确认出库单 "${row.orderNo}" 后将进入待拣货状态，是否继续？`,
      '提示',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    )
    await confirmOutboundOrder(row.id)
    ElMessage.success('确认成功')
    fetchOrderList()
  } catch (error: any) {
    if (error !== 'cancel') console.error('确认出库单失败:', error)
  }
}

async function handleShip(row: OutboundOrderListItem) {
  try {
    await ElMessageBox.confirm(
      `确认出库单 "${row.orderNo}" 出库？出库后将更新库存和销售订单状态。`,
      '提示',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    )
    await shipOutboundOrder(row.id)
    ElMessage.success('出库成功')
    fetchOrderList()
  } catch (error: any) {
    if (error !== 'cancel') console.error('出库失败:', error)
  }
}

async function handleCancel(row: OutboundOrderListItem) {
  try {
    await ElMessageBox.confirm(
      `确定要取消出库单 "${row.orderNo}" 吗？`,
      '警告',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    )
    await cancelOutboundOrder(row.id)
    ElMessage.success('取消成功')
    fetchOrderList()
  } catch (error: any) {
    if (error !== 'cancel') console.error('取消失败:', error)
  }
}

async function handleDelete(row: OutboundOrderListItem) {
  try {
    await ElMessageBox.confirm(
      `确定要删除出库单 "${row.orderNo}" 吗？删除后无法恢复。`,
      '警告',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    )
    await deleteOutboundOrder(row.id)
    ElMessage.success('删除成功')
    fetchOrderList()
  } catch (error: any) {
    if (error !== 'cancel') console.error('删除失败:', error)
  }
}

function handleFormSuccess() {
  dialogVisible.value = false
  fetchOrderList()
}

function handleDetailSuccess() {
  detailDialogVisible.value = false
  fetchOrderList()
}

// 打印拣货单
function handlePrintPickList(row: OutboundOrderListItem) {
  pickListPrintOrderId.value = row.id
  pickListPrintVisible.value = true
}

// 打印发货单
function handlePrintShippingNote(row: OutboundOrderListItem) {
  shippingNotePrintOrderId.value = row.id
  shippingNotePrintVisible.value = true
}

// 批量打印
function handleBatchPrint() {
  if (selectedOrders.value.length === 0) {
    ElMessage.warning('请先选择要打印的出库单')
    return
  }
  batchPrintOrders.value = [...selectedOrders.value]
  batchPrintVisible.value = true
}

onMounted(() => {
  fetchOrderList()
})
</script>

<style scoped>
.page-container { height: 100%; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.header-actions { display: flex; gap: 8px; }
.search-form { margin-bottom: 16px; }
.pagination-container { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>

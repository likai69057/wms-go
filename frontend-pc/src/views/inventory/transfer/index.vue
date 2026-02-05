<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>调拨管理</span>
          <div class="header-buttons">
            <el-button type="primary" icon="Plus" @click="handleCreate">新建调拨单</el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="调拨单号">
          <el-input
            v-model="queryParams.orderNo"
            placeholder="请输入调拨单号"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 120px">
            <el-option label="草稿" value="draft" />
            <el-option label="已确认" value="confirmed" />
          </el-select>
        </el-form-item>
        <el-form-item label="源库位">
          <el-select
            v-model="queryParams.sourceLocId"
            placeholder="全部"
            clearable
            filterable
            style="width: 150px"
          >
            <el-option
              v-for="loc in allLocationOptions"
              :key="loc.id"
              :label="loc.code"
              :value="loc.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="目标库位">
          <el-select
            v-model="queryParams.targetLocId"
            placeholder="全部"
            clearable
            filterable
            style="width: 150px"
          >
            <el-option
              v-for="loc in allLocationOptions"
              :key="loc.id"
              :label="loc.code"
              :value="loc.id"
            />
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
            style="width: 240px"
            @change="handleDateChange"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 调拨单列表 -->
      <el-table v-loading="loading" :data="transferList" border stripe>
        <el-table-column prop="orderNo" label="调拨单号" width="160" />
        <el-table-column prop="statusText" label="状态" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === 'confirmed' ? 'success' : 'warning'" size="small">
              {{ row.statusText }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="productCodes" label="产品编码" min-width="120" show-overflow-tooltip />
        <el-table-column prop="productNames" label="产品名称" min-width="120" show-overflow-tooltip />
        <el-table-column prop="sourceLocName" label="源库位" width="120" />
        <el-table-column prop="targetLocName" label="目标库位" width="120" />
        <el-table-column prop="itemCount" label="明细数" width="80" align="center" />
        <el-table-column prop="totalQty" label="总数量" width="90" align="right" />
        <el-table-column prop="remark" label="备注" min-width="100" show-overflow-tooltip />
        <el-table-column prop="creatorName" label="创建人" width="100" />
        <el-table-column prop="createdAt" label="创建时间" width="170">
          <template #default="{ row }">
            {{ formatDateTime(row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right" align="center">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleViewDetail(row)">详情</el-button>
            <el-button
              v-if="row.status === 'draft'"
              type="warning"
              link
              size="small"
              @click="handleAddItem(row)"
            >添加明细</el-button>
            <el-button
              v-if="row.status === 'draft' && row.itemCount > 0"
              type="success"
              link
              size="small"
              @click="handleConfirm(row)"
            >确认</el-button>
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

    <!-- 创建调拨单弹窗 -->
    <el-dialog
      v-model="createDialogVisible"
      title="新建调拨单"
      width="550px"
      :close-on-click-modal="false"
    >
      <el-form ref="createFormRef" :model="createForm" :rules="createRules" label-width="100px">
        <el-form-item label="仓库" prop="warehouseId">
          <el-select
            v-model="createForm.warehouseId"
            placeholder="请选择仓库"
            style="width: 100%"
            @change="handleWarehouseChange"
          >
            <el-option
              v-for="w in warehouseOptions"
              :key="w.id"
              :label="w.name"
              :value="w.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="源库位" prop="sourceLocId">
          <el-select
            v-model="createForm.sourceLocId"
            placeholder="请选择源库位"
            filterable
            style="width: 100%"
            :disabled="!createForm.warehouseId"
          >
            <el-option
              v-for="loc in createLocationOptions"
              :key="loc.id"
              :label="loc.code"
              :value="loc.id"
              :disabled="loc.id === createForm.targetLocId"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="目标库位" prop="targetLocId">
          <el-select
            v-model="createForm.targetLocId"
            placeholder="请选择目标库位"
            filterable
            style="width: 100%"
            :disabled="!createForm.warehouseId"
          >
            <el-option
              v-for="loc in createLocationOptions"
              :key="loc.id"
              :label="loc.code"
              :value="loc.id"
              :disabled="loc.id === createForm.sourceLocId"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input
            v-model="createForm.remark"
            type="textarea"
            :rows="3"
            placeholder="请输入备注（选填）"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="createLoading" @click="handleConfirmCreate">创建</el-button>
      </template>
    </el-dialog>

    <!-- 调拨单详情弹窗 -->
    <el-dialog
      v-model="detailDialogVisible"
      :title="`调拨单详情 - ${currentOrder?.orderNo || ''}`"
      width="900px"
    >
      <el-descriptions v-if="orderDetail" :column="3" border size="small" class="detail-descriptions">
        <el-descriptions-item label="调拨单号">{{ orderDetail.orderNo }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="orderDetail.status === 'confirmed' ? 'success' : 'warning'" size="small">
            {{ orderDetail.statusText }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="总数量">{{ orderDetail.totalQty }}</el-descriptions-item>
        <el-descriptions-item label="源库位">{{ orderDetail.sourceLocName }}</el-descriptions-item>
        <el-descriptions-item label="目标库位">{{ orderDetail.targetLocName }}</el-descriptions-item>
        <el-descriptions-item label="创建人">{{ orderDetail.creatorName }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatDateTime(orderDetail.createdAt) }}</el-descriptions-item>
        <el-descriptions-item label="确认时间">{{ orderDetail.confirmedAt ? formatDateTime(orderDetail.confirmedAt) : '-' }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="3">{{ orderDetail.remark || '-' }}</el-descriptions-item>
      </el-descriptions>

      <div class="detail-items-header">
        <span>调拨明细</span>
      </div>

      <el-table v-loading="detailLoading" :data="orderDetail?.items || []" border stripe max-height="300">
        <el-table-column prop="boxCode" label="箱码" width="180" />
        <el-table-column prop="productCode" label="成品编码" width="120" />
        <el-table-column prop="productName" label="成品名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="batchNo" label="批次号" width="120" />
        <el-table-column prop="quantity" label="数量" width="80" align="right" />
      </el-table>

      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 添加调拨明细弹窗 -->
    <el-dialog
      v-model="addItemDialogVisible"
      :title="`添加调拨明细 - ${currentOrder?.orderNo || ''}`"
      width="600px"
      :close-on-click-modal="false"
    >
      <el-alert
        v-if="currentOrder"
        type="info"
        :closable="false"
        class="transfer-info-alert"
      >
        <template #title>
          <span>源库位: <strong>{{ currentOrder.sourceLocName }}</strong></span>
          <span style="margin: 0 20px">→</span>
          <span>目标库位: <strong>{{ currentOrder.targetLocName }}</strong></span>
        </template>
      </el-alert>
      <el-form ref="addItemFormRef" :model="addItemForm" :rules="addItemRules" label-width="100px">
        <el-form-item label="箱码" prop="boxCode">
          <el-input
            v-model="addItemForm.boxCode"
            placeholder="请输入或扫描箱码"
            clearable
            @blur="handleBoxCodeBlur"
          >
            <template #append>
              <el-button icon="Search" @click="handleSearchBoxCode" />
            </template>
          </el-input>
        </el-form-item>
        <el-form-item v-if="boxCodeInfo" label="箱码信息">
          <el-descriptions :column="2" border size="small">
            <el-descriptions-item label="成品">{{ boxCodeInfo.productCode }} - {{ boxCodeInfo.productName }}</el-descriptions-item>
            <el-descriptions-item label="数量">{{ boxCodeInfo.quantity }}</el-descriptions-item>
            <el-descriptions-item label="批次号">{{ boxCodeInfo.batchNo }}</el-descriptions-item>
            <el-descriptions-item label="库位">{{ boxCodeInfo.locationCode || '-' }}</el-descriptions-item>
          </el-descriptions>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addItemDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="addItemLoading" @click="handleConfirmAddItem">添加</el-button>
      </template>
    </el-dialog>
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  listTransferOrders,
  createTransferOrder,
  getTransferOrderDetail,
  addTransferItem,
  confirmTransferOrder,
  getBoxCodeDetail,
  type TransferOrderQueryParams,
  type TransferOrderListItem,
  type TransferOrderDetailResponse,
  type BoxCodeDetail
} from '@/api/inventory'
import { getWarehouseOptions, type WarehouseOption } from '@/api/warehouse'
import { getLocationOptions, type LocationOption } from '@/api/location'

// 查询参数
const queryParams = reactive<TransferOrderQueryParams>({
  page: 1,
  pageSize: 20,
  orderNo: '',
  status: undefined,
  sourceLocId: undefined,
  targetLocId: undefined,
  startDate: undefined,
  endDate: undefined
})

// 日期范围
const dateRange = ref<[string, string] | null>(null)

// 列表数据
const loading = ref(false)
const transferList = ref<TransferOrderListItem[]>([])
const total = ref(0)

// 下拉选项
const warehouseOptions = ref<WarehouseOption[]>([])
const allLocationOptions = ref<LocationOption[]>([])
const createLocationOptions = ref<LocationOption[]>([])

// 创建调拨单相关
const createDialogVisible = ref(false)
const createLoading = ref(false)
const createFormRef = ref<FormInstance>()
const createForm = reactive({
  warehouseId: undefined as number | undefined,
  sourceLocId: undefined as number | undefined,
  targetLocId: undefined as number | undefined,
  remark: ''
})
const createRules: FormRules = {
  warehouseId: [
    { required: true, message: '请选择仓库', trigger: 'change' }
  ],
  sourceLocId: [
    { required: true, message: '请选择源库位', trigger: 'change' }
  ],
  targetLocId: [
    { required: true, message: '请选择目标库位', trigger: 'change' }
  ]
}

// 调拨单详情相关
const detailDialogVisible = ref(false)
const detailLoading = ref(false)
const currentOrder = ref<TransferOrderListItem | null>(null)
const orderDetail = ref<TransferOrderDetailResponse | null>(null)

// 添加调拨明细相关
const addItemDialogVisible = ref(false)
const addItemLoading = ref(false)
const addItemFormRef = ref<FormInstance>()
const addItemForm = reactive({
  boxCode: ''
})
const addItemRules: FormRules = {
  boxCode: [
    { required: true, message: '请输入箱码', trigger: 'blur' }
  ]
}
const boxCodeInfo = ref<BoxCodeDetail | null>(null)

// 获取仓库选项
async function fetchWarehouseOptions() {
  try {
    const res = await getWarehouseOptions()
    warehouseOptions.value = res.data || []
  } catch (error) {
    console.error('获取仓库选项失败:', error)
  }
}

// 获取所有库位选项（用于搜索筛选）
async function fetchAllLocationOptions() {
  try {
    // 获取所有仓库的库位
    const allLocations: LocationOption[] = []
    for (const warehouse of warehouseOptions.value) {
      const res = await getLocationOptions(warehouse.id)
      if (res.data) {
        allLocations.push(...res.data)
      }
    }
    allLocationOptions.value = allLocations
  } catch (error) {
    console.error('获取库位选项失败:', error)
  }
}

// 仓库变化时获取库位
async function handleWarehouseChange(warehouseId: number | undefined) {
  createForm.sourceLocId = undefined
  createForm.targetLocId = undefined
  createLocationOptions.value = []
  if (warehouseId) {
    try {
      const res = await getLocationOptions(warehouseId)
      createLocationOptions.value = res.data || []
    } catch (error) {
      console.error('获取库位选项失败:', error)
    }
  }
}

// 获取调拨单列表
async function fetchTransferList() {
  loading.value = true
  try {
    const res = await listTransferOrders(queryParams)
    transferList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取调拨单列表失败:', error)
    ElMessage.error('获取调拨单列表失败')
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
    queryParams.startDate = undefined
    queryParams.endDate = undefined
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchTransferList()
}

// 重置搜索
function handleReset() {
  queryParams.orderNo = ''
  queryParams.status = undefined
  queryParams.sourceLocId = undefined
  queryParams.targetLocId = undefined
  queryParams.startDate = undefined
  queryParams.endDate = undefined
  queryParams.page = 1
  dateRange.value = null
  fetchTransferList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchTransferList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchTransferList()
}

// 新建调拨单
function handleCreate() {
  createForm.warehouseId = undefined
  createForm.sourceLocId = undefined
  createForm.targetLocId = undefined
  createForm.remark = ''
  createLocationOptions.value = []
  createDialogVisible.value = true
}

// 确认创建调拨单
async function handleConfirmCreate() {
  if (!createFormRef.value) return
  
  await createFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    createLoading.value = true
    try {
      const res = await createTransferOrder({
        sourceLocId: createForm.sourceLocId!,
        targetLocId: createForm.targetLocId!,
        remark: createForm.remark || undefined
      })
      ElMessage.success(`调拨单 ${res.data.orderNo} 创建成功`)
      createDialogVisible.value = false
      fetchTransferList()
      
      // 获取源库位和目标库位名称
      const sourceLoc = createLocationOptions.value.find(l => l.id === createForm.sourceLocId)
      const targetLoc = createLocationOptions.value.find(l => l.id === createForm.targetLocId)
      
      // 自动打开添加明细弹窗
      currentOrder.value = {
        id: res.data.id,
        orderNo: res.data.orderNo,
        status: 'draft',
        statusText: '草稿',
        sourceLocId: createForm.sourceLocId!,
        sourceLocName: sourceLoc?.code || '',
        targetLocId: createForm.targetLocId!,
        targetLocName: targetLoc?.code || '',
        totalQty: 0,
        remark: createForm.remark,
        createdBy: 0,
        creatorName: '',
        confirmedAt: null,
        createdAt: '',
        itemCount: 0,
        productCodes: '',
        productNames: ''
      }
      handleAddItem(currentOrder.value)
    } catch (error: any) {
      console.error('创建调拨单失败:', error)
      ElMessage.error(error.response?.data?.message || '创建调拨单失败')
    } finally {
      createLoading.value = false
    }
  })
}

// 查看详情
async function handleViewDetail(row: TransferOrderListItem) {
  currentOrder.value = row
  detailDialogVisible.value = true
  detailLoading.value = true
  
  try {
    const res = await getTransferOrderDetail(row.id)
    orderDetail.value = res.data
  } catch (error: any) {
    console.error('获取调拨单详情失败:', error)
    ElMessage.error(error.response?.data?.message || '获取调拨单详情失败')
    orderDetail.value = null
  } finally {
    detailLoading.value = false
  }
}

// 添加明细
function handleAddItem(row: TransferOrderListItem) {
  currentOrder.value = row
  addItemForm.boxCode = ''
  boxCodeInfo.value = null
  addItemDialogVisible.value = true
}

// 箱码输入框失焦时查询箱码信息
async function handleBoxCodeBlur() {
  if (addItemForm.boxCode) {
    await fetchBoxCodeInfo()
  }
}

// 搜索箱码
async function handleSearchBoxCode() {
  if (!addItemForm.boxCode) {
    ElMessage.warning('请输入箱码')
    return
  }
  await fetchBoxCodeInfo()
}

// 获取箱码信息
async function fetchBoxCodeInfo() {
  try {
    const res = await getBoxCodeDetail(addItemForm.boxCode)
    boxCodeInfo.value = res.data
  } catch (error: any) {
    console.error('获取箱码信息失败:', error)
    boxCodeInfo.value = null
    if (error.response?.status === 404) {
      ElMessage.warning('箱码不存在')
    } else {
      ElMessage.error('获取箱码信息失败')
    }
  }
}

// 确认添加明细
async function handleConfirmAddItem() {
  if (!addItemFormRef.value) return
  
  await addItemFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    if (!currentOrder.value) return
    
    addItemLoading.value = true
    try {
      await addTransferItem(currentOrder.value.id, {
        boxCode: addItemForm.boxCode
      })
      ElMessage.success('添加成功')
      // 清空表单，继续添加
      addItemForm.boxCode = ''
      boxCodeInfo.value = null
      // 刷新列表
      fetchTransferList()
    } catch (error: any) {
      console.error('添加调拨明细失败:', error)
      ElMessage.error(error.response?.data?.message || '添加调拨明细失败')
    } finally {
      addItemLoading.value = false
    }
  })
}

// 确认调拨单
async function handleConfirm(row: TransferOrderListItem) {
  try {
    await ElMessageBox.confirm(
      `确认调拨单 ${row.orderNo}？确认后箱码将从 ${row.sourceLocName} 调拨到 ${row.targetLocName}，此操作不可撤销。`,
      '确认调拨',
      {
        confirmButtonText: '确认',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await confirmTransferOrder(row.id)
    ElMessage.success('确认成功')
    fetchTransferList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('确认调拨单失败:', error)
      ElMessage.error(error.response?.data?.message || '确认调拨单失败')
    }
  }
}

// 格式化日期时间显示
function formatDateTime(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  if (isNaN(date.getTime())) return dateStr
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  const seconds = String(date.getSeconds()).padStart(2, '0')
  return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
}

// 初始化
onMounted(async () => {
  await fetchWarehouseOptions()
  await fetchAllLocationOptions()
  fetchTransferList()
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

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.detail-descriptions {
  margin-bottom: 16px;
}

.detail-items-header {
  font-weight: bold;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid #ebeef5;
}

.transfer-info-alert {
  margin-bottom: 16px;
}
</style>

<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>报损管理</span>
          <div class="header-buttons">
            <el-button type="primary" icon="Plus" @click="handleCreate">新建报损单</el-button>
            <el-button type="success" icon="Download" @click="handleExport">导出报表</el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="报损单号">
          <el-input
            v-model="queryParams.orderNo"
            placeholder="请输入报损单号"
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
        <el-form-item label="报损原因">
          <el-select v-model="queryParams.reason" placeholder="全部" clearable style="width: 120px">
            <el-option label="破损" value="damaged" />
            <el-option label="过期" value="expired" />
            <el-option label="质量问题" value="quality" />
            <el-option label="其他" value="other" />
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

      <!-- 报损单列表 -->
      <el-table v-loading="loading" :data="scrapList" border stripe>
        <el-table-column prop="orderNo" label="报损单号" width="160" />
        <el-table-column prop="statusText" label="状态" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === 'confirmed' ? 'success' : 'warning'" size="small">
              {{ row.statusText }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="productCodes" label="产品编码" min-width="120" show-overflow-tooltip />
        <el-table-column prop="productNames" label="产品名称" min-width="120" show-overflow-tooltip />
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

    <!-- 创建报损单弹窗 -->
    <el-dialog
      v-model="createDialogVisible"
      title="新建报损单"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form :model="createForm" label-width="80px">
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

    <!-- 报损单详情弹窗 -->
    <el-dialog
      v-model="detailDialogVisible"
      :title="`报损单详情 - ${currentOrder?.orderNo || ''}`"
      width="900px"
    >
      <el-descriptions v-if="orderDetail" :column="3" border size="small" class="detail-descriptions">
        <el-descriptions-item label="报损单号">{{ orderDetail.orderNo }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="orderDetail.status === 'confirmed' ? 'success' : 'warning'" size="small">
            {{ orderDetail.statusText }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="总数量">{{ orderDetail.totalQty }}</el-descriptions-item>
        <el-descriptions-item label="创建人">{{ orderDetail.creatorName }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatDateTime(orderDetail.createdAt) }}</el-descriptions-item>
        <el-descriptions-item label="确认时间">{{ orderDetail.confirmedAt ? formatDateTime(orderDetail.confirmedAt) : '-' }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="3">{{ orderDetail.remark || '-' }}</el-descriptions-item>
      </el-descriptions>

      <div class="detail-items-header">
        <span>报损明细</span>
      </div>

      <el-table v-loading="detailLoading" :data="orderDetail?.items || []" border stripe max-height="300">
        <el-table-column prop="boxCode" label="箱码" width="180" />
        <el-table-column prop="productCode" label="成品编码" width="120" />
        <el-table-column prop="productName" label="成品名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="batchNo" label="批次号" width="120" />
        <el-table-column prop="quantity" label="数量" width="80" align="right" />
        <el-table-column prop="reasonText" label="报损原因" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getReasonTagType(row.reason)" size="small">{{ row.reasonText }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="reasonDetail" label="详细说明" min-width="150" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.reasonDetail || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="locationName" label="库位" width="100">
          <template #default="{ row }">
            {{ row.locationName || '-' }}
          </template>
        </el-table-column>
      </el-table>

      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 添加报损明细弹窗 -->
    <el-dialog
      v-model="addItemDialogVisible"
      :title="`添加报损明细 - ${currentOrder?.orderNo || ''}`"
      width="600px"
      :close-on-click-modal="false"
    >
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
        <el-form-item label="报损原因" prop="reason">
          <el-select v-model="addItemForm.reason" placeholder="请选择报损原因" style="width: 100%">
            <el-option label="破损" value="damaged">
              <el-tag type="danger" size="small">破损</el-tag>
            </el-option>
            <el-option label="过期" value="expired">
              <el-tag type="warning" size="small">过期</el-tag>
            </el-option>
            <el-option label="质量问题" value="quality">
              <el-tag type="info" size="small">质量问题</el-tag>
            </el-option>
            <el-option label="其他" value="other">
              <el-tag size="small">其他</el-tag>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="详细说明">
          <el-input
            v-model="addItemForm.reasonDetail"
            type="textarea"
            :rows="3"
            placeholder="请输入详细说明（选填）"
            maxlength="500"
            show-word-limit
          />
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
  listScrapOrders,
  createScrapOrder,
  getScrapOrderDetail,
  addScrapItem,
  confirmScrapOrder,
  exportScrapReport,
  getBoxCodeDetail,
  type ScrapOrderQueryParams,
  type ScrapOrderListItem,
  type ScrapOrderDetailResponse,
  type BoxCodeDetail
} from '@/api/inventory'

// 查询参数
const queryParams = reactive<ScrapOrderQueryParams>({
  page: 1,
  pageSize: 20,
  orderNo: '',
  status: undefined,
  reason: undefined,
  startDate: undefined,
  endDate: undefined
})

// 日期范围
const dateRange = ref<[string, string] | null>(null)

// 列表数据
const loading = ref(false)
const scrapList = ref<ScrapOrderListItem[]>([])
const total = ref(0)

// 创建报损单相关
const createDialogVisible = ref(false)
const createLoading = ref(false)
const createForm = reactive({
  remark: ''
})

// 报损单详情相关
const detailDialogVisible = ref(false)
const detailLoading = ref(false)
const currentOrder = ref<ScrapOrderListItem | null>(null)
const orderDetail = ref<ScrapOrderDetailResponse | null>(null)

// 添加报损明细相关
const addItemDialogVisible = ref(false)
const addItemLoading = ref(false)
const addItemFormRef = ref<FormInstance>()
const addItemForm = reactive({
  boxCode: '',
  reason: '',
  reasonDetail: ''
})
const addItemRules: FormRules = {
  boxCode: [
    { required: true, message: '请输入箱码', trigger: 'blur' }
  ],
  reason: [
    { required: true, message: '请选择报损原因', trigger: 'change' }
  ]
}
const boxCodeInfo = ref<BoxCodeDetail | null>(null)

// 获取报损单列表
async function fetchScrapList() {
  loading.value = true
  try {
    const res = await listScrapOrders(queryParams)
    scrapList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取报损单列表失败:', error)
    ElMessage.error('获取报损单列表失败')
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
  fetchScrapList()
}

// 重置搜索
function handleReset() {
  queryParams.orderNo = ''
  queryParams.status = undefined
  queryParams.reason = undefined
  queryParams.startDate = undefined
  queryParams.endDate = undefined
  queryParams.page = 1
  dateRange.value = null
  fetchScrapList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchScrapList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchScrapList()
}

// 新建报损单
function handleCreate() {
  createForm.remark = ''
  createDialogVisible.value = true
}

// 确认创建报损单
async function handleConfirmCreate() {
  createLoading.value = true
  try {
    const res = await createScrapOrder({ remark: createForm.remark || undefined })
    ElMessage.success(`报损单 ${res.data.orderNo} 创建成功`)
    createDialogVisible.value = false
    fetchScrapList()
    // 自动打开添加明细弹窗
    currentOrder.value = {
      id: res.data.id,
      orderNo: res.data.orderNo,
      status: 'draft',
      statusText: '草稿',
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
    console.error('创建报损单失败:', error)
    ElMessage.error(error.response?.data?.message || '创建报损单失败')
  } finally {
    createLoading.value = false
  }
}

// 查看详情
async function handleViewDetail(row: ScrapOrderListItem) {
  currentOrder.value = row
  detailDialogVisible.value = true
  detailLoading.value = true
  
  try {
    const res = await getScrapOrderDetail(row.id)
    orderDetail.value = res.data
  } catch (error: any) {
    console.error('获取报损单详情失败:', error)
    ElMessage.error(error.response?.data?.message || '获取报损单详情失败')
    orderDetail.value = null
  } finally {
    detailLoading.value = false
  }
}

// 添加明细
function handleAddItem(row: ScrapOrderListItem) {
  currentOrder.value = row
  addItemForm.boxCode = ''
  addItemForm.reason = ''
  addItemForm.reasonDetail = ''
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
      await addScrapItem(currentOrder.value.id, {
        boxCode: addItemForm.boxCode,
        reason: addItemForm.reason as any,
        reasonDetail: addItemForm.reasonDetail || undefined
      })
      ElMessage.success('添加成功')
      // 清空表单，继续添加
      addItemForm.boxCode = ''
      addItemForm.reason = ''
      addItemForm.reasonDetail = ''
      boxCodeInfo.value = null
      // 刷新列表
      fetchScrapList()
    } catch (error: any) {
      console.error('添加报损明细失败:', error)
      ElMessage.error(error.response?.data?.message || '添加报损明细失败')
    } finally {
      addItemLoading.value = false
    }
  })
}

// 确认报损单
async function handleConfirm(row: ScrapOrderListItem) {
  try {
    await ElMessageBox.confirm(
      `确认报损单 ${row.orderNo}？确认后箱码状态将变为"已报损"，此操作不可撤销。`,
      '确认报损',
      {
        confirmButtonText: '确认',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await confirmScrapOrder(row.id)
    ElMessage.success('确认成功')
    fetchScrapList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('确认报损单失败:', error)
      ElMessage.error(error.response?.data?.message || '确认报损单失败')
    }
  }
}

// 导出报表
async function handleExport() {
  try {
    const res = await exportScrapReport(queryParams)
    downloadBlob(res as unknown as Blob, `报损报表_${formatDate(new Date())}.xlsx`)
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

// 获取报损原因标签类型
function getReasonTagType(reason: string): 'success' | 'warning' | 'info' | 'danger' {
  switch (reason) {
    case 'damaged':
      return 'danger'
    case 'expired':
      return 'warning'
    case 'quality':
      return 'info'
    default:
      return 'info'
  }
}

// 初始化
onMounted(() => {
  fetchScrapList()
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
</style>

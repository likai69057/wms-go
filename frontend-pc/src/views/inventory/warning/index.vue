<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>库存预警</span>
          <div class="header-buttons">
            <el-button type="primary" icon="Setting" @click="handleOpenSafetyStock">设置安全库存</el-button>
            <el-button type="success" icon="Download" @click="handleExport">导出报表</el-button>
          </div>
        </div>
      </template>

      <!-- 预警统计卡片 -->
      <div class="stats-container">
        <el-row :gutter="16">
          <el-col :span="6">
            <div class="stat-card stat-low" @click="handleStatClick('low')">
              <div class="stat-icon">
                <el-icon :size="32"><WarningFilled /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ stats.lowStockCount }}</div>
                <div class="stat-label">低库存预警</div>
              </div>
            </div>
          </el-col>
          <el-col :span="6">
            <div class="stat-card stat-high" @click="handleStatClick('high')">
              <div class="stat-icon">
                <el-icon :size="32"><TrendCharts /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ stats.highStockCount }}</div>
                <div class="stat-label">高库存预警</div>
              </div>
            </div>
          </el-col>
          <el-col :span="6">
            <div class="stat-card stat-expiry" @click="handleExpiryClick('warning')">
              <div class="stat-icon">
                <el-icon :size="32"><Clock /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ stats.expiryWarning }}</div>
                <div class="stat-label">临期预警</div>
              </div>
            </div>
          </el-col>
          <el-col :span="6">
            <div class="stat-card stat-expired" @click="handleExpiryClick('expired')">
              <div class="stat-icon">
                <el-icon :size="32"><CircleCloseFilled /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ stats.expiredCount }}</div>
                <div class="stat-label">已过期</div>
              </div>
            </div>
          </el-col>
        </el-row>
        <div class="stats-summary">
          <span>已配置安全库存: <strong>{{ stats.configuredCount }}</strong> / {{ stats.totalProductCount }} 个成品</span>
        </div>
      </div>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="预警类型">
          <el-radio-group v-model="queryParams.warningType" @change="handleSearch">
            <el-radio-button value="all">全部</el-radio-button>
            <el-radio-button value="low">低库存</el-radio-button>
            <el-radio-button value="high">高库存</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="成品编码">
          <el-input
            v-model="queryParams.productCode"
            placeholder="请输入成品编码"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="成品名称">
          <el-input
            v-model="queryParams.productName"
            placeholder="请输入成品名称"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 预警列表 -->
      <el-table v-loading="loading" :data="warningList" border stripe>
        <el-table-column prop="productCode" label="成品编码" width="150" />
        <el-table-column prop="productName" label="成品名称" min-width="180" show-overflow-tooltip />
        <el-table-column prop="productSpec" label="规格" width="120" show-overflow-tooltip />
        <el-table-column prop="productUnit" label="单位" width="80" align="center" />
        <el-table-column prop="currentStock" label="当前库存" width="100" align="right">
          <template #default="{ row }">
            <span :class="getStockClass(row)">{{ row.currentStock }}</span>
          </template>
        </el-table-column>
        <el-table-column label="安全库存下限" width="120" align="right">
          <template #default="{ row }">
            {{ row.minStock !== null ? row.minStock : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="安全库存上限" width="120" align="right">
          <template #default="{ row }">
            {{ row.maxStock !== null ? row.maxStock : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="warningType" label="预警类型" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.warningType === 'low' ? 'danger' : 'warning'" size="small">
              {{ row.warningType === 'low' ? '低库存' : '高库存' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="缺口/超出" width="100" align="right">
          <template #default="{ row }">
            <span v-if="row.warningType === 'low'" class="shortage-value">-{{ row.shortage }}</span>
            <span v-else class="excess-value">+{{ row.excess }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right" align="center">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleEditSafetyStock(row)">设置</el-button>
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

    <!-- 设置安全库存弹窗 -->
    <el-dialog
      v-model="safetyStockDialogVisible"
      :title="safetyStockDialogTitle"
      width="600px"
      :close-on-click-modal="false"
    >
      <!-- 选择成品（新增模式） -->
      <div v-if="!editingProduct" class="product-select-section">
        <el-form :model="productQueryParams" inline class="product-search-form">
          <el-form-item label="成品编码">
            <el-input
              v-model="productQueryParams.code"
              placeholder="请输入成品编码"
              clearable
              @keyup.enter="handleSearchProducts"
            />
          </el-form-item>
          <el-form-item label="成品名称">
            <el-input
              v-model="productQueryParams.name"
              placeholder="请输入成品名称"
              clearable
              @keyup.enter="handleSearchProducts"
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" size="small" @click="handleSearchProducts">搜索</el-button>
          </el-form-item>
        </el-form>
        <el-table
          v-loading="productLoading"
          :data="productList"
          border
          stripe
          max-height="300"
          highlight-current-row
          @current-change="handleProductSelect"
        >
          <el-table-column prop="code" label="成品编码" width="150" />
          <el-table-column prop="name" label="成品名称" min-width="150" show-overflow-tooltip />
          <el-table-column prop="spec" label="规格" width="100" show-overflow-tooltip />
          <el-table-column prop="unit" label="单位" width="80" align="center" />
          <el-table-column label="当前安全库存" width="150" align="center">
            <template #default="{ row }">
              <span v-if="row.minStock !== null || row.maxStock !== null">
                {{ row.minStock ?? '-' }} ~ {{ row.maxStock ?? '-' }}
              </span>
              <span v-else class="not-configured">未配置</span>
            </template>
          </el-table-column>
        </el-table>
        <div class="product-pagination">
          <el-pagination
            v-model:current-page="productQueryParams.page"
            v-model:page-size="productQueryParams.pageSize"
            :page-sizes="[5, 10, 20]"
            :total="productTotal"
            layout="total, prev, pager, next"
            small
            @size-change="handleProductSizeChange"
            @current-change="handleProductPageChange"
          />
        </div>
      </div>

      <!-- 安全库存设置表单 -->
      <el-form
        v-if="selectedProduct"
        ref="safetyStockFormRef"
        :model="safetyStockForm"
        :rules="safetyStockRules"
        label-width="120px"
        class="safety-stock-form"
      >
        <el-divider v-if="!editingProduct" content-position="left">设置安全库存</el-divider>
        <el-form-item label="成品">
          <span class="product-info">{{ selectedProduct.code }} - {{ selectedProduct.name }}</span>
        </el-form-item>
        <el-form-item label="安全库存下限" prop="minStock">
          <el-input-number
            v-model="safetyStockForm.minStock"
            :min="0"
            :max="safetyStockForm.maxStock || 999999"
            :controls="true"
            placeholder="请输入下限"
            style="width: 200px"
          />
          <span class="form-hint">库存低于此值时触发低库存预警</span>
        </el-form-item>
        <el-form-item label="安全库存上限" prop="maxStock">
          <el-input-number
            v-model="safetyStockForm.maxStock"
            :min="safetyStockForm.minStock || 0"
            :max="999999"
            :controls="true"
            placeholder="请输入上限"
            style="width: 200px"
          />
          <span class="form-hint">库存高于此值时触发高库存预警</span>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="safetyStockDialogVisible = false">取消</el-button>
        <el-button
          type="primary"
          :loading="safetyStockLoading"
          :disabled="!selectedProduct"
          @click="handleConfirmSafetyStock"
        >
          确认设置
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { WarningFilled, TrendCharts, Clock, CircleCloseFilled } from '@element-plus/icons-vue'
import {
  getStockWarning,
  getWarningStats,
  setSafetyStock,
  exportWarningReport,
  type StockWarningQueryParams,
  type StockWarningItem,
  type WarningStatsResponse
} from '@/api/inventory'
import { getProductList, type ProductListItem } from '@/api/product'

const router = useRouter()

// 查询参数
const queryParams = reactive<StockWarningQueryParams>({
  page: 1,
  pageSize: 20,
  warningType: 'all',
  productCode: '',
  productName: ''
})

// 列表数据
const loading = ref(false)
const warningList = ref<StockWarningItem[]>([])
const total = ref(0)

// 统计数据
const stats = ref<WarningStatsResponse>({
  lowStockCount: 0,
  highStockCount: 0,
  totalWarning: 0,
  expiryWarning: 0,
  expiredCount: 0,
  configuredCount: 0,
  totalProductCount: 0
})

// 安全库存设置弹窗
const safetyStockDialogVisible = ref(false)
const safetyStockLoading = ref(false)
const safetyStockFormRef = ref<FormInstance>()
const editingProduct = ref<StockWarningItem | null>(null)
const selectedProduct = ref<ProductListItem | null>(null)
const safetyStockForm = reactive({
  productId: 0,
  minStock: null as number | null,
  maxStock: null as number | null
})
const safetyStockRules: FormRules = {
  minStock: [
    {
      validator: (_rule: any, value: number | null, callback: (error?: Error) => void) => {
        if (value !== null && safetyStockForm.maxStock !== null && value > safetyStockForm.maxStock) {
          callback(new Error('下限不能大于上限'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  maxStock: [
    {
      validator: (_rule: any, value: number | null, callback: (error?: Error) => void) => {
        if (value !== null && safetyStockForm.minStock !== null && value < safetyStockForm.minStock) {
          callback(new Error('上限不能小于下限'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

// 成品选择
const productLoading = ref(false)
const productList = ref<ProductListItem[]>([])
const productTotal = ref(0)
const productQueryParams = reactive({
  page: 1,
  pageSize: 10,
  code: '',
  name: ''
})

// 计算属性
const safetyStockDialogTitle = computed(() => {
  return editingProduct.value ? '修改安全库存' : '设置安全库存'
})

// 获取预警统计
async function fetchWarningStats() {
  try {
    const res = await getWarningStats()
    stats.value = res.data
  } catch (error) {
    console.error('获取预警统计失败:', error)
  }
}

// 获取预警列表
async function fetchWarningList() {
  loading.value = true
  try {
    const res = await getStockWarning(queryParams)
    warningList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取预警列表失败:', error)
    ElMessage.error('获取预警列表失败')
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchWarningList()
}

// 重置搜索
function handleReset() {
  queryParams.warningType = 'all'
  queryParams.productCode = ''
  queryParams.productName = ''
  queryParams.page = 1
  fetchWarningList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchWarningList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchWarningList()
}

// 点击统计卡片
function handleStatClick(type: 'low' | 'high') {
  queryParams.warningType = type
  queryParams.page = 1
  fetchWarningList()
}

// 点击效期统计卡片
function handleExpiryClick(type: 'warning' | 'expired') {
  router.push({
    path: '/inventory/expiry',
    query: { type }
  })
}

// 获取库存样式类
function getStockClass(row: StockWarningItem): string {
  if (row.warningType === 'low') {
    return 'stock-low'
  } else if (row.warningType === 'high') {
    return 'stock-high'
  }
  return ''
}

// 打开设置安全库存弹窗（新增模式）
function handleOpenSafetyStock() {
  editingProduct.value = null
  selectedProduct.value = null
  safetyStockForm.productId = 0
  safetyStockForm.minStock = null
  safetyStockForm.maxStock = null
  productQueryParams.page = 1
  productQueryParams.code = ''
  productQueryParams.name = ''
  safetyStockDialogVisible.value = true
  fetchProductList()
}

// 编辑安全库存
function handleEditSafetyStock(row: StockWarningItem) {
  editingProduct.value = row
  selectedProduct.value = {
    id: row.productId,
    code: row.productCode,
    name: row.productName,
    spec: row.productSpec,
    unit: row.productUnit,
    minStock: row.minStock,
    maxStock: row.maxStock
  } as ProductListItem
  safetyStockForm.productId = row.productId
  safetyStockForm.minStock = row.minStock
  safetyStockForm.maxStock = row.maxStock
  safetyStockDialogVisible.value = true
}

// 获取成品列表
async function fetchProductList() {
  productLoading.value = true
  try {
    const res = await getProductList({
      page: productQueryParams.page,
      pageSize: productQueryParams.pageSize,
      code: productQueryParams.code || undefined,
      name: productQueryParams.name || undefined
    })
    productList.value = res.data.list || []
    productTotal.value = res.data.total || 0
  } catch (error) {
    console.error('获取成品列表失败:', error)
  } finally {
    productLoading.value = false
  }
}

// 搜索成品
function handleSearchProducts() {
  productQueryParams.page = 1
  fetchProductList()
}

// 成品分页大小改变
function handleProductSizeChange(size: number) {
  productQueryParams.pageSize = size
  productQueryParams.page = 1
  fetchProductList()
}

// 成品页码改变
function handleProductPageChange(page: number) {
  productQueryParams.page = page
  fetchProductList()
}

// 选择成品
function handleProductSelect(row: ProductListItem | null) {
  if (row) {
    selectedProduct.value = row
    safetyStockForm.productId = row.id
    safetyStockForm.minStock = row.minStock
    safetyStockForm.maxStock = row.maxStock
  } else {
    selectedProduct.value = null
    safetyStockForm.productId = 0
    safetyStockForm.minStock = null
    safetyStockForm.maxStock = null
  }
}

// 确认设置安全库存
async function handleConfirmSafetyStock() {
  if (!selectedProduct.value) {
    ElMessage.warning('请先选择成品')
    return
  }

  // 验证表单
  if (safetyStockFormRef.value) {
    try {
      await safetyStockFormRef.value.validate()
    } catch {
      return
    }
  }

  // 验证至少设置一个值
  if (safetyStockForm.minStock === null && safetyStockForm.maxStock === null) {
    ElMessage.warning('请至少设置安全库存下限或上限')
    return
  }

  safetyStockLoading.value = true
  try {
    await setSafetyStock({
      productId: safetyStockForm.productId,
      minStock: safetyStockForm.minStock,
      maxStock: safetyStockForm.maxStock
    })
    ElMessage.success('设置成功')
    safetyStockDialogVisible.value = false
    fetchWarningStats()
    fetchWarningList()
  } catch (error: any) {
    console.error('设置安全库存失败:', error)
    ElMessage.error(error.response?.data?.message || '设置安全库存失败')
  } finally {
    safetyStockLoading.value = false
  }
}

// 导出报表
async function handleExport() {
  try {
    const res = await exportWarningReport()
    downloadBlob(res as unknown as Blob, `库存预警报表_${formatDate(new Date())}.xlsx`)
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

// 初始化
onMounted(() => {
  fetchWarningStats()
  fetchWarningList()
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

.stats-container {
  margin-bottom: 20px;
}

.stat-card {
  display: flex;
  align-items: center;
  padding: 20px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.stat-low {
  background: linear-gradient(135deg, #ff6b6b 0%, #ee5a5a 100%);
  color: white;
}

.stat-high {
  background: linear-gradient(135deg, #ffa726 0%, #fb8c00 100%);
  color: white;
}

.stat-expiry {
  background: linear-gradient(135deg, #ffca28 0%, #ffc107 100%);
  color: #333;
}

.stat-expired {
  background: linear-gradient(135deg, #78909c 0%, #607d8b 100%);
  color: white;
}

.stat-icon {
  margin-right: 16px;
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  line-height: 1.2;
}

.stat-label {
  font-size: 14px;
  opacity: 0.9;
  margin-top: 4px;
}

.stats-summary {
  margin-top: 12px;
  text-align: right;
  color: #666;
  font-size: 13px;
}

.stats-summary strong {
  color: #409eff;
}

.search-form {
  margin-bottom: 16px;
}

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.stock-low {
  color: #f56c6c;
  font-weight: bold;
}

.stock-high {
  color: #e6a23c;
  font-weight: bold;
}

.shortage-value {
  color: #f56c6c;
  font-weight: bold;
}

.excess-value {
  color: #e6a23c;
  font-weight: bold;
}

.product-select-section {
  margin-bottom: 16px;
}

.product-search-form {
  margin-bottom: 12px;
}

.product-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}

.not-configured {
  color: #909399;
  font-style: italic;
}

.safety-stock-form {
  margin-top: 16px;
}

.product-info {
  font-weight: bold;
  color: #409eff;
}

.form-hint {
  margin-left: 12px;
  color: #909399;
  font-size: 12px;
}
</style>

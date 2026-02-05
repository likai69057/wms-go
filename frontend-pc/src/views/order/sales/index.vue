<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>销售订单</span>
          <div class="header-buttons">
            <el-dropdown trigger="click" @command="handleImportExportCommand">
              <el-button type="success">
                导入导出<el-icon class="el-icon--right"><arrow-down /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="template">导入模板</el-dropdown-item>
                  <el-dropdown-item command="import">订单导入</el-dropdown-item>
                  <el-dropdown-item command="export">订单导出</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <el-button type="primary" icon="Plus" @click="handleCreate">新增订单</el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="客户PO">
          <el-input
            v-model="queryParams.customerPo"
            placeholder="请输入客户PO"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="客户">
          <el-select
            v-model="queryParams.customerId"
            placeholder="请选择客户"
            clearable
            filterable
            style="width: 200px"
          >
            <el-option
              v-for="customer in customerList"
              :key="customer.id"
              :label="customer.name"
              :value="customer.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="创建人">
          <el-select
            v-model="queryParams.createdBy"
            placeholder="请选择创建人"
            clearable
            filterable
            style="width: 150px"
          >
            <el-option
              v-for="user in userList"
              :key="user.id"
              :label="user.name"
              :value="user.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 120px">
            <el-option label="待出库" value="pending" />
            <el-option label="部分出库" value="partial" />
            <el-option label="已完成" value="completed" />
            <el-option label="已取消" value="cancelled" />
          </el-select>
        </el-form-item>
        <el-form-item label="订单日期">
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

      <!-- 订单列表 -->
      <el-table
        v-loading="loading"
        :data="orderList"
        border
        stripe
        header-cell-class-name="table-header-center"
        cell-class-name="table-cell-center"
      >
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="orderNo" label="订单号" width="180" />
        <el-table-column prop="customerName" label="客户" min-width="150" />
        <el-table-column prop="customerPo" label="客户PO" width="120" show-overflow-tooltip />
        <el-table-column prop="orderDate" label="订单日期" width="120" />
        <el-table-column prop="totalAmount" label="订单金额" width="120">
          <template #default="{ row }">
            ¥{{ row.totalAmount.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ row.statusText }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="150" show-overflow-tooltip />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <div class="action-buttons">
              <div class="action-row">
                <el-button type="primary" link icon="View" @click="handleView(row)">详情</el-button>
                <el-button
                  v-if="row.status === 'pending'"
                  type="primary"
                  link
                  icon="Edit"
                  @click="handleEdit(row)"
                >编辑</el-button>
              </div>
              <div class="action-row">
                <el-button
                  v-if="row.status === 'pending'"
                  type="warning"
                  link
                  icon="Close"
                  @click="handleCancel(row)"
                >取消</el-button>
                <el-button
                  v-if="row.status === 'pending'"
                  type="danger"
                  link
                  icon="Delete"
                  @click="handleDelete(row)"
                >删除</el-button>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="createdBy" label="创建人" width="100" />
        <el-table-column prop="createdAt" label="创建时间" width="160" />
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
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="1100px"
      :close-on-click-modal="false"
      @closed="handleDialogClosed"
    >
      <el-form ref="formRef" :model="formData" :rules="formRules" label-width="100px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="客户" prop="customerId">
              <el-select
                v-model="formData.customerId"
                placeholder="请选择客户"
                filterable
                style="width: 100%"
              >
                <el-option
                  v-for="customer in customerList"
                  :key="customer.id"
                  :label="customer.name"
                  :value="customer.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="订单日期" prop="orderDate">
              <el-date-picker
                v-model="formData.orderDate"
                type="date"
                placeholder="请选择订单日期"
                value-format="YYYY-MM-DD"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="客户PO" prop="customerPo">
              <el-input
                v-model="formData.customerPo"
                placeholder="请输入客户PO号（订单级别）"
                maxlength="100"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="备注" prop="remark">
              <el-input
                v-model="formData.remark"
                placeholder="请输入备注"
                maxlength="200"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <!-- 订单明细 -->
        <el-divider content-position="left">订单明细</el-divider>
        <el-form-item>
          <el-button type="primary" icon="Plus" @click="handleAddItem">添加成品</el-button>
        </el-form-item>
        <el-table :data="formData.items" border stripe size="small">
          <el-table-column label="成品编码" width="200">
            <template #default="{ row, $index }">
              <el-select
                v-model="row.productId"
                placeholder="输入编码搜索"
                filterable
                remote
                :remote-method="(query: string) => handleProductSearch(query, $index)"
                :loading="productSearchLoading"
                style="width: 100%"
                @change="handleProductChange($index)"
              >
                <el-option
                  v-for="product in getProductOptions($index)"
                  :key="product.id"
                  :label="product.code"
                  :value="product.id"
                />
              </el-select>
            </template>
          </el-table-column>
          <el-table-column label="成品名称" min-width="180">
            <template #default="{ row }">
              {{ getProductName(row.productId) }}
            </template>
          </el-table-column>
          <el-table-column label="单位" width="80">
            <template #default="{ row }">
              {{ getProductUnit(row.productId) }}
            </template>
          </el-table-column>
          <el-table-column label="数量" width="100">
            <template #default="{ row }">
              <el-input
                v-model.number="row.quantity"
                placeholder="数量"
                size="small"
                style="width: 100%"
              />
            </template>
          </el-table-column>
          <el-table-column label="单价" width="120">
            <template #default="{ row }">
              <el-input
                v-model="row.unitPrice"
                placeholder="单价"
                size="small"
                style="width: 100%"
                @blur="formatUnitPrice(row)"
              />
            </template>
          </el-table-column>
          <el-table-column label="金额" width="100">
            <template #default="{ row }">
              ¥{{ calculateItemAmount(row) }}
            </template>
          </el-table-column>
          <el-table-column label="交货日期" width="160">
            <template #default="{ row }">
              <el-date-picker
                v-model="row.deliveryDate"
                type="date"
                placeholder="选择日期"
                value-format="YYYY-MM-DD"
                size="small"
                style="width: 100%"
              />
            </template>
          </el-table-column>
          <el-table-column label="客户PO" width="140">
            <template #default="{ row }">
              <el-input
                v-model="row.customerPo"
                placeholder="可覆盖订单PO"
                size="small"
                maxlength="100"
              />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="80">
            <template #default="{ $index }">
              <el-button type="danger" link icon="Delete" @click="handleRemoveItem($index)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="order-total">
          订单总金额：<span class="total-amount">¥{{ calculateTotalAmount().toFixed(2) }}</span>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 详情对话框 -->
    <el-dialog v-model="detailDialogVisible" title="订单详情" width="1000px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="订单号">{{ detailData?.orderNo }}</el-descriptions-item>
        <el-descriptions-item label="客户">{{ detailData?.customerName }}</el-descriptions-item>
        <el-descriptions-item label="订单日期">{{ detailData?.orderDate }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusType(detailData?.status || '')">
            {{ detailData?.statusText }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="订单金额">
          ¥{{ detailData?.totalAmount?.toFixed(2) }}
        </el-descriptions-item>
        <el-descriptions-item label="客户PO">{{ detailData?.customerPo || '-' }}</el-descriptions-item>
        <el-descriptions-item label="备注">{{ detailData?.remark || '-' }}</el-descriptions-item>
        <el-descriptions-item label="创建人">{{ detailData?.createdBy }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ detailData?.createdAt }}</el-descriptions-item>
        <el-descriptions-item label="修改人">{{ detailData?.updatedBy }}</el-descriptions-item>
        <el-descriptions-item label="修改时间">{{ detailData?.updatedAt }}</el-descriptions-item>
      </el-descriptions>

      <el-divider content-position="left">订单明细</el-divider>
      <el-table :data="detailData?.items || []" border stripe size="small">
        <el-table-column prop="productCode" label="成品编码" width="150" />
        <el-table-column prop="productName" label="成品名称" min-width="200" />
        <el-table-column prop="productUnit" label="单位" width="80" />
        <el-table-column prop="quantity" label="数量" width="80" />
        <el-table-column prop="unitPrice" label="单价" width="100">
          <template #default="{ row }">
            ¥{{ row.unitPrice.toFixed(4) }}
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="金额" width="100">
          <template #default="{ row }">
            ¥{{ row.amount.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="deliveryDate" label="交货日期" width="100">
          <template #default="{ row }">
            {{ row.deliveryDate || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="customerPo" label="客户PO" width="100">
          <template #default="{ row }">
            {{ row.customerPo || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="reservedQuantity" label="占用库存" width="90">
          <template #default="{ row }">
            <span :class="{ 'text-warning': row.reservedQuantity > 0, 'text-muted': row.reservedQuantity === 0 }">
              {{ row.reservedQuantity ?? 0 }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="preAllocatedQuantity" label="预分配入库" width="100">
          <template #default="{ row }">
            <el-tooltip :content="`直发区库存，已绑定该订单`" placement="top">
              <span :class="{ 'text-primary': row.preAllocatedQuantity > 0, 'text-muted': row.preAllocatedQuantity === 0 }">
                {{ row.preAllocatedQuantity ?? 0 }}
              </span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column prop="availableStock" label="实际库存" width="90">
          <template #default="{ row }">
            {{ row.availableStock ?? 0 }}
          </template>
        </el-table-column>
        <el-table-column prop="pendingProduction" label="待生产" width="80">
          <template #default="{ row }">
            <span :class="{ 'text-danger': row.pendingProduction > 0 }">
              {{ row.pendingProduction ?? 0 }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="shippedQuantity" label="已出库" width="80" />
      </el-table>

      <template #footer>
        <el-button type="success" icon="Download" :loading="pdfExporting" @click="handleExportPdf">导出PDF</el-button>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- PDF导出模板（隐藏） -->
    <div v-if="pdfExporting && detailData" class="pdf-container">
      <div id="pdf-content" class="pdf-content">
        <!-- 标题 -->
        <div class="pdf-header">
          <h1>销 售 订 单</h1>
          <p>SALES ORDER</p>
        </div>

        <!-- 订单基本信息 -->
        <div class="pdf-info">
          <div class="info-row">
            <div class="info-item">
              <span class="label">订单号：</span>
              <span class="value">{{ detailData.orderNo }}</span>
            </div>
            <div class="info-item">
              <span class="label">订单日期：</span>
              <span class="value">{{ detailData.orderDate }}</span>
            </div>
          </div>
          <div class="info-row">
            <div class="info-item">
              <span class="label">客户名称：</span>
              <span class="value">{{ detailData.customerName }}</span>
            </div>
            <div class="info-item">
              <span class="label">订单状态：</span>
              <span class="value">{{ detailData.statusText }}</span>
            </div>
          </div>
          <div class="info-row">
            <div class="info-item">
              <span class="label">客户PO：</span>
              <span class="value">{{ detailData.customerPo || '-' }}</span>
            </div>
            <div class="info-item">
              <span class="label">备注：</span>
              <span class="value">{{ detailData.remark || '-' }}</span>
            </div>
          </div>
        </div>

        <!-- 订单明细表格 -->
        <table class="pdf-table">
          <thead>
            <tr>
              <th style="width: 40px;">序号</th>
              <th style="width: 100px;">成品编码</th>
              <th>成品名称</th>
              <th style="width: 50px;">单位</th>
              <th style="width: 60px;">数量</th>
              <th style="width: 80px;">单价</th>
              <th style="width: 80px;">金额</th>
              <th style="width: 90px;">交货日期</th>
              <th style="width: 80px;">备注</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(item, index) in detailData.items" :key="item.id">
              <td>{{ index + 1 }}</td>
              <td>{{ item.productCode }}</td>
              <td class="text-left">{{ item.productName }}</td>
              <td>{{ item.productUnit }}</td>
              <td>{{ item.quantity }}</td>
              <td>{{ item.unitPrice.toFixed(4) }}</td>
              <td>{{ item.amount.toFixed(2) }}</td>
              <td>{{ item.deliveryDate || '-' }}</td>
              <td>-</td>
            </tr>
            <tr class="total-row">
              <td colspan="4" class="text-right"><strong>合计</strong></td>
              <td><strong>{{ getTotalQuantity() }}</strong></td>
              <td>-</td>
              <td><strong>{{ detailData.totalAmount.toFixed(2) }}</strong></td>
              <td>-</td>
              <td>-</td>
            </tr>
          </tbody>
        </table>

        <!-- 合计 -->
        <div class="pdf-total">
          <span>订单总金额：</span>
          <span class="total-value">¥{{ detailData.totalAmount.toFixed(2) }}</span>
        </div>

        <!-- 页脚信息 -->
        <div class="pdf-footer">
          <div class="footer-row">
            <span>创建人：{{ detailData.createdBy || '-' }}</span>
            <span>创建时间：{{ detailData.createdAt }}</span>
          </div>
          <div class="footer-row">
            <span>修改人：{{ detailData.updatedBy || '-' }}</span>
            <span>修改时间：{{ detailData.updatedAt }}</span>
          </div>
        </div>

        <!-- 签名区域 -->
        <div class="pdf-signature">
          <div class="sign-item">
            <div class="sign-line"></div>
            <span>制单人签字</span>
          </div>
          <div class="sign-item">
            <div class="sign-line"></div>
            <span>客户签字确认</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, nextTick } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { ArrowDown } from '@element-plus/icons-vue'
import { jsPDF } from 'jspdf'
import html2canvas from 'html2canvas'
import {
  getSalesOrderList,
  getSalesOrderDetail,
  createSalesOrder,
  updateSalesOrder,
  deleteSalesOrder,
  cancelSalesOrder,
  downloadSalesOrderTemplate,
  importSalesOrders,
  exportSalesOrders,
  type SalesOrderListItem,
  type SalesOrderDetail
} from '@/api/salesOrder'
import { getCustomerList, type CustomerListItem } from '@/api/customer'
import { getProductList, type ProductListItem } from '@/api/product'
import { getUserList, type UserListItem } from '@/api/user'
import type { OrderStatus } from '@/types'

// 查询参数
const queryParams = reactive({
  page: 1,
  pageSize: 10,
  customerPo: '',
  customerId: undefined as number | undefined,
  createdBy: undefined as number | undefined,
  status: undefined as OrderStatus | undefined,
  startDate: undefined as string | undefined,
  endDate: undefined as string | undefined
})

// 日期范围
const dateRange = ref<[string, string] | null>(null)

// 列表数据
const loading = ref(false)
const orderList = ref<SalesOrderListItem[]>([])
const total = ref(0)

// 客户列表
const customerList = ref<CustomerListItem[]>([])

// 用户列表（用于创建人筛选）
const userList = ref<UserListItem[]>([])

// 成品搜索相关
const productSearchLoading = ref(false)
// 每行的成品选项列表
const productOptionsMap = ref<Map<number, ProductListItem[]>>(new Map())
// 已选择的成品缓存（用于显示名称等）
const selectedProductsCache = ref<Map<number, ProductListItem>>(new Map())

// 对话框
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑订单' : '新增订单'))

// 订单明细项接口
interface OrderItemForm {
  id?: number
  productId: number | null
  quantity: number
  unitPrice: number
  deliveryDate: string
  customerPo: string
}

// 表单数据
const formData = reactive({
  customerId: null as number | null,
  orderDate: '',
  customerPo: '',
  remark: '',
  items: [] as OrderItemForm[]
})

// 表单验证规则
const formRules: FormRules = {
  customerId: [
    { required: true, message: '请选择客户', trigger: 'change' }
  ],
  orderDate: [
    { required: true, message: '请选择订单日期', trigger: 'change' }
  ]
}

// 详情对话框
const detailDialogVisible = ref(false)
const detailData = ref<SalesOrderDetail | null>(null)

// 获取状态标签类型
function getStatusType(status: string) {
  switch (status) {
    case 'pending':
      return 'warning'
    case 'partial':
      return 'primary'
    case 'completed':
      return 'success'
    case 'cancelled':
      return 'info'
    default:
      return 'info'
  }
}

// 获取客户列表
async function fetchCustomerList() {
  try {
    const res = await getCustomerList({ page: 1, pageSize: 1000 })
    customerList.value = res.data.list || []
  } catch (error) {
    console.error('获取客户列表失败:', error)
  }
}

// 获取用户列表
async function fetchUserList() {
  try {
    const res = await getUserList({ page: 1, pageSize: 1000, status: 1 })
    userList.value = res.data.list || []
  } catch (error) {
    console.error('获取用户列表失败:', error)
  }
}

// 远程搜索成品
async function handleProductSearch(query: string, rowIndex: number) {
  if (!query) {
    productOptionsMap.value.set(rowIndex, [])
    return
  }
  
  productSearchLoading.value = true
  try {
    const res = await getProductList({ 
      page: 1, 
      pageSize: 50, 
      status: 1,
      code: query 
    })
    const products = res.data.list || []
    productOptionsMap.value.set(rowIndex, products)
    
    // 缓存搜索到的成品信息
    products.forEach(p => {
      selectedProductsCache.value.set(p.id, p)
    })
  } catch (error) {
    console.error('搜索成品失败:', error)
    productOptionsMap.value.set(rowIndex, [])
  } finally {
    productSearchLoading.value = false
  }
}

// 获取某行的成品选项
function getProductOptions(rowIndex: number): ProductListItem[] {
  return productOptionsMap.value.get(rowIndex) || []
}

// 获取订单列表
async function fetchOrderList() {
  loading.value = true
  try {
    // 处理日期范围
    if (dateRange.value && dateRange.value.length === 2) {
      queryParams.startDate = dateRange.value[0]
      queryParams.endDate = dateRange.value[1]
    } else {
      queryParams.startDate = undefined
      queryParams.endDate = undefined
    }

    const res = await getSalesOrderList(queryParams)
    orderList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取订单列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchOrderList()
}

// 重置搜索
function handleReset() {
  queryParams.customerPo = ''
  queryParams.customerId = undefined
  queryParams.createdBy = undefined
  queryParams.status = undefined
  dateRange.value = null
  queryParams.startDate = undefined
  queryParams.endDate = undefined
  queryParams.page = 1
  fetchOrderList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchOrderList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchOrderList()
}

// 新增订单
function handleCreate() {
  isEdit.value = false
  editingId.value = null
  // 设置默认订单日期为今天
  formData.orderDate = new Date().toISOString().split('T')[0]
  // 清空成品选项缓存
  productOptionsMap.value.clear()
  dialogVisible.value = true
}

// 编辑订单
async function handleEdit(row: SalesOrderListItem) {
  isEdit.value = true
  editingId.value = row.id
  // 清空成品选项缓存
  productOptionsMap.value.clear()
  
  try {
    const res = await getSalesOrderDetail(row.id)
    const data = res.data
    formData.customerId = data.customerId
    formData.orderDate = data.orderDate
    formData.customerPo = data.customerPo || ''
    formData.remark = data.remark || ''
    formData.items = data.items.map((item, index) => {
      // 缓存已选择的成品信息
      const productInfo: ProductListItem = {
        id: item.productId,
        code: item.productCode,
        name: item.productName,
        spec: item.productSpec,
        unit: item.productUnit,
        categoryId: null,
        categoryName: '',
        barcode: '',
        version: '',
        description: '',
        shelfLifeDays: null,
        warningDays: null,
        minStock: null,
        maxStock: null,
        status: 1,
        createdAt: ''
      }
      selectedProductsCache.value.set(item.productId, productInfo)
      // 设置该行的选项列表
      productOptionsMap.value.set(index, [productInfo])
      
      return {
        id: item.id,
        productId: item.productId,
        quantity: item.quantity,
        unitPrice: item.unitPrice,
        deliveryDate: item.deliveryDate || '',
        customerPo: item.customerPo || ''
      }
    })
    dialogVisible.value = true
  } catch (error) {
    console.error('获取订单详情失败:', error)
  }
}

// 查看详情
async function handleView(row: SalesOrderListItem) {
  try {
    const res = await getSalesOrderDetail(row.id)
    detailData.value = res.data
    detailDialogVisible.value = true
  } catch (error) {
    console.error('获取订单详情失败:', error)
  }
}

// 对话框关闭
function handleDialogClosed() {
  formRef.value?.resetFields()
  formData.customerId = null
  formData.orderDate = ''
  formData.customerPo = ''
  formData.remark = ''
  formData.items = []
  editingId.value = null
  productOptionsMap.value.clear()
}

// 添加订单明细
function handleAddItem() {
  formData.items.push({
    productId: null,
    quantity: 1,
    unitPrice: 0,
    deliveryDate: '',
    customerPo: ''
  })
}

// 删除订单明细
function handleRemoveItem(index: number) {
  formData.items.splice(index, 1)
  productOptionsMap.value.delete(index)
}

// 成品选择变化
function handleProductChange(index: number) {
  const item = formData.items[index]
  if (item.productId) {
    // 从选项中获取成品信息并缓存
    const options = productOptionsMap.value.get(index) || []
    const product = options.find(p => p.id === item.productId)
    if (product) {
      selectedProductsCache.value.set(product.id, product)
    }
  }
}

// 获取成品名称
function getProductName(productId: number | null): string {
  if (!productId) return '-'
  const product = selectedProductsCache.value.get(productId)
  return product?.name || '-'
}

// 获取成品单位
function getProductUnit(productId: number | null): string {
  if (!productId) return '-'
  const product = selectedProductsCache.value.get(productId)
  return product?.unit || '-'
}

// 格式化单价（保留4位小数）
function formatUnitPrice(row: OrderItemForm) {
  const price = parseFloat(String(row.unitPrice))
  if (!isNaN(price)) {
    row.unitPrice = parseFloat(price.toFixed(4))
  } else {
    row.unitPrice = 0
  }
}

// 计算单行金额
function calculateItemAmount(row: OrderItemForm): string {
  const qty = Number(row.quantity) || 0
  const price = Number(row.unitPrice) || 0
  return (qty * price).toFixed(2)
}

// 计算总金额
function calculateTotalAmount(): number {
  return formData.items.reduce((sum, item) => {
    const qty = Number(item.quantity) || 0
    const price = Number(item.unitPrice) || 0
    return sum + qty * price
  }, 0)
}

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return

  // 验证订单明细
  if (formData.items.length === 0) {
    ElMessage.warning('请添加订单明细')
    return
  }

  // 验证每个明细项
  for (let i = 0; i < formData.items.length; i++) {
    const item = formData.items[i]
    if (!item.productId) {
      ElMessage.warning(`请选择第 ${i + 1} 行的成品`)
      return
    }
    if (!item.quantity || item.quantity < 1) {
      ElMessage.warning(`请输入第 ${i + 1} 行的数量`)
      return
    }
  }

  await formRef.value.validate(async (valid) => {
    if (!valid) return

    submitLoading.value = true
    try {
      const data = {
        customerId: formData.customerId!,
        orderDate: formData.orderDate,
        customerPo: formData.customerPo || undefined,
        remark: formData.remark || undefined,
        items: formData.items.map(item => ({
          id: item.id,
          productId: item.productId!,
          quantity: item.quantity,
          unitPrice: item.unitPrice,
          deliveryDate: item.deliveryDate || undefined,
          customerPo: item.customerPo || undefined
        }))
      }

      if (isEdit.value && editingId.value) {
        await updateSalesOrder(editingId.value, data)
        ElMessage.success('更新成功')
      } else {
        await createSalesOrder(data)
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchOrderList()
    } catch (error) {
      console.error('提交失败:', error)
    } finally {
      submitLoading.value = false
    }
  })
}

// 取消订单
async function handleCancel(row: SalesOrderListItem) {
  try {
    await ElMessageBox.confirm(`确定要取消订单 "${row.orderNo}" 吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await cancelSalesOrder(row.id)
    ElMessage.success('取消成功')
    fetchOrderList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('取消订单失败:', error)
    }
  }
}

// 删除订单
async function handleDelete(row: SalesOrderListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除订单 "${row.orderNo}" 吗？删除后无法恢复。`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await deleteSalesOrder(row.id)
    ElMessage.success('删除成功')
    fetchOrderList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
    }
  }
}

// 导出PDF
const pdfExporting = ref(false)

// 计算PDF总数量
function getTotalQuantity(): number {
  if (!detailData.value) return 0
  return detailData.value.items.reduce((sum, item) => sum + item.quantity, 0)
}

async function handleExportPdf() {
  if (!detailData.value) return
  
  pdfExporting.value = true
  
  await nextTick()
  
  const pdfContent = document.getElementById('pdf-content')
  if (!pdfContent) {
    ElMessage.error('PDF内容生成失败')
    pdfExporting.value = false
    return
  }

  try {
    const canvas = await html2canvas(pdfContent, {
      scale: 2,
      useCORS: true,
      allowTaint: true,
      backgroundColor: '#ffffff'
    })

    const imgData = canvas.toDataURL('image/png')
    const pdf = new jsPDF('p', 'mm', 'a4')
    
    const pdfWidth = pdf.internal.pageSize.getWidth()
    const pdfHeight = pdf.internal.pageSize.getHeight()
    const imgWidth = canvas.width
    const imgHeight = canvas.height
    const ratio = Math.min(pdfWidth / imgWidth, pdfHeight / imgHeight)
    const imgX = (pdfWidth - imgWidth * ratio) / 2
    const imgY = 0

    pdf.addImage(imgData, 'PNG', imgX, imgY, imgWidth * ratio, imgHeight * ratio)
    pdf.save(`销售订单_${detailData.value.orderNo}.pdf`)
    
    ElMessage.success('PDF导出成功')
  } catch (error) {
    console.error('PDF导出失败:', error)
    ElMessage.error('PDF导出失败')
  } finally {
    pdfExporting.value = false
  }
}

// 初始化
onMounted(() => {
  fetchCustomerList()
  fetchUserList()
  fetchOrderList()
})

// 导入导出命令处理
function handleImportExportCommand(command: string) {
  switch (command) {
    case 'template':
      downloadTemplate()
      break
    case 'import':
      triggerFileInput()
      break
    case 'export':
      handleExport()
      break
  }
}

// 下载导入模板
async function downloadTemplate() {
  try {
    const res = await downloadSalesOrderTemplate()
    // res 直接就是 Blob 对象，不需要再包装
    const url = window.URL.createObjectURL(res)
    const link = document.createElement('a')
    link.href = url
    link.download = `销售订单导入模板_${new Date().toISOString().split('T')[0]}.xlsx`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
    ElMessage.success('模板下载成功')
  } catch (error) {
    console.error('下载模板失败:', error)
    ElMessage.error('下载模板失败')
  }
}

// 触发文件选择
function triggerFileInput() {
  const input = document.createElement('input')
  input.type = 'file'
  input.accept = '.xlsx,.xls'
  input.onchange = (e: Event) => {
    const file = (e.target as HTMLInputElement).files?.[0]
    if (file) {
      handleFileImport(file)
    }
  }
  input.click()
}

// 处理文件导入
async function handleFileImport(file: File) {
  // 显示加载状态
  loading.value = true
  ElMessage.info('正在导入，请稍候...')
  
  try {
    const res = await importSalesOrders(file)
    const result = res.data
    
    if (result.success > 0) {
      ElMessage.success(`成功导入 ${result.success} 个订单`)
      fetchOrderList()
    }
    if (result.failed > 0) {
      ElMessage.warning(`${result.failed} 个订单导入失败`)
      if (result.errors && result.errors.length > 0) {
        console.error('导入错误:', result.errors)
      }
    }
    if (result.success === 0 && result.failed === 0) {
      ElMessage.warning('没有可导入的数据')
    }
  } catch (error) {
    console.error('导入失败:', error)
    ElMessage.error('导入失败，请检查文件格式')
  } finally {
    loading.value = false
  }
}

// 导出订单
async function handleExport() {
  try {
    // 传递当前筛选条件
    const res = await exportSalesOrders({
      customerPo: queryParams.customerPo || undefined,
      customerId: queryParams.customerId || undefined,
      status: queryParams.status || undefined,
      startDate: queryParams.startDate || undefined,
      endDate: queryParams.endDate || undefined
    })
    // res 直接就是 Blob 对象，不需要再包装
    const url = window.URL.createObjectURL(res)
    const link = document.createElement('a')
    link.href = url
    link.download = `销售订单明细_${new Date().toISOString().split('T')[0]}.xlsx`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
    ElMessage.success('导出成功')
  } catch (error) {
    console.error('导出失败:', error)
    ElMessage.error('导出失败')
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

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.action-buttons {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.action-row {
  display: flex;
  justify-content: space-evenly;
}

.order-total {
  margin-top: 16px;
  text-align: right;
  font-size: 16px;
}

.total-amount {
  color: #f56c6c;
  font-weight: bold;
  font-size: 18px;
}

:deep(.table-header-center) {
  text-align: center !important;
}

:deep(.table-cell-center) {
  text-align: center !important;
}

/* 库存状态颜色 */
.text-warning {
  color: #e6a23c;
  font-weight: bold;
}

.text-danger {
  color: #f56c6c;
  font-weight: bold;
}

.text-primary {
  color: #409eff;
  font-weight: bold;
}

.text-muted {
  color: #c0c4cc;
}

/* PDF导出模板样式 */
.pdf-container {
  position: fixed;
  left: -9999px;
  top: 0;
  z-index: -1;
}

.pdf-content {
  width: 800px;
  padding: 40px;
  background: #fff;
  font-family: 'Microsoft YaHei', 'SimSun', sans-serif;
  color: #333;
}

.pdf-header {
  text-align: center;
  margin-bottom: 30px;
  border-bottom: 2px solid #333;
  padding-bottom: 15px;
}

.pdf-header h1 {
  font-size: 28px;
  margin: 0 0 5px 0;
  letter-spacing: 8px;
}

.pdf-header p {
  font-size: 14px;
  color: #666;
  margin: 0;
}

.pdf-info {
  margin-bottom: 20px;
  border: 1px solid #ddd;
  padding: 15px;
}

.info-row {
  display: flex;
  margin-bottom: 10px;
}

.info-row:last-child {
  margin-bottom: 0;
}

.info-item {
  flex: 1;
  display: flex;
}

.info-item .label {
  font-weight: bold;
  width: 80px;
  flex-shrink: 0;
}

.info-item .value {
  flex: 1;
}

.pdf-table {
  width: 100%;
  border-collapse: collapse;
  margin-bottom: 20px;
  font-size: 12px;
}

.pdf-table th,
.pdf-table td {
  border: 1px solid #333;
  padding: 8px 5px;
  text-align: center;
}

.pdf-table th {
  background: #4a90d9;
  color: #fff;
  font-weight: bold;
}

.pdf-table td.text-left {
  text-align: left;
}

.pdf-table tbody tr:nth-child(even) {
  background: #f9f9f9;
}

.pdf-table .total-row {
  background: #e8f4fc !important;
  font-weight: bold;
}

.pdf-table .total-row td {
  border-top: 2px solid #333;
}

.pdf-table td.text-right {
  text-align: right;
}

.pdf-total {
  text-align: right;
  font-size: 16px;
  margin-bottom: 30px;
  padding: 10px;
  background: #f5f5f5;
}

.pdf-total .total-value {
  font-weight: bold;
  color: #e74c3c;
  font-size: 18px;
  margin-left: 10px;
}

.pdf-footer {
  margin-bottom: 40px;
  font-size: 12px;
  color: #666;
}

.footer-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 5px;
}

.pdf-signature {
  display: flex;
  justify-content: space-between;
  margin-top: 50px;
}

.sign-item {
  width: 200px;
  text-align: center;
}

.sign-line {
  border-bottom: 1px solid #333;
  height: 40px;
  margin-bottom: 5px;
}

.sign-item span {
  font-size: 12px;
  color: #666;
}
</style>

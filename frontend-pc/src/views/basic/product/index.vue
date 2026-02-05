<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>成品管理</span>
          <div class="header-buttons">
            <el-dropdown @command="handleBatchCommand">
              <el-button type="warning">
                批量操作<el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="batchUpdate">批量修改</el-dropdown-item>
                  <el-dropdown-item command="batchDelete">批量删除</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <el-dropdown @command="handleImportExportCommand">
              <el-button type="success">
                导入导出<el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="downloadTemplate">导入模版</el-dropdown-item>
                  <el-dropdown-item command="import">批量导入</el-dropdown-item>
                  <el-dropdown-item command="export">批量导出</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <el-button type="info" icon="Setting" @click="categoryDialogVisible = true">类别管理</el-button>
            <el-button type="primary" icon="Plus" @click="handleCreate">新增成品</el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="成品编码">
          <el-input
            v-model="queryParams.code"
            placeholder="请输入成品编码"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="成品名称">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入成品名称"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 120px">
            <el-option label="启用" :value="1" />
            <el-option label="禁用" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 成品列表 -->
      <el-table v-loading="loading" :data="productList" border stripe header-cell-class-name="table-header-center" cell-class-name="table-cell-center" @selection-change="handleSelectionChange">
        <el-table-column type="selection" width="50" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="code" label="成品编码" width="160" />
        <el-table-column prop="name" label="成品名称" min-width="350" />
        <el-table-column prop="spec" label="规格" width="160" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="version" label="版本描述" width="100" show-overflow-tooltip />
        <el-table-column prop="description" label="产品说明" min-width="200" show-overflow-tooltip />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <div class="action-buttons">
              <div class="action-row">
                <el-button type="primary" link icon="View" @click="handleView(row)">详情</el-button>
                <el-button type="primary" link icon="Edit" @click="handleEdit(row)">编辑</el-button>
              </div>
              <div class="action-row">
                <el-button
                  :type="row.status === 1 ? 'warning' : 'success'"
                  link
                  :icon="row.status === 1 ? 'Lock' : 'Unlock'"
                  @click="handleToggleStatus(row)"
                >
                  {{ row.status === 1 ? '禁用' : '启用' }}
                </el-button>
                <el-button type="danger" link icon="Delete" @click="handleDelete(row)">删除</el-button>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="createdBy" label="创建人" width="80" />
        <el-table-column prop="createdAt" label="创建时间" width="160" />
        <el-table-column prop="updatedBy" label="修改人" width="80" />
        <el-table-column prop="updatedAt" label="修改时间" width="160" />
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
      width="600px"
      :close-on-click-modal="false"
      @closed="handleDialogClosed"
    >
      <el-form ref="formRef" :model="formData" :rules="formRules" label-width="100px">
        <el-form-item label="成品编码" prop="code">
          <el-input v-model="formData.code" placeholder="请输入成品编码" maxlength="50" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="类别" prop="categoryId">
          <el-select v-model="formData.categoryId" placeholder="请选择类别" clearable style="width: 100%">
            <el-option v-for="cat in categoryList" :key="cat.id" :label="cat.name" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="成品名称" prop="name">
          <el-input v-model="formData.name" placeholder="请输入成品名称" maxlength="100" />
        </el-form-item>
        <el-form-item label="规格" prop="spec">
          <el-input v-model="formData.spec" placeholder="请输入规格" maxlength="100" />
        </el-form-item>
        <el-form-item label="单位" prop="unit">
          <el-input v-model="formData.unit" placeholder="请输入单位" maxlength="20" />
        </el-form-item>
        <el-form-item label="条码" prop="barcode">
          <el-input v-model="formData.barcode" placeholder="请输入条码" maxlength="50" />
        </el-form-item>
        <el-form-item label="版本描述" prop="version">
          <el-input v-model="formData.version" placeholder="请输入版本描述" maxlength="100" />
        </el-form-item>
        <el-form-item label="产品说明" prop="description">
          <el-input v-model="formData.description" type="textarea" :rows="3" placeholder="请输入产品说明" maxlength="1000" show-word-limit />
        </el-form-item>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="保质期(天)" prop="shelfLifeDays">
              <el-input-number v-model="formData.shelfLifeDays" :min="0" :max="9999" placeholder="保质期" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="临期预警(天)" prop="warningDays">
              <el-input-number v-model="formData.warningDays" :min="0" :max="9999" placeholder="临期预警" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="安全库存下限" prop="minStock">
              <el-input-number v-model="formData.minStock" :min="0" placeholder="下限" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="安全库存上限" prop="maxStock">
              <el-input-number v-model="formData.maxStock" :min="0" placeholder="上限" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 详情对话框 -->
    <el-dialog v-model="detailDialogVisible" title="成品详情" width="600px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="成品编码">{{ detailData?.code }}</el-descriptions-item>
        <el-descriptions-item label="类别">{{ detailData?.categoryName || '-' }}</el-descriptions-item>
        <el-descriptions-item label="成品名称">{{ detailData?.name }}</el-descriptions-item>
        <el-descriptions-item label="规格">{{ detailData?.spec || '-' }}</el-descriptions-item>
        <el-descriptions-item label="单位">{{ detailData?.unit }}</el-descriptions-item>
        <el-descriptions-item label="条码">{{ detailData?.barcode || '-' }}</el-descriptions-item>
        <el-descriptions-item label="版本描述">{{ detailData?.version || '-' }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="detailData?.status === 1 ? 'success' : 'danger'">
            {{ detailData?.status === 1 ? '启用' : '禁用' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="保质期(天)">{{ detailData?.shelfLifeDays ?? '-' }}</el-descriptions-item>
        <el-descriptions-item label="临期预警(天)">{{ detailData?.warningDays ?? '-' }}</el-descriptions-item>
        <el-descriptions-item label="安全库存下限">{{ detailData?.minStock ?? '-' }}</el-descriptions-item>
        <el-descriptions-item label="安全库存上限">{{ detailData?.maxStock ?? '-' }}</el-descriptions-item>
        <el-descriptions-item label="产品说明" :span="2">{{ detailData?.description || '-' }}</el-descriptions-item>
        <el-descriptions-item label="创建人">{{ detailData?.createdBy }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ detailData?.createdAt }}</el-descriptions-item>
        <el-descriptions-item label="修改人">{{ detailData?.updatedBy }}</el-descriptions-item>
        <el-descriptions-item label="修改时间">{{ detailData?.updatedAt }}</el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 类别管理对话框 -->
    <el-dialog v-model="categoryDialogVisible" title="类别管理" width="500px" :close-on-click-modal="false">
      <div class="category-header">
        <el-button type="primary" size="small" icon="Plus" @click="handleAddCategory">新增类别</el-button>
      </div>
      <el-table :data="categoryList" border stripe size="small" max-height="400">
        <el-table-column prop="name" label="类别名称" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleEditCategory(row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="handleDeleteCategory(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>

    <!-- 类别编辑对话框 -->
    <el-dialog
      v-model="categoryFormVisible"
      :title="categoryFormTitle"
      width="400px"
      :close-on-click-modal="false"
      @closed="handleCategoryFormClosed"
    >
      <el-form ref="categoryFormRef" :model="categoryFormData" :rules="categoryFormRules" label-width="80px">
        <el-form-item label="类别名称" prop="name">
          <el-input v-model="categoryFormData.name" placeholder="请输入类别名称" maxlength="50" />
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input-number v-model="categoryFormData.sort" :min="0" :max="9999" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="categoryFormVisible = false">取消</el-button>
        <el-button type="primary" :loading="categorySubmitLoading" @click="handleCategorySubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 导入结果对话框 -->
    <el-dialog v-model="importResultVisible" title="导入结果" width="500px">
      <el-descriptions :column="1" border>
        <el-descriptions-item label="总记录数">{{ importResult?.total ?? 0 }}</el-descriptions-item>
        <el-descriptions-item label="成功">
          <el-tag type="success">{{ importResult?.success ?? 0 }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="失败">
          <el-tag type="danger">{{ importResult?.failed ?? 0 }}</el-tag>
        </el-descriptions-item>
      </el-descriptions>
      <div v-if="importResult?.errors && importResult.errors.length > 0" class="import-errors">
        <div class="error-title">错误详情：</div>
        <div class="error-list">
          <div v-for="(error, index) in importResult.errors" :key="index" class="error-item">
            {{ error }}
          </div>
        </div>
      </div>
      <template #footer>
        <el-button type="primary" @click="importResultVisible = false">确定</el-button>
      </template>
    </el-dialog>

    <!-- 隐藏的文件输入 -->
    <input
      ref="fileInputRef"
      type="file"
      accept=".xlsx,.xls"
      style="display: none"
      @change="handleFileChange"
    />
    <!-- 隐藏的批量修改文件输入 -->
    <input
      ref="batchUpdateFileRef"
      type="file"
      accept=".xlsx,.xls"
      style="display: none"
      @change="handleBatchUpdateFileChange"
    />
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { ArrowDown } from '@element-plus/icons-vue'
import {
  getProductList,
  getProductDetail,
  createProduct,
  updateProduct,
  deleteProduct,
  updateProductStatus,
  downloadProductTemplate,
  exportProducts,
  importProducts,
  batchUpdateProducts,
  type ProductListItem,
  type ProductDetail,
  type ProductQueryParams,
  type ImportResult
} from '@/api/product'
import {
  getProductCategoryList,
  createProductCategory,
  updateProductCategory,
  deleteProductCategory,
  type ProductCategory
} from '@/api/productCategory'

// 查询参数
const queryParams = reactive<ProductQueryParams>({
  page: 1,
  pageSize: 10,
  code: '',
  name: '',
  status: undefined
})

// 列表数据
const loading = ref(false)
const productList = ref<ProductListItem[]>([])
const total = ref(0)
const selectedRows = ref<ProductListItem[]>([])

// 类别列表
const categoryList = ref<ProductCategory[]>([])

// 对话框
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑成品' : '新增成品'))

// 表单数据
const formData = reactive({
  code: '',
  categoryId: null as number | null,
  name: '',
  spec: '',
  unit: 'PCS',
  barcode: '',
  version: '',
  description: '',
  shelfLifeDays: null as number | null,
  warningDays: null as number | null,
  minStock: null as number | null,
  maxStock: null as number | null
})

// 表单验证规则
const formRules: FormRules = {
  code: [
    { required: true, message: '请输入成品编码', trigger: 'blur' },
    { max: 50, message: '成品编码长度不能超过50个字符', trigger: 'blur' }
  ],
  name: [
    { required: true, message: '请输入成品名称', trigger: 'blur' },
    { max: 100, message: '成品名称长度不能超过100个字符', trigger: 'blur' }
  ],
  unit: [
    { required: true, message: '请输入单位', trigger: 'blur' },
    { max: 20, message: '单位长度不能超过20个字符', trigger: 'blur' }
  ]
}

// 详情对话框
const detailDialogVisible = ref(false)
const detailData = ref<ProductDetail | null>(null)

// 类别管理对话框
const categoryDialogVisible = ref(false)
const categoryFormVisible = ref(false)
const categorySubmitLoading = ref(false)
const categoryFormRef = ref<FormInstance>()
const editingCategoryId = ref<number | null>(null)

const categoryFormTitle = computed(() => (editingCategoryId.value ? '编辑类别' : '新增类别'))

const categoryFormData = reactive({
  name: '',
  sort: 0
})

const categoryFormRules: FormRules = {
  name: [
    { required: true, message: '请输入类别名称', trigger: 'blur' },
    { max: 50, message: '类别名称长度不能超过50个字符', trigger: 'blur' }
  ]
}

// 获取类别列表
async function fetchCategoryList() {
  try {
    const res = await getProductCategoryList()
    categoryList.value = res.data || []
  } catch (error) {
    console.error('获取类别列表失败:', error)
  }
}

// 获取成品列表
async function fetchProductList() {
  loading.value = true
  try {
    const res = await getProductList(queryParams)
    productList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取成品列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchProductList()
}

// 重置搜索
function handleReset() {
  queryParams.code = ''
  queryParams.name = ''
  queryParams.status = undefined
  queryParams.page = 1
  fetchProductList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchProductList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchProductList()
}

// 新增成品
function handleCreate() {
  isEdit.value = false
  editingId.value = null
  dialogVisible.value = true
}

// 编辑成品
async function handleEdit(row: ProductListItem) {
  isEdit.value = true
  editingId.value = row.id
  try {
    const res = await getProductDetail(row.id)
    const data = res.data
    formData.code = data.code
    formData.categoryId = data.categoryId
    formData.name = data.name
    formData.spec = data.spec || ''
    formData.unit = data.unit
    formData.barcode = data.barcode || ''
    formData.version = data.version || ''
    formData.description = data.description || ''
    formData.shelfLifeDays = data.shelfLifeDays
    formData.warningDays = data.warningDays
    formData.minStock = data.minStock
    formData.maxStock = data.maxStock
    dialogVisible.value = true
  } catch (error) {
    console.error('获取成品详情失败:', error)
  }
}

// 查看详情
async function handleView(row: ProductListItem) {
  try {
    const res = await getProductDetail(row.id)
    detailData.value = res.data
    detailDialogVisible.value = true
  } catch (error) {
    console.error('获取成品详情失败:', error)
  }
}

// 对话框关闭
function handleDialogClosed() {
  formRef.value?.resetFields()
  formData.code = ''
  formData.categoryId = null
  formData.name = ''
  formData.spec = ''
  formData.unit = 'PCS'
  formData.barcode = ''
  formData.version = ''
  formData.description = ''
  formData.shelfLifeDays = null
  formData.warningDays = null
  formData.minStock = null
  formData.maxStock = null
  editingId.value = null
}

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return

  await formRef.value.validate(async (valid) => {
    if (!valid) return

    submitLoading.value = true
    try {
      const data = {
        code: formData.code,
        categoryId: formData.categoryId,
        name: formData.name,
        spec: formData.spec || undefined,
        unit: formData.unit,
        barcode: formData.barcode || undefined,
        version: formData.version || undefined,
        description: formData.description || undefined,
        shelfLifeDays: formData.shelfLifeDays,
        warningDays: formData.warningDays,
        minStock: formData.minStock,
        maxStock: formData.maxStock
      }

      if (isEdit.value && editingId.value) {
        await updateProduct(editingId.value, data)
        ElMessage.success('更新成功')
      } else {
        await createProduct(data)
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchProductList()
    } catch (error) {
      console.error('提交失败:', error)
    } finally {
      submitLoading.value = false
    }
  })
}

// 切换状态
async function handleToggleStatus(row: ProductListItem) {
  const newStatus = row.status === 1 ? 0 : 1
  const action = newStatus === 1 ? '启用' : '禁用'

  try {
    await ElMessageBox.confirm(`确定要${action}成品 "${row.name}" 吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await updateProductStatus(row.id, newStatus as 0 | 1)
    ElMessage.success(`${action}成功`)
    fetchProductList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('更新状态失败:', error)
    }
  }
}

// 删除成品
async function handleDelete(row: ProductListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除成品 "${row.name}" 吗？删除后无法恢复。`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await deleteProduct(row.id)
    ElMessage.success('删除成功')
    fetchProductList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
    }
  }
}

// 类别管理相关方法
function handleAddCategory() {
  editingCategoryId.value = null
  categoryFormData.name = ''
  categoryFormData.sort = 0
  categoryFormVisible.value = true
}

function handleEditCategory(row: ProductCategory) {
  editingCategoryId.value = row.id
  categoryFormData.name = row.name
  categoryFormData.sort = row.sort
  categoryFormVisible.value = true
}

async function handleDeleteCategory(row: ProductCategory) {
  try {
    await ElMessageBox.confirm(`确定要删除类别 "${row.name}" 吗？`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await deleteProductCategory(row.id)
    ElMessage.success('删除成功')
    fetchCategoryList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除类别失败:', error)
    }
  }
}

function handleCategoryFormClosed() {
  categoryFormRef.value?.resetFields()
  categoryFormData.name = ''
  categoryFormData.sort = 0
  editingCategoryId.value = null
}

async function handleCategorySubmit() {
  if (!categoryFormRef.value) return

  await categoryFormRef.value.validate(async (valid) => {
    if (!valid) return

    categorySubmitLoading.value = true
    try {
      if (editingCategoryId.value) {
        await updateProductCategory(editingCategoryId.value, categoryFormData)
        ElMessage.success('更新成功')
      } else {
        await createProductCategory(categoryFormData)
        ElMessage.success('创建成功')
      }
      categoryFormVisible.value = false
      fetchCategoryList()
    } catch (error) {
      console.error('提交类别失败:', error)
    } finally {
      categorySubmitLoading.value = false
    }
  })
}

// 表格选择变化
function handleSelectionChange(rows: ProductListItem[]) {
  selectedRows.value = rows
}

// 批量操作
const batchUpdateFileRef = ref<HTMLInputElement | null>(null)

async function handleBatchCommand(command: string) {
  if (command === 'batchUpdate') {
    // 批量修改 - 触发文件选择
    batchUpdateFileRef.value?.click()
    return
  }

  if (selectedRows.value.length === 0) {
    ElMessage.warning('请先选择要操作的成品')
    return
  }

  if (command === 'batchDelete') {
    try {
      await ElMessageBox.confirm(`确定要批量删除选中的 ${selectedRows.value.length} 个成品吗？删除后无法恢复。`, '警告', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })

      for (const row of selectedRows.value) {
        await deleteProduct(row.id)
      }
      ElMessage.success('批量删除成功')
      fetchProductList()
    } catch (error: any) {
      if (error !== 'cancel') {
        console.error('批量删除失败:', error)
      }
    }
  }
}

// 处理批量修改文件选择
async function handleBatchUpdateFileChange(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  // 验证文件类型
  if (!file.name.endsWith('.xlsx') && !file.name.endsWith('.xls')) {
    ElMessage.error('请上传Excel文件(.xlsx或.xls)')
    target.value = ''
    return
  }

  // 立即显示loading状态
  loading.value = true
  ElMessage.info('正在处理文件，请稍候...')
  
  // 使用setTimeout让UI有机会更新
  await new Promise(resolve => setTimeout(resolve, 50))

  try {
    const res = await batchUpdateProducts(file)
    importResult.value = res.data
    importResultVisible.value = true
    fetchProductList()
  } catch (error: any) {
    console.error('批量修改失败:', error)
    ElMessage.error(error.response?.data?.message || '批量修改失败')
  } finally {
    loading.value = false
    target.value = '' // 清空文件选择
  }
}

// 导入导出操作
const fileInputRef = ref<HTMLInputElement | null>(null)
const importLoading = ref(false)
const importResultVisible = ref(false)
const importResult = ref<ImportResult | null>(null)

async function handleImportExportCommand(command: string) {
  if (command === 'downloadTemplate') {
    // 下载导入模版
    try {
      const res = await downloadProductTemplate()
      downloadBlob(res as unknown as Blob, '成品导入模板.xlsx')
      ElMessage.success('模板下载成功')
    } catch (error) {
      console.error('下载模板失败:', error)
      ElMessage.error('下载模板失败')
    }
  } else if (command === 'import') {
    // 批量导入 - 触发文件选择
    fileInputRef.value?.click()
  } else if (command === 'export') {
    // 批量导出
    try {
      const ids = selectedRows.value.length > 0 ? selectedRows.value.map(row => row.id) : undefined
      const res = await exportProducts(ids)
      downloadBlob(res as unknown as Blob, `成品列表_${formatDate(new Date())}.xlsx`)
      ElMessage.success('导出成功')
    } catch (error) {
      console.error('导出失败:', error)
      ElMessage.error('导出失败')
    }
  }
}

// 处理文件选择
async function handleFileChange(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  // 验证文件类型
  if (!file.name.endsWith('.xlsx') && !file.name.endsWith('.xls')) {
    ElMessage.error('请上传Excel文件(.xlsx或.xls)')
    target.value = ''
    return
  }

  importLoading.value = true
  try {
    const res = await importProducts(file)
    importResult.value = res.data
    importResultVisible.value = true
    fetchProductList()
  } catch (error: any) {
    console.error('导入失败:', error)
    ElMessage.error(error.response?.data?.message || '导入失败')
  } finally {
    importLoading.value = false
    target.value = '' // 清空文件选择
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
  fetchCategoryList()
  fetchProductList()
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

.action-buttons {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.action-row {
  display: flex;
  justify-content: space-evenly;
}

.category-header {
  margin-bottom: 12px;
}

:deep(.table-header-center) {
  text-align: center !important;
}

:deep(.table-cell-center) {
  text-align: center !important;
}

.import-errors {
  margin-top: 16px;
}

.error-title {
  font-weight: bold;
  margin-bottom: 8px;
  color: #f56c6c;
}

.error-list {
  max-height: 200px;
  overflow-y: auto;
  background: #fef0f0;
  border-radius: 4px;
  padding: 8px;
}

.error-item {
  padding: 4px 0;
  color: #f56c6c;
  font-size: 13px;
}
</style>

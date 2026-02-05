<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>库位管理</span>
          <div>
            <el-button type="success" icon="DocumentAdd" @click="handleBatchCreate">批量创建</el-button>
            <el-button type="primary" icon="Plus" @click="handleCreate">新增库位</el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="所属仓库">
          <el-select v-model="queryParams.warehouseId" placeholder="全部" clearable style="width: 150px">
            <el-option
              v-for="item in warehouseOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="库位编码">
          <el-input
            v-model="queryParams.code"
            placeholder="请输入库位编码"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="区域">
          <el-input
            v-model="queryParams.zone"
            placeholder="请输入区域"
            clearable
            style="width: 100px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 100px">
            <el-option label="启用" :value="1" />
            <el-option label="禁用" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 库位列表 -->
      <el-table
        v-loading="loading"
        :data="locationList"
        border
        stripe
        header-cell-class-name="table-header-center"
        cell-class-name="table-cell-center"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="50" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="warehouseName" label="所属仓库" min-width="120" />
        <el-table-column prop="code" label="库位编码" min-width="140" />
        <el-table-column prop="zone" label="区域" width="80" />
        <el-table-column prop="row" label="排" width="60" />
        <el-table-column prop="shelf" label="货架" width="60" />
        <el-table-column prop="level" label="层" width="60" />
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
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

      <!-- 批量操作 -->
      <div v-if="selectedRows.length > 0" class="batch-actions">
        <span>已选择 {{ selectedRows.length }} 项</span>
        <el-button type="primary" size="small" icon="Printer" @click="handlePrintBarcodes">
          打印条码
        </el-button>
      </div>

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
      width="500px"
      :close-on-click-modal="false"
      @closed="handleDialogClosed"
    >
      <el-form ref="formRef" :model="formData" :rules="formRules" label-width="80px">
        <el-form-item label="所属仓库" prop="warehouseId">
          <el-select v-model="formData.warehouseId" placeholder="请选择仓库" style="width: 100%">
            <el-option
              v-for="item in warehouseOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="区域" prop="zone">
          <el-input v-model="formData.zone" placeholder="请输入区域（如 A）" maxlength="10" />
        </el-form-item>
        <el-form-item label="排号" prop="row">
          <el-input v-model="formData.row" placeholder="请输入排号（如 01）" maxlength="10" />
        </el-form-item>
        <el-form-item label="货架号" prop="shelf">
          <el-input v-model="formData.shelf" placeholder="请输入货架号（如 01）" maxlength="10" />
        </el-form-item>
        <el-form-item label="层号" prop="level">
          <el-input v-model="formData.level" placeholder="请输入层号（如 01）" maxlength="10" />
        </el-form-item>
        <el-form-item v-if="!isEdit" label="预览编码">
          <span class="code-preview">{{ previewCode }}</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 批量创建对话框 -->
    <el-dialog
      v-model="batchDialogVisible"
      title="批量创建库位"
      width="500px"
      :close-on-click-modal="false"
      @closed="handleBatchDialogClosed"
    >
      <el-form ref="batchFormRef" :model="batchFormData" :rules="batchFormRules" label-width="100px">
        <el-form-item label="所属仓库" prop="warehouseId">
          <el-select v-model="batchFormData.warehouseId" placeholder="请选择仓库" style="width: 100%">
            <el-option
              v-for="item in warehouseOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="区域" prop="zone">
          <el-input v-model="batchFormData.zone" placeholder="请输入区域（如 A）" maxlength="10" />
        </el-form-item>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="排号起始" prop="rowStart">
              <el-input-number v-model="batchFormData.rowStart" :min="1" :max="99" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="排号结束" prop="rowEnd">
              <el-input-number v-model="batchFormData.rowEnd" :min="1" :max="99" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="货架起始" prop="shelfStart">
              <el-input-number v-model="batchFormData.shelfStart" :min="1" :max="99" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="货架结束" prop="shelfEnd">
              <el-input-number v-model="batchFormData.shelfEnd" :min="1" :max="99" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="层号起始" prop="levelStart">
              <el-input-number v-model="batchFormData.levelStart" :min="1" :max="99" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="层号结束" prop="levelEnd">
              <el-input-number v-model="batchFormData.levelEnd" :min="1" :max="99" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="预计创建">
          <span class="batch-preview">{{ batchPreviewCount }} 个库位</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="batchDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="batchSubmitLoading" @click="handleBatchSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 详情对话框 -->
    <el-dialog v-model="detailDialogVisible" title="库位详情" width="500px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="库位编码">{{ detailData?.code }}</el-descriptions-item>
        <el-descriptions-item label="所属仓库">{{ detailData?.warehouseName }}</el-descriptions-item>
        <el-descriptions-item label="区域">{{ detailData?.zone }}</el-descriptions-item>
        <el-descriptions-item label="排号">{{ detailData?.row }}</el-descriptions-item>
        <el-descriptions-item label="货架号">{{ detailData?.shelf }}</el-descriptions-item>
        <el-descriptions-item label="层号">{{ detailData?.level }}</el-descriptions-item>
        <el-descriptions-item label="层条码" :span="2">{{ detailData?.barcode }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="detailData?.status === 1 ? 'success' : 'danger'">
            {{ detailData?.status === 1 ? '启用' : '禁用' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="创建人">{{ detailData?.createdBy }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ detailData?.createdAt }}</el-descriptions-item>
        <el-descriptions-item label="修改人">{{ detailData?.updatedBy }}</el-descriptions-item>
        <el-descriptions-item label="修改时间">{{ detailData?.updatedAt }}</el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  getLocationList,
  getLocationDetail,
  createLocation,
  updateLocation,
  deleteLocation,
  updateLocationStatus,
  batchCreateLocations,
  getLocationBarcodes,
  type LocationListItem,
  type LocationDetail,
  type LocationQueryParams
} from '@/api/location'
import { getWarehouseOptions, type WarehouseOption } from '@/api/warehouse'

// 仓库选项
const warehouseOptions = ref<WarehouseOption[]>([])

// 查询参数
const queryParams = reactive<LocationQueryParams>({
  page: 1,
  pageSize: 10,
  warehouseId: undefined,
  code: '',
  zone: '',
  status: undefined
})

// 列表数据
const loading = ref(false)
const locationList = ref<LocationListItem[]>([])
const total = ref(0)
const selectedRows = ref<LocationListItem[]>([])

// 对话框
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑库位' : '新增库位'))

// 表单数据
const formData = reactive({
  warehouseId: undefined as number | undefined,
  zone: '',
  row: '',
  shelf: '',
  level: ''
})

// 预览编码
const previewCode = computed(() => {
  if (formData.zone && formData.row && formData.shelf && formData.level) {
    return `${formData.zone}-${formData.row}-${formData.shelf}-${formData.level}`
  }
  return '区域-排-货架-层'
})

// 表单验证规则
const formRules: FormRules = {
  warehouseId: [{ required: true, message: '请选择仓库', trigger: 'change' }],
  zone: [
    { required: true, message: '请输入区域', trigger: 'blur' },
    { max: 10, message: '区域长度不能超过10个字符', trigger: 'blur' }
  ],
  row: [
    { required: true, message: '请输入排号', trigger: 'blur' },
    { max: 10, message: '排号长度不能超过10个字符', trigger: 'blur' }
  ],
  shelf: [
    { required: true, message: '请输入货架号', trigger: 'blur' },
    { max: 10, message: '货架号长度不能超过10个字符', trigger: 'blur' }
  ],
  level: [
    { required: true, message: '请输入层号', trigger: 'blur' },
    { max: 10, message: '层号长度不能超过10个字符', trigger: 'blur' }
  ]
}

// 批量创建对话框
const batchDialogVisible = ref(false)
const batchSubmitLoading = ref(false)
const batchFormRef = ref<FormInstance>()

const batchFormData = reactive({
  warehouseId: undefined as number | undefined,
  zone: '',
  rowStart: 1,
  rowEnd: 1,
  shelfStart: 1,
  shelfEnd: 1,
  levelStart: 1,
  levelEnd: 1
})

const batchPreviewCount = computed(() => {
  const rows = Math.max(0, batchFormData.rowEnd - batchFormData.rowStart + 1)
  const shelves = Math.max(0, batchFormData.shelfEnd - batchFormData.shelfStart + 1)
  const levels = Math.max(0, batchFormData.levelEnd - batchFormData.levelStart + 1)
  return rows * shelves * levels
})

const batchFormRules: FormRules = {
  warehouseId: [{ required: true, message: '请选择仓库', trigger: 'change' }],
  zone: [
    { required: true, message: '请输入区域', trigger: 'blur' },
    { max: 10, message: '区域长度不能超过10个字符', trigger: 'blur' }
  ],
  rowStart: [{ required: true, message: '请输入排号起始', trigger: 'blur' }],
  rowEnd: [{ required: true, message: '请输入排号结束', trigger: 'blur' }],
  shelfStart: [{ required: true, message: '请输入货架起始', trigger: 'blur' }],
  shelfEnd: [{ required: true, message: '请输入货架结束', trigger: 'blur' }],
  levelStart: [{ required: true, message: '请输入层号起始', trigger: 'blur' }],
  levelEnd: [{ required: true, message: '请输入层号结束', trigger: 'blur' }]
}

// 详情对话框
const detailDialogVisible = ref(false)
const detailData = ref<LocationDetail | null>(null)

// 获取仓库选项
async function fetchWarehouseOptions() {
  try {
    const res = await getWarehouseOptions()
    warehouseOptions.value = res.data || []
  } catch (error) {
    console.error('获取仓库选项失败:', error)
  }
}

// 获取库位列表
async function fetchLocationList() {
  loading.value = true
  try {
    const res = await getLocationList(queryParams)
    locationList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取库位列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchLocationList()
}

// 重置搜索
function handleReset() {
  queryParams.warehouseId = undefined
  queryParams.code = ''
  queryParams.zone = ''
  queryParams.status = undefined
  queryParams.page = 1
  fetchLocationList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchLocationList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchLocationList()
}

// 选择改变
function handleSelectionChange(rows: LocationListItem[]) {
  selectedRows.value = rows
}

// 新增库位
function handleCreate() {
  isEdit.value = false
  editingId.value = null
  dialogVisible.value = true
}

// 编辑库位
async function handleEdit(row: LocationListItem) {
  isEdit.value = true
  editingId.value = row.id
  try {
    const res = await getLocationDetail(row.id)
    const data = res.data
    formData.warehouseId = data.warehouseId
    formData.zone = data.zone
    formData.row = data.row
    formData.shelf = data.shelf
    formData.level = data.level
    dialogVisible.value = true
  } catch (error) {
    console.error('获取库位详情失败:', error)
  }
}

// 查看详情
async function handleView(row: LocationListItem) {
  try {
    const res = await getLocationDetail(row.id)
    detailData.value = res.data
    detailDialogVisible.value = true
  } catch (error) {
    console.error('获取库位详情失败:', error)
  }
}

// 对话框关闭
function handleDialogClosed() {
  formRef.value?.resetFields()
  formData.warehouseId = undefined
  formData.zone = ''
  formData.row = ''
  formData.shelf = ''
  formData.level = ''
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
        warehouseId: formData.warehouseId!,
        zone: formData.zone,
        row: formData.row,
        shelf: formData.shelf,
        level: formData.level
      }

      if (isEdit.value && editingId.value) {
        await updateLocation(editingId.value, data)
        ElMessage.success('更新成功')
      } else {
        await createLocation(data)
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchLocationList()
    } catch (error) {
      console.error('提交失败:', error)
    } finally {
      submitLoading.value = false
    }
  })
}

// 批量创建
function handleBatchCreate() {
  batchDialogVisible.value = true
}

// 批量创建对话框关闭
function handleBatchDialogClosed() {
  batchFormRef.value?.resetFields()
  batchFormData.warehouseId = undefined
  batchFormData.zone = ''
  batchFormData.rowStart = 1
  batchFormData.rowEnd = 1
  batchFormData.shelfStart = 1
  batchFormData.shelfEnd = 1
  batchFormData.levelStart = 1
  batchFormData.levelEnd = 1
}

// 提交批量创建
async function handleBatchSubmit() {
  if (!batchFormRef.value) return

  await batchFormRef.value.validate(async (valid) => {
    if (!valid) return

    if (batchPreviewCount.value === 0) {
      ElMessage.warning('请检查范围设置，预计创建数量为0')
      return
    }

    if (batchPreviewCount.value > 1000) {
      ElMessage.warning('单次批量创建不能超过1000个库位')
      return
    }

    batchSubmitLoading.value = true
    try {
      const res = await batchCreateLocations({
        warehouseId: batchFormData.warehouseId!,
        zone: batchFormData.zone,
        rowStart: batchFormData.rowStart,
        rowEnd: batchFormData.rowEnd,
        shelfStart: batchFormData.shelfStart,
        shelfEnd: batchFormData.shelfEnd,
        levelStart: batchFormData.levelStart,
        levelEnd: batchFormData.levelEnd
      })
      ElMessage.success(`成功创建 ${res.data.count} 个库位`)
      batchDialogVisible.value = false
      fetchLocationList()
    } catch (error) {
      console.error('批量创建失败:', error)
    } finally {
      batchSubmitLoading.value = false
    }
  })
}

// 切换状态
async function handleToggleStatus(row: LocationListItem) {
  const newStatus = row.status === 1 ? 0 : 1
  const action = newStatus === 1 ? '启用' : '禁用'

  try {
    await ElMessageBox.confirm(`确定要${action}库位 "${row.code}" 吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await updateLocationStatus(row.id, newStatus as 0 | 1)
    ElMessage.success(`${action}成功`)
    fetchLocationList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('更新状态失败:', error)
    }
  }
}

// 删除库位
async function handleDelete(row: LocationListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除库位 "${row.code}" 吗？删除后无法恢复。`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await deleteLocation(row.id)
    ElMessage.success('删除成功')
    fetchLocationList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
    }
  }
}

// 打印条码
async function handlePrintBarcodes() {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要打印的库位')
    return
  }

  try {
    const ids = selectedRows.value.map(row => row.id)
    const res = await getLocationBarcodes(ids)
    // 这里可以调用打印功能，暂时只显示数据
    console.log('条码数据:', res.data)
    ElMessage.success(`已获取 ${res.data.length} 个库位的条码数据，打印功能待实现`)
  } catch (error) {
    console.error('获取条码数据失败:', error)
  }
}

// 初始化
onMounted(() => {
  fetchWarehouseOptions()
  fetchLocationList()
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

.search-form {
  margin-bottom: 16px;
}

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.batch-actions {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-top: 16px;
  padding: 12px;
  background-color: #f5f7fa;
  border-radius: 4px;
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

:deep(.table-header-center) {
  text-align: center !important;
}

:deep(.table-cell-center) {
  text-align: center !important;
}

.code-preview {
  color: #409eff;
  font-weight: 500;
}

.batch-preview {
  color: #67c23a;
  font-weight: 500;
}
</style>

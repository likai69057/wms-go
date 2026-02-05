<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>仓库管理</span>
          <el-button type="primary" icon="Plus" @click="handleCreate">新增仓库</el-button>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="仓库编码">
          <el-input
            v-model="queryParams.code"
            placeholder="请输入仓库编码"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="仓库名称">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入仓库名称"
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

      <!-- 仓库列表 -->
      <el-table v-loading="loading" :data="warehouseList" border stripe header-cell-class-name="table-header-center" cell-class-name="table-cell-center">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="code" label="仓库编码" min-width="120" />
        <el-table-column prop="name" label="仓库名称" min-width="150" />
        <el-table-column prop="address" label="地址" min-width="200">
          <template #default="{ row }">
            {{ row.address || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="manager" label="负责人" width="100">
          <template #default="{ row }">
            {{ row.manager || '-' }}
          </template>
        </el-table-column>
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
        <el-form-item label="仓库编码" prop="code">
          <el-input v-model="formData.code" placeholder="请输入仓库编码" maxlength="50" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="仓库名称" prop="name">
          <el-input v-model="formData.name" placeholder="请输入仓库名称" maxlength="100" />
        </el-form-item>
        <el-form-item label="地址" prop="address">
          <el-input v-model="formData.address" placeholder="请输入地址" maxlength="200" />
        </el-form-item>
        <el-form-item label="负责人" prop="manager">
          <el-input v-model="formData.manager" placeholder="请输入负责人" maxlength="50" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 详情对话框 -->
    <el-dialog v-model="detailDialogVisible" title="仓库详情" width="500px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="仓库编码">{{ detailData?.code }}</el-descriptions-item>
        <el-descriptions-item label="仓库名称">{{ detailData?.name }}</el-descriptions-item>
        <el-descriptions-item label="地址" :span="2">{{ detailData?.address || '-' }}</el-descriptions-item>
        <el-descriptions-item label="负责人">{{ detailData?.manager || '-' }}</el-descriptions-item>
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
import { ref, reactive, computed } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  getWarehouseList,
  getWarehouseDetail,
  createWarehouse,
  updateWarehouse,
  deleteWarehouse,
  updateWarehouseStatus,
  type WarehouseListItem,
  type WarehouseDetail,
  type WarehouseQueryParams
} from '@/api/warehouse'

// 查询参数
const queryParams = reactive<WarehouseQueryParams>({
  page: 1,
  pageSize: 10,
  code: '',
  name: '',
  status: undefined
})

// 列表数据
const loading = ref(false)
const warehouseList = ref<WarehouseListItem[]>([])
const total = ref(0)

// 对话框
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑仓库' : '新增仓库'))

// 表单数据
const formData = reactive({
  code: '',
  name: '',
  address: '',
  manager: ''
})

// 表单验证规则
const formRules: FormRules = {
  code: [
    { required: true, message: '请输入仓库编码', trigger: 'blur' },
    { max: 50, message: '仓库编码长度不能超过50个字符', trigger: 'blur' }
  ],
  name: [
    { required: true, message: '请输入仓库名称', trigger: 'blur' },
    { max: 100, message: '仓库名称长度不能超过100个字符', trigger: 'blur' }
  ]
}

// 详情对话框
const detailDialogVisible = ref(false)
const detailData = ref<WarehouseDetail | null>(null)

// 获取仓库列表
async function fetchWarehouseList() {
  loading.value = true
  try {
    const res = await getWarehouseList(queryParams)
    warehouseList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取仓库列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchWarehouseList()
}

// 重置搜索
function handleReset() {
  queryParams.code = ''
  queryParams.name = ''
  queryParams.status = undefined
  queryParams.page = 1
  fetchWarehouseList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchWarehouseList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchWarehouseList()
}

// 新增仓库
function handleCreate() {
  isEdit.value = false
  editingId.value = null
  dialogVisible.value = true
}

// 编辑仓库
async function handleEdit(row: WarehouseListItem) {
  isEdit.value = true
  editingId.value = row.id
  try {
    const res = await getWarehouseDetail(row.id)
    const data = res.data
    formData.code = data.code
    formData.name = data.name
    formData.address = data.address || ''
    formData.manager = data.manager || ''
    dialogVisible.value = true
  } catch (error) {
    console.error('获取仓库详情失败:', error)
  }
}

// 查看详情
async function handleView(row: WarehouseListItem) {
  try {
    const res = await getWarehouseDetail(row.id)
    detailData.value = res.data
    detailDialogVisible.value = true
  } catch (error) {
    console.error('获取仓库详情失败:', error)
  }
}

// 对话框关闭
function handleDialogClosed() {
  formRef.value?.resetFields()
  formData.code = ''
  formData.name = ''
  formData.address = ''
  formData.manager = ''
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
        name: formData.name,
        address: formData.address || null,
        manager: formData.manager || null
      }

      if (isEdit.value && editingId.value) {
        await updateWarehouse(editingId.value, data)
        ElMessage.success('更新成功')
      } else {
        await createWarehouse(data)
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchWarehouseList()
    } catch (error) {
      console.error('提交失败:', error)
    } finally {
      submitLoading.value = false
    }
  })
}

// 切换状态
async function handleToggleStatus(row: WarehouseListItem) {
  const newStatus = row.status === 1 ? 0 : 1
  const action = newStatus === 1 ? '启用' : '禁用'

  try {
    await ElMessageBox.confirm(`确定要${action}仓库 "${row.name}" 吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await updateWarehouseStatus(row.id, newStatus as 0 | 1)
    ElMessage.success(`${action}成功`)
    fetchWarehouseList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('更新状态失败:', error)
    }
  }
}

// 删除仓库
async function handleDelete(row: WarehouseListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除仓库 "${row.name}" 吗？删除后无法恢复。`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await deleteWarehouse(row.id)
    ElMessage.success('删除成功')
    fetchWarehouseList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
    }
  }
}

// 初始化
fetchWarehouseList()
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
</style>

<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>客户管理</span>
          <el-button type="primary" icon="Plus" @click="handleCreate">新增客户</el-button>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="客户编码">
          <el-input
            v-model="queryParams.code"
            placeholder="请输入客户编码"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="客户名称">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入客户名称"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 客户列表 -->
      <el-table v-loading="loading" :data="customerList" border stripe header-cell-class-name="table-header-center" cell-class-name="table-cell-center">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="code" label="客户编码" min-width="120" />
        <el-table-column prop="name" label="客户名称" min-width="150" />
        <el-table-column prop="contact" label="联系人" min-width="100">
          <template #default="{ row }">
            {{ row.contact || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="phone" label="电话" min-width="130">
          <template #default="{ row }">
            {{ row.phone || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="address" label="地址" min-width="200">
          <template #default="{ row }">
            {{ row.address || '-' }}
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
        <el-form-item label="客户编码" prop="code">
          <el-input v-model="formData.code" placeholder="请输入客户编码" maxlength="50" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="客户名称" prop="name">
          <el-input v-model="formData.name" placeholder="请输入客户名称" maxlength="100" />
        </el-form-item>
        <el-form-item label="联系人" prop="contact">
          <el-input v-model="formData.contact" placeholder="请输入联系人" maxlength="50" />
        </el-form-item>
        <el-form-item label="电话" prop="phone">
          <el-input v-model="formData.phone" placeholder="请输入电话" maxlength="20" />
        </el-form-item>
        <el-form-item label="地址" prop="address">
          <el-input v-model="formData.address" type="textarea" placeholder="请输入地址" maxlength="200" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 详情对话框 -->
    <el-dialog v-model="detailDialogVisible" title="客户详情" width="500px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="客户编码">{{ detailData?.code }}</el-descriptions-item>
        <el-descriptions-item label="客户名称">{{ detailData?.name }}</el-descriptions-item>
        <el-descriptions-item label="联系人">{{ detailData?.contact || '-' }}</el-descriptions-item>
        <el-descriptions-item label="电话">{{ detailData?.phone || '-' }}</el-descriptions-item>
        <el-descriptions-item label="地址" :span="2">{{ detailData?.address || '-' }}</el-descriptions-item>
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
  getCustomerList,
  getCustomerDetail,
  createCustomer,
  updateCustomer,
  deleteCustomer,
  type CustomerListItem,
  type CustomerDetail,
  type CustomerQueryParams
} from '@/api/customer'

// 查询参数
const queryParams = reactive<CustomerQueryParams>({
  page: 1,
  pageSize: 10,
  code: '',
  name: ''
})

// 列表数据
const loading = ref(false)
const customerList = ref<CustomerListItem[]>([])
const total = ref(0)

// 对话框
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑客户' : '新增客户'))

// 表单数据
const formData = reactive({
  code: '',
  name: '',
  contact: '',
  phone: '',
  address: ''
})

// 表单验证规则
const formRules: FormRules = {
  code: [
    { required: true, message: '请输入客户编码', trigger: 'blur' },
    { max: 50, message: '客户编码长度不能超过50个字符', trigger: 'blur' }
  ],
  name: [
    { required: true, message: '请输入客户名称', trigger: 'blur' },
    { max: 100, message: '客户名称长度不能超过100个字符', trigger: 'blur' }
  ]
}

// 详情对话框
const detailDialogVisible = ref(false)
const detailData = ref<CustomerDetail | null>(null)

// 获取客户列表
async function fetchCustomerList() {
  loading.value = true
  try {
    const res = await getCustomerList(queryParams)
    customerList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取客户列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchCustomerList()
}

// 重置搜索
function handleReset() {
  queryParams.code = ''
  queryParams.name = ''
  queryParams.page = 1
  fetchCustomerList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchCustomerList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchCustomerList()
}

// 新增客户
function handleCreate() {
  isEdit.value = false
  editingId.value = null
  dialogVisible.value = true
}

// 编辑客户
async function handleEdit(row: CustomerListItem) {
  isEdit.value = true
  editingId.value = row.id
  try {
    const res = await getCustomerDetail(row.id)
    const data = res.data
    formData.code = data.code
    formData.name = data.name
    formData.contact = data.contact || ''
    formData.phone = data.phone || ''
    formData.address = data.address || ''
    dialogVisible.value = true
  } catch (error) {
    console.error('获取客户详情失败:', error)
  }
}

// 查看详情
async function handleView(row: CustomerListItem) {
  try {
    const res = await getCustomerDetail(row.id)
    detailData.value = res.data
    detailDialogVisible.value = true
  } catch (error) {
    console.error('获取客户详情失败:', error)
  }
}

// 对话框关闭
function handleDialogClosed() {
  formRef.value?.resetFields()
  formData.code = ''
  formData.name = ''
  formData.contact = ''
  formData.phone = ''
  formData.address = ''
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
        contact: formData.contact || undefined,
        phone: formData.phone || undefined,
        address: formData.address || undefined
      }

      if (isEdit.value && editingId.value) {
        await updateCustomer(editingId.value, data)
        ElMessage.success('更新成功')
      } else {
        await createCustomer(data)
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchCustomerList()
    } catch (error) {
      console.error('提交失败:', error)
    } finally {
      submitLoading.value = false
    }
  })
}

// 删除客户
async function handleDelete(row: CustomerListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除客户 "${row.name}" 吗？删除后无法恢复。`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await deleteCustomer(row.id)
    ElMessage.success('删除成功')
    fetchCustomerList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
    }
  }
}

// 初始化
fetchCustomerList()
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

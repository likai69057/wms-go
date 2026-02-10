<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>供应商管理</span>
          <el-button type="primary" icon="Plus" @click="handleCreate">新增供应商</el-button>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="供应商编码">
          <el-input v-model="queryParams.code" placeholder="请输入编码" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="供应商名称">
          <el-input v-model="queryParams.name" placeholder="请输入名称" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="供应商类型">
          <el-select v-model="queryParams.type" placeholder="请选择" clearable style="width: 140px">
            <el-option label="纸张供应商" value="paper" />
            <el-option label="油墨供应商" value="ink" />
            <el-option label="辅料供应商" value="auxiliary" />
            <el-option label="综合供应商" value="comprehensive" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="请选择" clearable style="width: 120px">
            <el-option label="合格" value="qualified" />
            <el-option label="待审核" value="pending" />
            <el-option label="黑名单" value="blacklist" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 列表 -->
      <el-table v-loading="loading" :data="list" border stripe>
        <el-table-column prop="code" label="供应商编码" min-width="120" />
        <el-table-column prop="name" label="供应商名称" min-width="150" />
        <el-table-column prop="type" label="类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getTypeTagType(row.type)">{{ getTypeName(row.type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="contactPerson" label="联系人" width="100" />
        <el-table-column prop="phone" label="电话" width="130" />
        <el-table-column prop="grade" label="等级" width="80">
          <template #default="{ row }">
            <el-tag :type="getGradeTagType(row.grade)" size="small">{{ row.grade || '-' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="getStatusTagType(row.status)">{{ getStatusName(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="paymentTerms" label="付款期" width="90">
          <template #default="{ row }">
            {{ row.paymentTerms ? row.paymentTerms + '天' : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="160" />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link icon="View" @click="handleView(row)">详情</el-button>
            <el-button type="primary" link icon="Edit" @click="handleEdit(row)">编辑</el-button>
            <el-button type="danger" link icon="Delete" @click="handleDelete(row)">删除</el-button>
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
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="600px" :close-on-click-modal="false" @closed="handleDialogClosed">
      <el-form ref="formRef" :model="formData" :rules="formRules" label-width="100px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="供应商编码" prop="code">
              <el-input v-model="formData.code" placeholder="请输入编码" :disabled="isEdit" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="供应商名称" prop="name">
              <el-input v-model="formData.name" placeholder="请输入名称" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="供应商类型" prop="type">
              <el-select v-model="formData.type" placeholder="请选择" style="width: 100%">
                <el-option label="纸张供应商" value="paper" />
                <el-option label="油墨供应商" value="ink" />
                <el-option label="辅料供应商" value="auxiliary" />
                <el-option label="综合供应商" value="comprehensive" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="简称" prop="shortName">
              <el-input v-model="formData.shortName" placeholder="请输入简称" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="等级" prop="grade">
              <el-select v-model="formData.grade" placeholder="请选择" style="width: 100%">
                <el-option label="A级" value="A" />
                <el-option label="B级" value="B" />
                <el-option label="C级" value="C" />
                <el-option label="D级" value="D" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态" prop="status">
              <el-select v-model="formData.status" placeholder="请选择" style="width: 100%">
                <el-option label="合格" value="qualified" />
                <el-option label="待审核" value="pending" />
                <el-option label="黑名单" value="blacklist" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="联系人" prop="contactPerson">
              <el-input v-model="formData.contactPerson" placeholder="请输入联系人" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="电话" prop="phone">
              <el-input v-model="formData.phone" placeholder="请输入电话" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="formData.email" placeholder="请输入邮箱" />
        </el-form-item>
        <el-form-item label="地址" prop="address">
          <el-input v-model="formData.address" placeholder="请输入地址" />
        </el-form-item>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="开户银行" prop="bankName">
              <el-input v-model="formData.bankName" placeholder="请输入开户银行" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="银行账号" prop="bankAccount">
              <el-input v-model="formData.bankAccount" placeholder="请输入银行账号" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="税号" prop="taxNumber">
          <el-input v-model="formData.taxNumber" placeholder="请输入税号" />
        </el-form-item>
        <el-form-item label="付款期" prop="paymentTerms">
          <el-input-number v-model="formData.paymentTerms" :min="0" :max="365" placeholder="请输入付款期" style="width: 100%">
            <template #suffix>天</template>
          </el-input-number>
        </el-form-item>
        <el-form-item label="资质证书" prop="qualification">
          <el-input v-model="formData.qualification" type="textarea" :rows="2" placeholder="请输入资质证书信息" />
        </el-form-item>
        <el-form-item label="备注" prop="remark">
          <el-input v-model="formData.remark" type="textarea" :rows="2" placeholder="请输入备注" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 详情对话框 -->
    <el-dialog v-model="detailDialogVisible" title="供应商详情" width="600px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="供应商编码">{{ detailData?.code }}</el-descriptions-item>
        <el-descriptions-item label="供应商名称">{{ detailData?.name }}</el-descriptions-item>
        <el-descriptions-item label="简称">{{ detailData?.shortName || '-' }}</el-descriptions-item>
        <el-descriptions-item label="供应商类型">{{ getTypeName(detailData?.type) }}</el-descriptions-item>
        <el-descriptions-item label="等级">{{ detailData?.grade || '-' }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ getStatusName(detailData?.status) }}</el-descriptions-item>
        <el-descriptions-item label="联系人">{{ detailData?.contactPerson || '-' }}</el-descriptions-item>
        <el-descriptions-item label="电话">{{ detailData?.phone || '-' }}</el-descriptions-item>
        <el-descriptions-item label="邮箱">{{ detailData?.email || '-' }}</el-descriptions-item>
        <el-descriptions-item label="地址" :span="2">{{ detailData?.address || '-' }}</el-descriptions-item>
        <el-descriptions-item label="开户银行">{{ detailData?.bankName || '-' }}</el-descriptions-item>
        <el-descriptions-item label="银行账号">{{ detailData?.bankAccount || '-' }}</el-descriptions-item>
        <el-descriptions-item label="税号" :span="2">{{ detailData?.taxNumber || '-' }}</el-descriptions-item>
        <el-descriptions-item label="付款期">{{ detailData?.paymentTerms ? detailData.paymentTerms + '天' : '-' }}</el-descriptions-item>
        <el-descriptions-item label="资质证书" :span="2">{{ detailData?.qualification || '-' }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="2">{{ detailData?.remark || '-' }}</el-descriptions-item>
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
  getSupplierList,
  getSupplierDetail,
  createSupplier,
  updateSupplier,
  deleteSupplier,
  type SupplierListItem,
  type SupplierDetail,
  type SupplierQueryParams
} from '@/api/supplier'

const queryParams = reactive<SupplierQueryParams>({
  page: 1,
  pageSize: 10,
  code: '',
  name: '',
  type: '',
  status: ''
})

const loading = ref(false)
const list = ref<SupplierListItem[]>([])
const total = ref(0)

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑供应商' : '新增供应商'))

const formData = reactive({
  code: '',
  name: '',
  shortName: '',
  type: '',
  contactPerson: '',
  phone: '',
  email: '',
  address: '',
  bankName: '',
  bankAccount: '',
  taxNumber: '',
  grade: '',
  status: 'pending',
  qualification: '',
  paymentTerms: 30,
  remark: ''
})

const formRules: FormRules = {
  code: [{ required: true, message: '请输入供应商编码', trigger: 'blur' }],
  name: [{ required: true, message: '请输入供应商名称', trigger: 'blur' }],
  type: [{ required: true, message: '请选择供应商类型', trigger: 'change' }]
}

const detailDialogVisible = ref(false)
const detailData = ref<SupplierDetail | null>(null)

const typeMap: Record<string, string> = {
  paper: '纸张供应商',
  ink: '油墨供应商',
  auxiliary: '辅料供应商',
  comprehensive: '综合供应商'
}

const statusMap: Record<string, string> = {
  qualified: '合格',
  pending: '待审核',
  blacklist: '黑名单'
}

function getTypeName(type?: string) {
  return type ? typeMap[type] || type : '-'
}

function getStatusName(status?: string) {
  return status ? statusMap[status] || status : '-'
}

function getTypeTagType(type: string) {
  const map: Record<string, string> = { paper: '', ink: 'success', auxiliary: 'warning', comprehensive: 'info' }
  return map[type] || ''
}

function getStatusTagType(status: string) {
  const map: Record<string, string> = { qualified: 'success', pending: 'warning', blacklist: 'danger' }
  return map[status] || ''
}

function getGradeTagType(grade: string) {
  const map: Record<string, string> = { A: 'success', B: '', C: 'warning', D: 'danger' }
  return map[grade] || 'info'
}

async function fetchList() {
  loading.value = true
  try {
    const res = await getSupplierList(queryParams)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取列表失败:', error)
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  queryParams.page = 1
  fetchList()
}

function handleReset() {
  queryParams.code = ''
  queryParams.name = ''
  queryParams.type = ''
  queryParams.status = ''
  queryParams.page = 1
  fetchList()
}

function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchList()
}

function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchList()
}

function handleCreate() {
  isEdit.value = false
  editingId.value = null
  dialogVisible.value = true
}

async function handleEdit(row: SupplierListItem) {
  isEdit.value = true
  editingId.value = row.id
  try {
    const res = await getSupplierDetail(row.id)
    const data = res.data
    Object.assign(formData, {
      code: data.code,
      name: data.name,
      shortName: data.shortName || '',
      type: data.type,
      contactPerson: data.contactPerson || '',
      phone: data.phone || '',
      email: data.email || '',
      address: data.address || '',
      bankName: data.bankName || '',
      bankAccount: data.bankAccount || '',
      taxNumber: data.taxNumber || '',
      grade: data.grade || '',
      status: data.status,
      qualification: data.qualification || '',
      paymentTerms: data.paymentTerms || 30,
      remark: data.remark || ''
    })
    dialogVisible.value = true
  } catch (error) {
    console.error('获取详情失败:', error)
  }
}

async function handleView(row: SupplierListItem) {
  try {
    const res = await getSupplierDetail(row.id)
    detailData.value = res.data
    detailDialogVisible.value = true
  } catch (error) {
    console.error('获取详情失败:', error)
  }
}

function handleDialogClosed() {
  formRef.value?.resetFields()
  Object.assign(formData, {
    code: '', name: '', shortName: '', type: '', contactPerson: '', phone: '', email: '',
    address: '', bankName: '', bankAccount: '', taxNumber: '', grade: '', status: 'pending',
    qualification: '', paymentTerms: 30, remark: ''
  })
  editingId.value = null
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    submitLoading.value = true
    try {
      const data = {
        code: formData.code,
        name: formData.name,
        shortName: formData.shortName || undefined,
        type: formData.type,
        contactPerson: formData.contactPerson || undefined,
        phone: formData.phone || undefined,
        email: formData.email || undefined,
        address: formData.address || undefined,
        bankName: formData.bankName || undefined,
        bankAccount: formData.bankAccount || undefined,
        taxNumber: formData.taxNumber || undefined,
        grade: formData.grade || undefined,
        status: formData.status || undefined,
        qualification: formData.qualification || undefined,
        paymentTerms: formData.paymentTerms || undefined,
        remark: formData.remark || undefined
      }
      if (isEdit.value && editingId.value) {
        await updateSupplier(editingId.value, data)
        ElMessage.success('更新成功')
      } else {
        await createSupplier(data)
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchList()
    } catch (error) {
      console.error('提交失败:', error)
    } finally {
      submitLoading.value = false
    }
  })
}

async function handleDelete(row: SupplierListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除供应商 "${row.name}" 吗？`, '警告', { type: 'warning' })
    await deleteSupplier(row.id)
    ElMessage.success('删除成功')
    fetchList()
  } catch (error: any) {
    if (error !== 'cancel') console.error('删除失败:', error)
  }
}

fetchList()
</script>

<style scoped>
.page-container { height: 100%; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.search-form { margin-bottom: 16px; }
.pagination-container { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>

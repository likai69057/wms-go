<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>工序管理</span>
          <el-button type="primary" icon="Plus" @click="handleCreate">新增工序</el-button>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="工序编码">
          <el-input v-model="queryParams.code" placeholder="请输入编码" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="工序名称">
          <el-input v-model="queryParams.name" placeholder="请输入名称" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="工序类型">
          <el-select v-model="queryParams.processType" placeholder="请选择" clearable>
            <el-option label="印刷" value="printing" />
            <el-option label="印后加工" value="post_press" />
            <el-option label="装订" value="binding" />
            <el-option label="包装" value="packaging" />
            <el-option label="质检" value="inspection" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="请选择" clearable>
            <el-option label="启用" value="active" />
            <el-option label="停用" value="inactive" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 列表 -->
      <el-table v-loading="loading" :data="list" border stripe>
        <el-table-column prop="code" label="工序编码" width="120" />
        <el-table-column prop="name" label="工序名称" min-width="120" />
        <el-table-column prop="processType" label="工序类型" width="100">
          <template #default="{ row }">
            <el-tag :type="getTypeTagType(row.processType)">{{ getTypeName(row.processType) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="standardTime" label="标准工时(分)" width="120" />
        <el-table-column prop="standardCost" label="标准成本(元)" width="120" />
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'">{{ row.status === 'active' ? '启用' : '停用' }}</el-tag>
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
            <el-form-item label="工序编码" prop="code">
              <el-input v-model="formData.code" placeholder="请输入编码" :disabled="isEdit" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="工序名称" prop="name">
              <el-input v-model="formData.name" placeholder="请输入名称" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="工序类型" prop="processType">
              <el-select v-model="formData.processType" placeholder="请选择" style="width: 100%">
                <el-option label="印刷" value="printing" />
                <el-option label="印后加工" value="post_press" />
                <el-option label="装订" value="binding" />
                <el-option label="包装" value="packaging" />
                <el-option label="质检" value="inspection" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态" prop="status">
              <el-select v-model="formData.status" placeholder="请选择" style="width: 100%">
                <el-option label="启用" value="active" />
                <el-option label="停用" value="inactive" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="工序描述" prop="description">
          <el-input v-model="formData.description" type="textarea" :rows="2" placeholder="请输入描述" />
        </el-form-item>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="标准工时" prop="standardTime">
              <el-input-number v-model="formData.standardTime" :min="0" :precision="1" style="width: 100%" />
              <span class="unit-text">分钟</span>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="标准成本" prop="standardCost">
              <el-input-number v-model="formData.standardCost" :min="0" :precision="2" style="width: 100%" />
              <span class="unit-text">元</span>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="准备时间" prop="setupTime">
              <el-input-number v-model="formData.setupTime" :min="0" :precision="1" style="width: 100%" />
              <span class="unit-text">分钟</span>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="需质检" prop="qualityCheckRequired">
              <el-switch v-model="formData.qualityCheckRequired" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="最小批量" prop="minBatchSize">
              <el-input-number v-model="formData.minBatchSize" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="最大批量" prop="maxBatchSize">
              <el-input-number v-model="formData.maxBatchSize" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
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
    <el-dialog v-model="detailDialogVisible" title="工序详情" width="600px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="工序编码">{{ detailData?.code }}</el-descriptions-item>
        <el-descriptions-item label="工序名称">{{ detailData?.name }}</el-descriptions-item>
        <el-descriptions-item label="工序类型">{{ getTypeName(detailData?.processType) }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ detailData?.status === 'active' ? '启用' : '停用' }}</el-descriptions-item>
        <el-descriptions-item label="工序描述" :span="2">{{ detailData?.description || '-' }}</el-descriptions-item>
        <el-descriptions-item label="标准工时">{{ detailData?.standardTime ? detailData.standardTime + ' 分钟' : '-' }}</el-descriptions-item>
        <el-descriptions-item label="标准成本">{{ detailData?.standardCost ? '¥' + detailData.standardCost : '-' }}</el-descriptions-item>
        <el-descriptions-item label="准备时间">{{ detailData?.setupTime ? detailData.setupTime + ' 分钟' : '-' }}</el-descriptions-item>
        <el-descriptions-item label="需质检">{{ detailData?.qualityCheckRequired ? '是' : '否' }}</el-descriptions-item>
        <el-descriptions-item label="最小批量">{{ detailData?.minBatchSize || '-' }}</el-descriptions-item>
        <el-descriptions-item label="最大批量">{{ detailData?.maxBatchSize || '-' }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="2">{{ detailData?.remark || '-' }}</el-descriptions-item>
        <el-descriptions-item label="创建人">{{ detailData?.createdBy }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ detailData?.createdAt }}</el-descriptions-item>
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
  getProcessList, getProcessDetail, createProcess, updateProcess, deleteProcess,
  type ProcessListItem, type ProcessDetail, type ProcessQueryParams
} from '@/api/process'

const queryParams = reactive<ProcessQueryParams>({ page: 1, pageSize: 10, code: '', name: '', processType: '', status: '' })
const loading = ref(false)
const list = ref<ProcessListItem[]>([])
const total = ref(0)

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑工序' : '新增工序'))

const formData = reactive({
  code: '', name: '', processType: '', description: '', standardTime: undefined as number | undefined,
  standardCost: undefined as number | undefined, setupTime: undefined as number | undefined,
  minBatchSize: undefined as number | undefined, maxBatchSize: undefined as number | undefined,
  qualityCheckRequired: false, status: 'active', remark: ''
})

const formRules: FormRules = {
  code: [{ required: true, message: '请输入工序编码', trigger: 'blur' }],
  name: [{ required: true, message: '请输入工序名称', trigger: 'blur' }],
  processType: [{ required: true, message: '请选择工序类型', trigger: 'change' }]
}

const detailDialogVisible = ref(false)
const detailData = ref<ProcessDetail | null>(null)

const typeMap: Record<string, string> = { printing: '印刷', post_press: '印后加工', binding: '装订', packaging: '包装', inspection: '质检' }
function getTypeName(type?: string) { return type ? typeMap[type] || type : '-' }
function getTypeTagType(type: string) { return { printing: '', post_press: 'success', binding: 'warning', packaging: 'info', inspection: 'danger' }[type] || '' }

async function fetchList() {
  loading.value = true
  try { const res = await getProcessList(queryParams); list.value = res.data.list || []; total.value = res.data.total || 0 }
  catch (error) { console.error('获取列表失败:', error) }
  finally { loading.value = false }
}

function handleSearch() { queryParams.page = 1; fetchList() }
function handleReset() { Object.assign(queryParams, { code: '', name: '', processType: '', status: '', page: 1 }); fetchList() }
function handleSizeChange(size: number) { queryParams.pageSize = size; queryParams.page = 1; fetchList() }
function handleCurrentChange(page: number) { queryParams.page = page; fetchList() }

function handleCreate() { isEdit.value = false; editingId.value = null; dialogVisible.value = true }

async function handleEdit(row: ProcessListItem) {
  isEdit.value = true; editingId.value = row.id
  try {
    const res = await getProcessDetail(row.id)
    const d = res.data
    Object.assign(formData, {
      code: d.code, name: d.name, processType: d.processType, description: d.description || '',
      standardTime: d.standardTime, standardCost: d.standardCost, setupTime: d.setupTime,
      minBatchSize: d.minBatchSize, maxBatchSize: d.maxBatchSize, qualityCheckRequired: d.qualityCheckRequired,
      status: d.status, remark: d.remark || ''
    })
    dialogVisible.value = true
  } catch (error) { console.error('获取详情失败:', error) }
}

async function handleView(row: ProcessListItem) {
  try { const res = await getProcessDetail(row.id); detailData.value = res.data; detailDialogVisible.value = true }
  catch (error) { console.error('获取详情失败:', error) }
}

function handleDialogClosed() {
  formRef.value?.resetFields()
  Object.assign(formData, { code: '', name: '', processType: '', description: '', standardTime: undefined,
    standardCost: undefined, setupTime: undefined, minBatchSize: undefined, maxBatchSize: undefined,
    qualityCheckRequired: false, status: 'active', remark: '' })
  editingId.value = null
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    submitLoading.value = true
    try {
      if (isEdit.value && editingId.value) { await updateProcess(editingId.value, formData); ElMessage.success('更新成功') }
      else { await createProcess(formData); ElMessage.success('创建成功') }
      dialogVisible.value = false; fetchList()
    } catch (error) { console.error('提交失败:', error) }
    finally { submitLoading.value = false }
  })
}

async function handleDelete(row: ProcessListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除工序 "${row.name}" 吗？`, '警告', { type: 'warning' })
    await deleteProcess(row.id); ElMessage.success('删除成功'); fetchList()
  } catch (error: any) { if (error !== 'cancel') console.error('删除失败:', error) }
}

fetchList()
</script>

<style scoped>
.page-container { height: 100%; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.search-form { margin-bottom: 16px; }
.pagination-container { display: flex; justify-content: flex-end; margin-top: 16px; }
.unit-text { margin-left: 8px; color: #909399; }
</style>

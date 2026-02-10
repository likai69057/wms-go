<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>设备管理</span>
          <el-button type="primary" icon="Plus" @click="handleCreate">新增设备</el-button>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="设备编码">
          <el-input v-model="queryParams.code" placeholder="请输入编码" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="设备名称">
          <el-input v-model="queryParams.name" placeholder="请输入名称" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="设备类型">
          <el-select v-model="queryParams.equipmentType" placeholder="请选择" clearable>
            <el-option label="印刷机" value="printing_machine" />
            <el-option label="模切机" value="die_cutting" />
            <el-option label="覆膜机" value="laminating" />
            <el-option label="烫金机" value="foil_stamping" />
            <el-option label="装订机" value="binding" />
            <el-option label="其他" value="other" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="请选择" clearable>
            <el-option label="正常" value="normal" />
            <el-option label="维护中" value="maintenance" />
            <el-option label="停用" value="disabled" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 列表 -->
      <el-table v-loading="loading" :data="list" border stripe>
        <el-table-column prop="code" label="设备编码" width="120" />
        <el-table-column prop="name" label="设备名称" min-width="150" />
        <el-table-column prop="equipmentType" label="设备类型" width="100">
          <template #default="{ row }">{{ getTypeName(row.equipmentType) }}</template>
        </el-table-column>
        <el-table-column prop="model" label="型号" width="120" />
        <el-table-column prop="dailyCapacity" label="日产能" width="100" />
        <el-table-column prop="maxColors" label="最大色数" width="90" />
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="getStatusTagType(row.status)">{{ getStatusName(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="location" label="位置" width="120" />
        <el-table-column prop="createdAt" label="创建时间" width="160" />
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link icon="View" @click="handleView(row)">详情</el-button>
            <el-button type="primary" link icon="Edit" @click="handleEdit(row)">编辑</el-button>
            <el-button type="warning" link icon="Tools" @click="handleMaintenance(row)">维护</el-button>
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
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="700px" :close-on-click-modal="false" @closed="handleDialogClosed">
      <el-form ref="formRef" :model="formData" :rules="formRules" label-width="100px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="设备编码" prop="code">
              <el-input v-model="formData.code" placeholder="请输入编码" :disabled="isEdit" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="设备名称" prop="name">
              <el-input v-model="formData.name" placeholder="请输入名称" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="设备类型" prop="equipmentType">
              <el-select v-model="formData.equipmentType" placeholder="请选择" style="width: 100%">
                <el-option label="印刷机" value="printing_machine" />
                <el-option label="模切机" value="die_cutting" />
                <el-option label="覆膜机" value="laminating" />
                <el-option label="烫金机" value="foil_stamping" />
                <el-option label="装订机" value="binding" />
                <el-option label="其他" value="other" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="型号" prop="model">
              <el-input v-model="formData.model" placeholder="请输入型号" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="日产能" prop="dailyCapacity">
              <el-input-number v-model="formData.dailyCapacity" :min="0" :precision="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="最大色数" prop="maxColors">
              <el-input-number v-model="formData.maxColors" :min="0" :max="12" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="状态" prop="status">
              <el-select v-model="formData.status" placeholder="请选择" style="width: 100%">
                <el-option label="正常" value="normal" />
                <el-option label="维护中" value="maintenance" />
                <el-option label="停用" value="disabled" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="最大宽度" prop="maxWidth">
              <el-input-number v-model="formData.maxWidth" :min="0" :precision="0" style="width: 100%" />
              <span class="unit-text">mm</span>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="最大长度" prop="maxLength">
              <el-input-number v-model="formData.maxLength" :min="0" :precision="0" style="width: 100%" />
              <span class="unit-text">mm</span>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="位置" prop="location">
          <el-input v-model="formData.location" placeholder="请输入设备位置" />
        </el-form-item>
        <el-divider content-position="left">资产信息</el-divider>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="购买日期" prop="purchaseDate">
              <el-date-picker v-model="formData.purchaseDate" type="date" placeholder="选择日期" value-format="YYYY-MM-DD" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="购买价格" prop="purchasePrice">
              <el-input-number v-model="formData.purchasePrice" :min="0" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="折旧年限" prop="depreciationYears">
              <el-input-number v-model="formData.depreciationYears" :min="0" :max="50" style="width: 100%" />
              <span class="unit-text">年</span>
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
    <el-dialog v-model="detailDialogVisible" title="设备详情" width="700px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="设备编码">{{ detailData?.code }}</el-descriptions-item>
        <el-descriptions-item label="设备名称">{{ detailData?.name }}</el-descriptions-item>
        <el-descriptions-item label="设备类型">{{ getTypeName(detailData?.equipmentType) }}</el-descriptions-item>
        <el-descriptions-item label="型号">{{ detailData?.model || '-' }}</el-descriptions-item>
        <el-descriptions-item label="日产能">{{ detailData?.dailyCapacity || '-' }}</el-descriptions-item>
        <el-descriptions-item label="最大色数">{{ detailData?.maxColors || '-' }}</el-descriptions-item>
        <el-descriptions-item label="最大尺寸">{{ detailData?.maxWidth && detailData?.maxLength ? detailData.maxWidth + '×' + detailData.maxLength + ' mm' : '-' }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ getStatusName(detailData?.status) }}</el-descriptions-item>
        <el-descriptions-item label="位置">{{ detailData?.location || '-' }}</el-descriptions-item>
        <el-descriptions-item label="购买日期">{{ detailData?.purchaseDate || '-' }}</el-descriptions-item>
        <el-descriptions-item label="购买价格">{{ detailData?.purchasePrice ? '¥' + detailData.purchasePrice : '-' }}</el-descriptions-item>
        <el-descriptions-item label="折旧年限">{{ detailData?.depreciationYears ? detailData.depreciationYears + ' 年' : '-' }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="2">{{ detailData?.remark || '-' }}</el-descriptions-item>
        <el-descriptions-item label="创建人">{{ detailData?.createdBy }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ detailData?.createdAt }}</el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 维护记录对话框 -->
    <el-dialog v-model="maintenanceDialogVisible" title="设备维护记录" width="800px">
      <div class="maintenance-header">
        <span>设备：{{ currentEquipment?.name }}</span>
        <el-button type="primary" size="small" icon="Plus" @click="showAddMaintenance">添加维护记录</el-button>
      </div>
      <el-table :data="maintenanceRecords" border stripe max-height="400">
        <el-table-column prop="maintenanceDate" label="维护日期" width="120" />
        <el-table-column prop="maintenanceType" label="维护类型" width="100">
          <template #default="{ row }">{{ getMaintenanceTypeName(row.maintenanceType) }}</template>
        </el-table-column>
        <el-table-column prop="description" label="维护内容" min-width="150" />
        <el-table-column prop="cost" label="费用" width="100">
          <template #default="{ row }">{{ row.cost ? '¥' + row.cost : '-' }}</template>
        </el-table-column>
        <el-table-column prop="performedBy" label="执行人" width="100" />
        <el-table-column prop="nextMaintenanceDate" label="下次维护" width="120" />
      </el-table>

      <!-- 添加维护记录表单 -->
      <el-divider v-if="showMaintenanceForm" />
      <el-form v-if="showMaintenanceForm" ref="maintenanceFormRef" :model="maintenanceFormData" :rules="maintenanceFormRules" label-width="100px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="维护类型" prop="maintenanceType">
              <el-select v-model="maintenanceFormData.maintenanceType" placeholder="请选择" style="width: 100%">
                <el-option label="日常保养" value="routine" />
                <el-option label="故障维修" value="repair" />
                <el-option label="大修" value="overhaul" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="维护日期" prop="maintenanceDate">
              <el-date-picker v-model="maintenanceFormData.maintenanceDate" type="date" placeholder="选择日期" value-format="YYYY-MM-DD" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="维护内容" prop="description">
          <el-input v-model="maintenanceFormData.description" type="textarea" :rows="2" placeholder="请输入维护内容" />
        </el-form-item>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="费用" prop="cost">
              <el-input-number v-model="maintenanceFormData.cost" :min="0" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="执行人" prop="performedBy">
              <el-input v-model="maintenanceFormData.performedBy" placeholder="请输入执行人" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="下次维护" prop="nextMaintenanceDate">
              <el-date-picker v-model="maintenanceFormData.nextMaintenanceDate" type="date" placeholder="选择日期" value-format="YYYY-MM-DD" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item>
          <el-button type="primary" @click="handleAddMaintenance">保存</el-button>
          <el-button @click="showMaintenanceForm = false">取消</el-button>
        </el-form-item>
      </el-form>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  getEquipmentList, getEquipmentDetail, createEquipment, updateEquipment, deleteEquipment,
  getMaintenanceRecords, createMaintenanceRecord,
  type EquipmentListItem, type EquipmentDetail, type EquipmentQueryParams, type MaintenanceRecord
} from '@/api/equipment'

const queryParams = reactive<EquipmentQueryParams>({ page: 1, pageSize: 10, code: '', name: '', equipmentType: '', status: '' })
const loading = ref(false)
const list = ref<EquipmentListItem[]>([])
const total = ref(0)

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑设备' : '新增设备'))

const formData = reactive({
  code: '', name: '', equipmentType: '', model: '', dailyCapacity: undefined as number | undefined,
  maxWidth: undefined as number | undefined, maxLength: undefined as number | undefined, maxColors: undefined as number | undefined,
  status: 'normal', location: '', purchaseDate: '', purchasePrice: undefined as number | undefined,
  depreciationYears: undefined as number | undefined, remark: ''
})

const formRules: FormRules = {
  code: [{ required: true, message: '请输入设备编码', trigger: 'blur' }],
  name: [{ required: true, message: '请输入设备名称', trigger: 'blur' }],
  equipmentType: [{ required: true, message: '请选择设备类型', trigger: 'change' }]
}

const detailDialogVisible = ref(false)
const detailData = ref<EquipmentDetail | null>(null)

const maintenanceDialogVisible = ref(false)
const currentEquipment = ref<EquipmentListItem | null>(null)
const maintenanceRecords = ref<MaintenanceRecord[]>([])
const showMaintenanceForm = ref(false)
const maintenanceFormRef = ref<FormInstance>()
const maintenanceFormData = reactive({
  maintenanceType: '', maintenanceDate: '', description: '', cost: undefined as number | undefined,
  performedBy: '', nextMaintenanceDate: '', remark: ''
})
const maintenanceFormRules: FormRules = {
  maintenanceType: [{ required: true, message: '请选择维护类型', trigger: 'change' }],
  maintenanceDate: [{ required: true, message: '请选择维护日期', trigger: 'change' }]
}

const typeMap: Record<string, string> = { printing_machine: '印刷机', die_cutting: '模切机', laminating: '覆膜机', foil_stamping: '烫金机', binding: '装订机', other: '其他' }
const statusMap: Record<string, string> = { normal: '正常', maintenance: '维护中', disabled: '停用' }
const maintenanceTypeMap: Record<string, string> = { routine: '日常保养', repair: '故障维修', overhaul: '大修' }

function getTypeName(type?: string) { return type ? typeMap[type] || type : '-' }
function getStatusName(status?: string) { return status ? statusMap[status] || status : '-' }
function getStatusTagType(status: string) { return { normal: 'success', maintenance: 'warning', disabled: 'info' }[status] || '' }
function getMaintenanceTypeName(type: string) { return maintenanceTypeMap[type] || type }

async function fetchList() {
  loading.value = true
  try { const res = await getEquipmentList(queryParams); list.value = res.data.list || []; total.value = res.data.total || 0 }
  catch (error) { console.error('获取列表失败:', error) }
  finally { loading.value = false }
}

function handleSearch() { queryParams.page = 1; fetchList() }
function handleReset() { Object.assign(queryParams, { code: '', name: '', equipmentType: '', status: '', page: 1 }); fetchList() }
function handleSizeChange(size: number) { queryParams.pageSize = size; queryParams.page = 1; fetchList() }
function handleCurrentChange(page: number) { queryParams.page = page; fetchList() }

function handleCreate() { isEdit.value = false; editingId.value = null; dialogVisible.value = true }

async function handleEdit(row: EquipmentListItem) {
  isEdit.value = true; editingId.value = row.id
  try {
    const res = await getEquipmentDetail(row.id)
    const d = res.data
    Object.assign(formData, {
      code: d.code, name: d.name, equipmentType: d.equipmentType, model: d.model || '',
      dailyCapacity: d.dailyCapacity, maxWidth: d.maxWidth, maxLength: d.maxLength, maxColors: d.maxColors,
      status: d.status, location: d.location || '', purchaseDate: d.purchaseDate || '',
      purchasePrice: d.purchasePrice, depreciationYears: d.depreciationYears, remark: d.remark || ''
    })
    dialogVisible.value = true
  } catch (error) { console.error('获取详情失败:', error) }
}

async function handleView(row: EquipmentListItem) {
  try { const res = await getEquipmentDetail(row.id); detailData.value = res.data; detailDialogVisible.value = true }
  catch (error) { console.error('获取详情失败:', error) }
}

function handleDialogClosed() {
  formRef.value?.resetFields()
  Object.assign(formData, { code: '', name: '', equipmentType: '', model: '', dailyCapacity: undefined,
    maxWidth: undefined, maxLength: undefined, maxColors: undefined, status: 'normal', location: '',
    purchaseDate: '', purchasePrice: undefined, depreciationYears: undefined, remark: '' })
  editingId.value = null
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    submitLoading.value = true
    try {
      if (isEdit.value && editingId.value) { await updateEquipment(editingId.value, formData); ElMessage.success('更新成功') }
      else { await createEquipment(formData); ElMessage.success('创建成功') }
      dialogVisible.value = false; fetchList()
    } catch (error) { console.error('提交失败:', error) }
    finally { submitLoading.value = false }
  })
}

async function handleDelete(row: EquipmentListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除设备 "${row.name}" 吗？`, '警告', { type: 'warning' })
    await deleteEquipment(row.id); ElMessage.success('删除成功'); fetchList()
  } catch (error: any) { if (error !== 'cancel') console.error('删除失败:', error) }
}

async function handleMaintenance(row: EquipmentListItem) {
  currentEquipment.value = row
  showMaintenanceForm.value = false
  try {
    const res = await getMaintenanceRecords(row.id)
    maintenanceRecords.value = res.data || []
    maintenanceDialogVisible.value = true
  } catch (error) { console.error('获取维护记录失败:', error) }
}

function showAddMaintenance() { showMaintenanceForm.value = true }

async function handleAddMaintenance() {
  if (!maintenanceFormRef.value || !currentEquipment.value) return
  await maintenanceFormRef.value.validate(async (valid) => {
    if (!valid) return
    try {
      await createMaintenanceRecord(currentEquipment.value!.id, maintenanceFormData)
      ElMessage.success('添加成功')
      const res = await getMaintenanceRecords(currentEquipment.value!.id)
      maintenanceRecords.value = res.data || []
      showMaintenanceForm.value = false
      Object.assign(maintenanceFormData, { maintenanceType: '', maintenanceDate: '', description: '', cost: undefined, performedBy: '', nextMaintenanceDate: '', remark: '' })
    } catch (error) { console.error('添加失败:', error) }
  })
}

fetchList()
</script>

<style scoped>
.page-container { height: 100%; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.search-form { margin-bottom: 16px; }
.pagination-container { display: flex; justify-content: flex-end; margin-top: 16px; }
.unit-text { margin-left: 8px; color: #909399; }
.maintenance-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
</style>

<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>计量单位管理</span>
          <div>
            <el-button type="primary" icon="Plus" @click="handleCreate">新增单位</el-button>
            <el-button icon="Connection" @click="conversionDialogVisible = true">单位换算</el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="单位编码">
          <el-input v-model="queryParams.code" placeholder="请输入编码" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="单位名称">
          <el-input v-model="queryParams.name" placeholder="请输入名称" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="单位类型">
          <el-select v-model="queryParams.unitType" placeholder="请选择" clearable>
            <el-option label="重量" value="weight" />
            <el-option label="长度" value="length" />
            <el-option label="面积" value="area" />
            <el-option label="数量" value="quantity" />
            <el-option label="体积" value="volume" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 列表 -->
      <el-table v-loading="loading" :data="list" border stripe>
        <el-table-column prop="code" label="单位编码" width="120" />
        <el-table-column prop="name" label="单位名称" width="120" />
        <el-table-column prop="unitType" label="单位类型" width="100">
          <template #default="{ row }">{{ getTypeName(row.unitType) }}</template>
        </el-table-column>
        <el-table-column prop="isBase" label="基本单位" width="100">
          <template #default="{ row }">
            <el-tag :type="row.isBase ? 'success' : 'info'">{{ row.isBase ? '是' : '否' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="160" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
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
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="500px" :close-on-click-modal="false" @closed="handleDialogClosed">
      <el-form ref="formRef" :model="formData" :rules="formRules" label-width="100px">
        <el-form-item label="单位编码" prop="code">
          <el-input v-model="formData.code" placeholder="请输入编码" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="单位名称" prop="name">
          <el-input v-model="formData.name" placeholder="请输入名称" />
        </el-form-item>
        <el-form-item label="单位类型" prop="unitType">
          <el-select v-model="formData.unitType" placeholder="请选择" style="width: 100%">
            <el-option label="重量" value="weight" />
            <el-option label="长度" value="length" />
            <el-option label="面积" value="area" />
            <el-option label="数量" value="quantity" />
            <el-option label="体积" value="volume" />
          </el-select>
        </el-form-item>
        <el-form-item label="基本单位" prop="isBase">
          <el-switch v-model="formData.isBase" />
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

    <!-- 单位换算对话框 -->
    <el-dialog v-model="conversionDialogVisible" title="单位换算" width="700px">
      <el-tabs v-model="conversionTab">
        <el-tab-pane label="换算列表" name="list">
          <el-table :data="conversions" border stripe max-height="400">
            <el-table-column prop="fromUnitName" label="源单位" width="120" />
            <el-table-column label="换算率" width="150">
              <template #default="{ row }">1 {{ row.fromUnitName }} = {{ row.conversionRate }} {{ row.toUnitName }}</template>
            </el-table-column>
            <el-table-column prop="toUnitName" label="目标单位" width="120" />
          </el-table>
        </el-tab-pane>
        <el-tab-pane label="新增换算" name="add">
          <el-form ref="convFormRef" :model="convFormData" :rules="convFormRules" label-width="100px">
            <el-form-item label="源单位" prop="fromUnitId">
              <el-select v-model="convFormData.fromUnitId" placeholder="请选择" style="width: 100%">
                <el-option v-for="u in list" :key="u.id" :label="u.name" :value="u.id" />
              </el-select>
            </el-form-item>
            <el-form-item label="目标单位" prop="toUnitId">
              <el-select v-model="convFormData.toUnitId" placeholder="请选择" style="width: 100%">
                <el-option v-for="u in list" :key="u.id" :label="u.name" :value="u.id" />
              </el-select>
            </el-form-item>
            <el-form-item label="换算率" prop="conversionRate">
              <el-input-number v-model="convFormData.conversionRate" :min="0.000001" :precision="6" style="width: 100%" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="handleAddConversion">添加换算</el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
        <el-tab-pane label="换算计算" name="calc">
          <el-form label-width="100px">
            <el-form-item label="源单位">
              <el-select v-model="calcData.fromUnitId" placeholder="请选择" style="width: 100%">
                <el-option v-for="u in list" :key="u.id" :label="u.name" :value="u.id" />
              </el-select>
            </el-form-item>
            <el-form-item label="数值">
              <el-input-number v-model="calcData.value" :min="0" :precision="4" style="width: 100%" />
            </el-form-item>
            <el-form-item label="目标单位">
              <el-select v-model="calcData.toUnitId" placeholder="请选择" style="width: 100%">
                <el-option v-for="u in list" :key="u.id" :label="u.name" :value="u.id" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="handleCalc">计算</el-button>
            </el-form-item>
            <el-form-item label="结果" v-if="calcResult !== null">
              <el-input :model-value="calcResult.toFixed(4)" disabled />
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  getUnitList, getUnitDetail, createUnit, updateUnit, deleteUnit,
  getUnitConversions, createUnitConversion, convertUnit,
  type UnitListItem, type UnitQueryParams, type UnitConversion
} from '@/api/unit'

const queryParams = reactive<UnitQueryParams>({ page: 1, pageSize: 10, code: '', name: '', unitType: '' })
const loading = ref(false)
const list = ref<UnitListItem[]>([])
const total = ref(0)

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑单位' : '新增单位'))

const formData = reactive({ code: '', name: '', unitType: '', isBase: false, remark: '' })
const formRules: FormRules = {
  code: [{ required: true, message: '请输入单位编码', trigger: 'blur' }],
  name: [{ required: true, message: '请输入单位名称', trigger: 'blur' }],
  unitType: [{ required: true, message: '请选择单位类型', trigger: 'change' }]
}

const conversionDialogVisible = ref(false)
const conversionTab = ref('list')
const conversions = ref<UnitConversion[]>([])
const convFormRef = ref<FormInstance>()
const convFormData = reactive({ fromUnitId: undefined as number | undefined, toUnitId: undefined as number | undefined, conversionRate: 1 })
const convFormRules: FormRules = {
  fromUnitId: [{ required: true, message: '请选择源单位', trigger: 'change' }],
  toUnitId: [{ required: true, message: '请选择目标单位', trigger: 'change' }],
  conversionRate: [{ required: true, message: '请输入换算率', trigger: 'blur' }]
}
const calcData = reactive({ fromUnitId: undefined as number | undefined, toUnitId: undefined as number | undefined, value: 1 })
const calcResult = ref<number | null>(null)

const typeMap: Record<string, string> = { weight: '重量', length: '长度', area: '面积', quantity: '数量', volume: '体积' }
function getTypeName(type: string) { return typeMap[type] || type }

async function fetchList() {
  loading.value = true
  try { const res = await getUnitList(queryParams); list.value = res.data.list || []; total.value = res.data.total || 0 }
  catch (error) { console.error('获取列表失败:', error) }
  finally { loading.value = false }
}

async function fetchConversions() {
  try { const res = await getUnitConversions(); conversions.value = res.data || [] }
  catch (error) { console.error('获取换算列表失败:', error) }
}

function handleSearch() { queryParams.page = 1; fetchList() }
function handleReset() { Object.assign(queryParams, { code: '', name: '', unitType: '', page: 1 }); fetchList() }
function handleSizeChange(size: number) { queryParams.pageSize = size; queryParams.page = 1; fetchList() }
function handleCurrentChange(page: number) { queryParams.page = page; fetchList() }

function handleCreate() { isEdit.value = false; editingId.value = null; dialogVisible.value = true }

async function handleEdit(row: UnitListItem) {
  isEdit.value = true; editingId.value = row.id
  try {
    const res = await getUnitDetail(row.id)
    Object.assign(formData, { code: res.data.code, name: res.data.name, unitType: res.data.unitType, isBase: res.data.isBase, remark: res.data.remark || '' })
    dialogVisible.value = true
  } catch (error) { console.error('获取详情失败:', error) }
}

function handleDialogClosed() {
  formRef.value?.resetFields()
  Object.assign(formData, { code: '', name: '', unitType: '', isBase: false, remark: '' })
  editingId.value = null
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    submitLoading.value = true
    try {
      if (isEdit.value && editingId.value) { await updateUnit(editingId.value, formData); ElMessage.success('更新成功') }
      else { await createUnit(formData); ElMessage.success('创建成功') }
      dialogVisible.value = false; fetchList()
    } catch (error) { console.error('提交失败:', error) }
    finally { submitLoading.value = false }
  })
}

async function handleDelete(row: UnitListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除单位 "${row.name}" 吗？`, '警告', { type: 'warning' })
    await deleteUnit(row.id); ElMessage.success('删除成功'); fetchList()
  } catch (error: any) { if (error !== 'cancel') console.error('删除失败:', error) }
}

async function handleAddConversion() {
  if (!convFormRef.value) return
  await convFormRef.value.validate(async (valid) => {
    if (!valid) return
    try {
      await createUnitConversion(convFormData as any)
      ElMessage.success('添加成功'); fetchConversions()
      convFormData.fromUnitId = undefined; convFormData.toUnitId = undefined; convFormData.conversionRate = 1
    } catch (error) { console.error('添加失败:', error) }
  })
}

async function handleCalc() {
  if (!calcData.fromUnitId || !calcData.toUnitId) { ElMessage.warning('请选择单位'); return }
  try {
    const res = await convertUnit({ fromUnitId: calcData.fromUnitId, toUnitId: calcData.toUnitId, value: calcData.value })
    calcResult.value = res.data.result
  } catch (error) { console.error('换算失败:', error) }
}

onMounted(() => { fetchList(); fetchConversions() })
</script>

<style scoped>
.page-container { height: 100%; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.search-form { margin-bottom: 16px; }
.pagination-container { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>

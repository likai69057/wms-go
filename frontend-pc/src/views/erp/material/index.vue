<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>物料管理</span>
          <el-button type="primary" icon="Plus" @click="handleCreate">新增物料</el-button>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="物料编码">
          <el-input v-model="queryParams.code" placeholder="请输入编码" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="物料名称">
          <el-input v-model="queryParams.name" placeholder="请输入名称" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="物料分类" style="width: 320px">
          <MaterialCategorySelector
            v-model="queryParams.categoryId"
            :enabled-only="false"
            placeholder="请选择分类"
            clearable
          />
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
        <el-table-column prop="code" label="物料编码" min-width="120" />
        <el-table-column prop="name" label="物料名称" min-width="150" />
        <el-table-column prop="categoryName" label="分类" width="120" />
        <el-table-column prop="categoryType" label="类型" width="80">
          <template #default="{ row }">
            <el-tag v-if="row.categoryType" :type="getTypeTagType(row.categoryType)">
              {{ getCategoryTypeName(row.categoryType) }}
            </el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column prop="specification" label="规格" min-width="120" />
        <el-table-column prop="baseUnit" label="基本单位" width="80" />
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'">
              {{ row.status === 'active' ? '启用' : '停用' }}
            </el-tag>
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
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="700px" :close-on-click-modal="false" @closed="handleDialogClosed">
      <el-form ref="formRef" :model="formData" :rules="formRules" label-width="100px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="物料编码" prop="code">
              <el-input v-model="formData.code" placeholder="请输入编码" :disabled="isEdit" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="物料名称" prop="name">
              <el-input v-model="formData.name" placeholder="请输入名称" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="物料分类" prop="categoryId">
              <MaterialCategorySelector
                v-model="formData.categoryId"
                :enabled-only="true"
                placeholder="请选择物料分类"
                filterable
                @change="handleCategoryChange"
              />
              <div v-if="categoryInvalid" class="invalid-tip">该分类不存在，请从下拉列表中选择</div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="基本单位" prop="baseUnit">
              <el-select
                v-model="formData.baseUnit"
                filterable
                allow-create
                default-first-option
                placeholder="请选择或输入单位"
                style="width: 100%"
                :class="{ 'is-invalid': baseUnitInvalid }"
              >
                <el-option
                  v-for="unit in unitOptions"
                  :key="unit.id"
                  :label="unit.name"
                  :value="unit.name"
                />
              </el-select>
              <div v-if="baseUnitInvalid" class="invalid-tip">该单位不存在，请从下拉列表中选择</div>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="规格" prop="specification">
              <el-input v-model="formData.specification" placeholder="请输入规格" />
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

        <!-- 纸张特有字段 -->
        <template v-if="selectedCategoryType === 'paper'">
          <el-divider content-position="left">纸张属性</el-divider>
          <!-- 纸质选择器 -->
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="纸质" prop="paperTypeId">
                <PaperTypeSelector
                  v-model="formData.paperTypeId"
                  :category-id="formData.categoryId"
                  placeholder="请选择纸质"
                  clearable
                  @change="handlePaperTypeChange"
                />
              </el-form-item>
            </el-col>
            <el-col v-if="selectedPaperTypeInfo" :span="12">
              <el-form-item label="纸张类型">
                <el-input :model-value="getPaperKindName(selectedPaperTypeInfo.paperKind)" disabled />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="克重(g/m²)" prop="paperGrammage">
                <el-input-number v-model="formData.paperGrammage" :min="0" :precision="0" style="width: 100%" @change="calcReamWeight" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="宽度(mm)" prop="paperWidth">
                <el-input-number v-model="formData.paperWidth" :min="0" :precision="0" style="width: 100%" @change="calcReamWeight" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="长度(mm)" prop="paperLength">
                <el-input-number v-model="formData.paperLength" :min="0" :precision="0" style="width: 100%" @change="calcReamWeight" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col v-if="selectedPaperTypeInfo?.brand" :span="12">
              <el-form-item label="品牌">
                <el-input :model-value="selectedPaperTypeInfo.brand" disabled />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="每令重量">
                <el-input :model-value="reamWeight ? reamWeight.toFixed(2) + ' kg' : '-'" disabled />
              </el-form-item>
            </el-col>
          </el-row>
        </template>

        <!-- 油墨特有字段 -->
        <template v-if="selectedCategoryType === 'ink'">
          <el-divider content-position="left">油墨属性</el-divider>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="颜色" prop="inkColor">
                <el-input v-model="formData.inkColor" placeholder="如：C、M、Y、K、专色" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="油墨类型" prop="inkType">
                <el-select v-model="formData.inkType" placeholder="请选择" style="width: 100%">
                  <el-option label="胶印油墨" value="offset" />
                  <el-option label="UV油墨" value="uv" />
                  <el-option label="水性油墨" value="water" />
                  <el-option label="其他" value="other" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
        </template>

        <!-- 辅料特有字段 -->
        <template v-if="selectedCategoryType === 'auxiliary'">
          <el-divider content-position="left">辅料属性</el-divider>
          <el-form-item label="辅料类型" prop="auxiliaryType">
            <el-select v-model="formData.auxiliaryType" placeholder="请选择" style="width: 100%">
              <el-option label="覆膜材料" value="lamination" />
              <el-option label="烫金材料" value="foil" />
              <el-option label="胶水" value="glue" />
              <el-option label="其他" value="other" />
            </el-select>
          </el-form-item>
        </template>

        <el-divider content-position="left">采购信息</el-divider>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="安全库存" prop="safetyStock">
              <el-input-number v-model="formData.safetyStock" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="最小订购量" prop="minOrderQty">
              <el-input-number v-model="formData.minOrderQty" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="采购周期(天)" prop="leadTime">
              <el-input-number v-model="formData.leadTime" :min="0" style="width: 100%" />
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
    <el-dialog v-model="detailDialogVisible" title="物料详情" width="700px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="物料编码">{{ detailData?.code }}</el-descriptions-item>
        <el-descriptions-item label="物料名称">{{ detailData?.name }}</el-descriptions-item>
        <el-descriptions-item label="物料分类">{{ detailData?.categoryName || '-' }}</el-descriptions-item>
        <el-descriptions-item label="类型">
          <el-tag v-if="detailData?.categoryType" :type="getTypeTagType(detailData.categoryType)">
            {{ getCategoryTypeName(detailData.categoryType) }}
          </el-tag>
          <span v-else>-</span>
        </el-descriptions-item>
        <el-descriptions-item label="规格">{{ detailData?.specification || '-' }}</el-descriptions-item>
        <el-descriptions-item label="基本单位">{{ detailData?.baseUnit }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ detailData?.status === 'active' ? '启用' : '停用' }}</el-descriptions-item>
        <el-descriptions-item label="安全库存">{{ detailData?.safetyStock || '-' }}</el-descriptions-item>
        <template v-if="detailData?.categoryType === 'paper'">
          <el-descriptions-item label="克重">{{ detailData?.paperGrammage ? detailData.paperGrammage + ' g/m²' : '-' }}</el-descriptions-item>
          <el-descriptions-item label="尺寸">{{ detailData?.paperWidth && detailData?.paperLength ? detailData.paperWidth + '×' + detailData.paperLength + ' mm' : '-' }}</el-descriptions-item>
          <el-descriptions-item label="纸张类型">{{ getPaperTypeName(detailData?.paperType) }}</el-descriptions-item>
        </template>
        <template v-if="detailData?.categoryType === 'ink'">
          <el-descriptions-item label="颜色">{{ detailData?.inkColor || '-' }}</el-descriptions-item>
          <el-descriptions-item label="油墨类型">{{ getInkTypeName(detailData?.inkType) }}</el-descriptions-item>
        </template>
        <template v-if="detailData?.categoryType === 'auxiliary'">
          <el-descriptions-item label="辅料类型">{{ getAuxTypeName(detailData?.auxiliaryType) }}</el-descriptions-item>
        </template>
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
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { MaterialCategorySelector, PaperTypeSelector } from '@/components'
import type { PaperTypeOption } from '@/api/paperType'
import type { CategoryOption, CategoryType } from '@/api/materialCategory'
import { getCategoryOptions } from '@/api/materialCategory'
import { getUnitOptions, type UnitOption } from '@/api/unit'
import {
  getMaterialList,
  getMaterialDetail,
  createMaterial,
  updateMaterial,
  deleteMaterial,
  calculatePaperReamWeight,
  type MaterialListItem,
  type MaterialDetail,
  type MaterialQueryParams
} from '@/api/material'


const queryParams = reactive<MaterialQueryParams>({ page: 1, pageSize: 10, code: '', name: '', categoryId: undefined, status: '' })
const loading = ref(false)
const list = ref<MaterialListItem[]>([])
const total = ref(0)

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)
const reamWeight = ref<number | null>(null)

// 单位选项
const unitOptions = ref<UnitOption[]>([])

// 类别选项缓存（用于获取类别类型）
const categoryOptionsMap = ref<Map<number, CategoryOption>>(new Map())

// 当前选中的类别类型
const selectedCategoryType = ref<CategoryType | ''>('')

// 基本单位验证状态
const baseUnitInvalid = computed(() => {
  if (!formData.baseUnit) return false
  return !unitOptions.value.some(u => u.name === formData.baseUnit)
})

// 物料分类验证状态
const categoryInvalid = computed(() => {
  if (!formData.categoryId) return false
  return !categoryOptionsMap.value.has(formData.categoryId)
})

const dialogTitle = computed(() => (isEdit.value ? '编辑物料' : '新增物料'))

const formData = reactive({
  code: '', name: '', categoryId: undefined as number | undefined, specification: '', baseUnit: '', status: 'active',
  paperTypeId: undefined as number | undefined,
  paperGrammage: undefined as number | undefined, paperWidth: undefined as number | undefined, paperLength: undefined as number | undefined, paperType: '',
  inkColor: '', inkType: '', auxiliaryType: '', safetyStock: undefined as number | undefined, minOrderQty: undefined as number | undefined, leadTime: undefined as number | undefined, remark: ''
})

/** 选中纸质的报价信息 */
const selectedPaperTypeInfo = ref<PaperTypeOption | null>(null)

const formRules: FormRules = {
  code: [{ required: true, message: '请输入物料编码', trigger: 'blur' }],
  name: [{ required: true, message: '请输入物料名称', trigger: 'blur' }],
  categoryId: [{ required: true, message: '请选择物料分类', trigger: 'change' }],
  baseUnit: [{ required: true, message: '请输入基本单位', trigger: 'blur' }]
}

const detailDialogVisible = ref(false)
const detailData = ref<MaterialDetail | null>(null)

const categoryTypeMap: Record<string, string> = { paper: '纸张', ink: '油墨', auxiliary: '辅料', packaging: '包装材料', other: '其他' }
const paperKindMap: Record<string, string> = { coated: '铜版纸', whiteboard: '白卡纸', kraft: '牛皮纸', corrugated: '瓦楞纸', offset: '胶版纸', newsprint: '新闻纸', other: '其他' }
const paperTypeMap: Record<string, string> = { coated: '铜版纸', whiteboard: '白卡纸', kraft: '牛皮纸', corrugated: '瓦楞纸', other: '其他' }
const inkTypeMap: Record<string, string> = { offset: '胶印油墨', uv: 'UV油墨', water: '水性油墨', other: '其他' }
const auxTypeMap: Record<string, string> = { lamination: '覆膜材料', foil: '烫金材料', glue: '胶水', other: '其他' }

function getCategoryTypeName(type?: string) { return type ? categoryTypeMap[type] || type : '-' }
function getPaperKindName(kind?: string) { return kind ? paperKindMap[kind] || kind : '-' }
function getPaperTypeName(type?: string) { return type ? paperTypeMap[type] || type : '-' }
function getInkTypeName(type?: string) { return type ? inkTypeMap[type] || type : '-' }
function getAuxTypeName(type?: string) { return type ? auxTypeMap[type] || type : '-' }
function getTypeTagType(type: string) { return { paper: '', ink: 'success', auxiliary: 'warning', packaging: 'info', other: '' }[type] || '' }

/** 加载单位选项 */
async function loadUnitOptions() {
  try {
    const res = await getUnitOptions()
    unitOptions.value = res.data || []
  } catch (error) {
    console.error('加载单位选项失败:', error)
  }
}

/** 加载类别选项 */
async function loadCategoryOptions() {
  try {
    const res = await getCategoryOptions(false)
    const map = new Map<number, CategoryOption>()
    for (const opt of res.data || []) {
      map.set(opt.id, opt)
    }
    categoryOptionsMap.value = map
  } catch (error) {
    console.error('加载类别选项失败:', error)
  }
}

/** 处理类别选择变化 */
function handleCategoryChange(categoryId: number | null) {
  if (categoryId) {
    const category = categoryOptionsMap.value.get(categoryId)
    selectedCategoryType.value = category?.categoryType || ''
  } else {
    selectedCategoryType.value = ''
  }
  // 清空类型相关字段
  formData.paperTypeId = undefined
  selectedPaperTypeInfo.value = null
  reamWeight.value = null
}

async function fetchList() {
  loading.value = true
  try {
    const res = await getMaterialList(queryParams)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) { console.error('获取列表失败:', error) }
  finally { loading.value = false }
}

function handleSearch() { queryParams.page = 1; fetchList() }
function handleReset() { Object.assign(queryParams, { code: '', name: '', categoryId: undefined, status: '', page: 1 }); fetchList() }
function handleSizeChange(size: number) { queryParams.pageSize = size; queryParams.page = 1; fetchList() }
function handleCurrentChange(page: number) { queryParams.page = page; fetchList() }

/** 处理纸质选择变化 - 自动填充克重和品牌，显示报价信息 */
function handlePaperTypeChange(_value: number | null, paperType: PaperTypeOption | null) {
  selectedPaperTypeInfo.value = paperType
  if (paperType) {
    formData.paperGrammage = paperType.grammage
    calcReamWeight()
  }
}

async function calcReamWeight() {
  if (formData.paperGrammage && formData.paperWidth && formData.paperLength) {
    try {
      const res = await calculatePaperReamWeight({ grammage: formData.paperGrammage, width: formData.paperWidth, length: formData.paperLength })
      reamWeight.value = res.data.reamWeight
    } catch { reamWeight.value = null }
  } else { reamWeight.value = null }
}

function handleCreate() { 
  isEdit.value = false
  editingId.value = null
  selectedCategoryType.value = ''
  dialogVisible.value = true 
}

async function handleEdit(row: MaterialListItem) {
  isEdit.value = true
  editingId.value = row.id
  try {
    const res = await getMaterialDetail(row.id)
    const d = res.data
    Object.assign(formData, {
      code: d.code, name: d.name, categoryId: d.categoryId, specification: d.specification || '',
      baseUnit: d.baseUnit, status: d.status, paperTypeId: d.paperTypeId ?? undefined, paperGrammage: d.paperGrammage, paperWidth: d.paperWidth, paperLength: d.paperLength,
      paperType: d.paperType || '', inkColor: d.inkColor || '', inkType: d.inkType || '', auxiliaryType: d.auxiliaryType || '',
      safetyStock: d.safetyStock, minOrderQty: d.minOrderQty, leadTime: d.leadTime, remark: d.remark || ''
    })
    // 设置类别类型
    selectedCategoryType.value = (d.categoryType as CategoryType) || ''
    calcReamWeight()
    dialogVisible.value = true
  } catch (error) { console.error('获取详情失败:', error) }
}

async function handleView(row: MaterialListItem) {
  try { const res = await getMaterialDetail(row.id); detailData.value = res.data; detailDialogVisible.value = true }
  catch (error) { console.error('获取详情失败:', error) }
}

function handleDialogClosed() {
  formRef.value?.resetFields()
  Object.assign(formData, { code: '', name: '', categoryId: undefined, specification: '', baseUnit: '', status: 'active',
    paperTypeId: undefined, paperGrammage: undefined, paperWidth: undefined, paperLength: undefined, paperType: '', inkColor: '', inkType: '', auxiliaryType: '',
    safetyStock: undefined, minOrderQty: undefined, leadTime: undefined, remark: '' })
  editingId.value = null
  reamWeight.value = null
  selectedPaperTypeInfo.value = null
  selectedCategoryType.value = ''
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    submitLoading.value = true
    try {
      if (isEdit.value && editingId.value) { await updateMaterial(editingId.value, formData); ElMessage.success('更新成功') }
      else { await createMaterial(formData); ElMessage.success('创建成功') }
      dialogVisible.value = false; fetchList()
    } catch (error) { console.error('提交失败:', error) }
    finally { submitLoading.value = false }
  })
}

async function handleDelete(row: MaterialListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除物料 "${row.name}" 吗？`, '警告', { type: 'warning' })
    await deleteMaterial(row.id); ElMessage.success('删除成功'); fetchList()
  } catch (error: any) { if (error !== 'cancel') console.error('删除失败:', error) }
}

onMounted(() => { 
  loadUnitOptions()
  loadCategoryOptions()
  fetchList() 
})
</script>

<style scoped>
.page-container { height: 100%; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.search-form { margin-bottom: 16px; }
.pagination-container { display: flex; justify-content: flex-end; margin-top: 16px; }
.invalid-tip { color: #f56c6c; font-size: 12px; line-height: 1; padding-top: 4px; }
:deep(.el-select.is-invalid .el-input__wrapper) { box-shadow: 0 0 0 1px #f56c6c inset; }
</style>

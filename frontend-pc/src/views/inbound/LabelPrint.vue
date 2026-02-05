<template>
  <div class="label-print-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>箱唛标签打印</span>
          <el-tag type="info" size="small">普通标签（不绑定订单）</el-tag>
        </div>
      </template>

      <el-form :model="form" :rules="rules" ref="formRef" label-width="120px">
        <!-- 成品选择 -->
        <el-form-item label="成品" prop="productId">
          <el-select v-model="form.productId" filterable remote :remote-method="searchProducts" :loading="productSearchLoading" placeholder="请输入成品编码或名称搜索" style="width: 100%" @change="handleProductChange">
            <el-option v-for="item in products" :key="item.id" :label="`${item.code} - ${item.name}`" :value="item.id" />
          </el-select>
        </el-form-item>

        <!-- 选中成品信息展示 -->
        <el-card v-if="selectedProduct" class="item-info-card" shadow="never">
          <el-descriptions :column="3" size="small" border>
            <el-descriptions-item label="成品编码">{{ selectedProduct.code }}</el-descriptions-item>
            <el-descriptions-item label="成品名称">{{ selectedProduct.name }}</el-descriptions-item>
            <el-descriptions-item label="规格">{{ selectedProduct.spec }}</el-descriptions-item>
            <el-descriptions-item label="单位">{{ selectedProduct.unit }}</el-descriptions-item>
            <el-descriptions-item label="保质期">{{ selectedProduct.shelfLife ? selectedProduct.shelfLife + '天' : '无' }}</el-descriptions-item>
          </el-descriptions>
        </el-card>

        <el-divider content-position="left">打印数量设置</el-divider>

        <el-form-item label="打印总数量" prop="quantity">
          <el-input-number v-model="form.quantity" :min="1" :max="100000" :disabled="!selectedProduct" />
        </el-form-item>

        <el-form-item label="箱装量" prop="quantityPerBox">
          <el-input-number v-model="form.quantityPerBox" :min="1" :max="10000" :disabled="!selectedProduct" />
          <span style="margin-left: 10px; color: #909399;">共 {{ calculatedBoxCount }} 箱</span>
        </el-form-item>

        <el-form-item label="生产日期" prop="productionDate">
          <el-date-picker v-model="form.productionDate" type="date" placeholder="选择生产日期" value-format="YYYY-MM-DD" :disabled="!selectedProduct" />
        </el-form-item>

        <el-divider content-position="left">标签样式设置</el-divider>

        <!-- 模板选择 -->
        <el-form-item label="标签模板">
          <el-select v-model="selectedTemplateId" placeholder="选择模板" clearable style="width: 200px; margin-right: 10px;" @change="handleTemplateChange">
            <el-option v-for="t in templates" :key="t.id" :label="t.name" :value="t.id" />
          </el-select>
          <el-button type="primary" @click="openTemplateManager">模板管理</el-button>
        </el-form-item>

        <el-row :gutter="20">
          <el-col :span="6">
            <el-form-item label="标签宽度(mm)"><el-input-number v-model="labelStyle.width" :min="30" :max="300" /></el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="标签高度(mm)"><el-input-number v-model="labelStyle.height" :min="30" :max="200" /></el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="文字大小(px)"><el-input-number v-model="labelStyle.fontSize" :min="8" :max="24" /></el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="二维码尺寸(mm)"><el-input-number v-model="labelStyle.qrcodeSize" :min="8" :max="30" /></el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="文字排版方向">
              <el-radio-group v-model="labelStyle.rotation">
                <el-radio-button :value="0">正常</el-radio-button>
                <el-radio-button :value="90">顺时针90°</el-radio-button>
                <el-radio-button :value="270">逆时针90°</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item>
          <el-button type="primary" @click="handlePrint" :loading="loading" :disabled="!canPrint">生成并打印标签</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 已上架标签重新打印卡片 -->
    <el-card style="margin-top: 20px;">
      <template #header>
        <div class="card-header">
          <span>已上架标签重新打印</span>
          <el-tag type="success" size="small">搜索已上架箱码</el-tag>
        </div>
      </template>

      <el-form :inline="true" @submit.prevent="searchOnShelfBoxCodes">
        <el-form-item label="成品编码">
          <el-input v-model="reprintSearch.productCode" placeholder="输入成品编码" clearable style="width: 200px;" @keyup.enter="searchOnShelfBoxCodes" />
        </el-form-item>
        <el-form-item label="批次号">
          <el-input v-model="reprintSearch.batchNo" placeholder="输入批次号（可选）" clearable style="width: 150px;" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="searchOnShelfBoxCodes" :loading="reprintLoading">搜索</el-button>
          <el-button @click="resetReprintSearch">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 搜索结果表格 -->
      <el-table 
        v-if="onShelfBoxCodes.length > 0" 
        :data="onShelfBoxCodes" 
        style="width: 100%; margin-top: 15px;"
        @selection-change="handleReprintSelectionChange"
        max-height="400"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="code" label="箱码" width="180" />
        <el-table-column prop="productCode" label="成品编码" width="120" />
        <el-table-column prop="productName" label="成品名称" min-width="150" />
        <el-table-column prop="quantity" label="数量" width="80" />
        <el-table-column prop="batchNo" label="批次号" width="120" />
        <el-table-column prop="productionDate" label="生产日期" width="110" />
        <el-table-column prop="locationCode" label="库位" width="100" />
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" link @click="reprintSingleLabel(row)">打印</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div v-if="reprintTotal > 0" style="margin-top: 15px; display: flex; justify-content: space-between; align-items: center;">
        <div>
          <el-button 
            type="success" 
            :disabled="selectedReprintCodes.length === 0"
            @click="reprintSelectedLabels"
          >
            批量打印选中 ({{ selectedReprintCodes.length }})
          </el-button>
        </div>
        <el-pagination
          v-model:current-page="reprintSearch.page"
          v-model:page-size="reprintSearch.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="reprintTotal"
          layout="total, sizes, prev, pager, next"
          @size-change="searchOnShelfBoxCodes"
          @current-change="searchOnShelfBoxCodes"
        />
      </div>

      <!-- 空状态 -->
      <el-empty v-if="reprintSearched && onShelfBoxCodes.length === 0" description="未找到匹配的已上架箱码" />
    </el-card>

    <!-- 打印预览对话框 -->
    <el-dialog v-model="printDialogVisible" title="标签预览" width="80%">
      <div v-if="labelData.length > 0" style="margin-bottom: 15px; padding: 10px; background: #f5f7fa; border-radius: 4px;">
        <span><strong>总计:</strong> {{ labelData.length }} 个标签</span>
      </div>
      <div class="print-preview">
        <div v-for="(label, index) in labelData" :key="index" class="label-item" :style="previewLabelStyle">
          <div class="label-content" :style="previewContentStyle">
            <!-- 一维条码 -->
            <div v-if="barcodeSettings.type === 'code128' || barcodeSettings.type === 'both'" class="barcode-img">
              <img v-if="previewBarcodes[label.code]" :src="previewBarcodes[label.code]" alt="barcode" />
            </div>
            <!-- 二维码浮动在右侧 -->
            <div v-if="barcodeSettings.type === 'qrcode' || barcodeSettings.type === 'both'" class="qrcode-float-right">
              <img v-if="previewQRCodes[label.code]" :src="previewQRCodes[label.code]" alt="qrcode" :style="{ width: labelStyle.qrcodeSize * 2 + 'px', height: labelStyle.qrcodeSize * 2 + 'px' }" />
            </div>
            <!-- 动态字段 -->
            <template v-for="field in enabledFields" :key="field.field">
              <div v-if="field.field !== 'code' && getFieldValue(label, field.field)" class="info-row" :class="{ 'product-code-row': field.field === 'productCode' }">
                <strong>{{ field.label }}:</strong> {{ getFieldValue(label, field.field) }}
              </div>
            </template>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="printDialogVisible = false">关闭</el-button>
        <el-button type="primary" @click="handleActualPrint">确认打印</el-button>
      </template>
    </el-dialog>

    <!-- 模板管理对话框 -->
    <el-dialog v-model="templateDialogVisible" title="模板管理" width="700px">
      <el-tabs v-model="templateTab">
        <el-tab-pane label="模板列表" name="list">
          <el-table :data="templates" style="width: 100%" max-height="300">
            <el-table-column prop="name" label="模板名称" width="150" />
            <el-table-column prop="width" label="宽度(mm)" width="80" />
            <el-table-column prop="height" label="高度(mm)" width="80" />
            <el-table-column label="操作" width="200">
              <template #default="{ row }">
                <el-button size="small" @click="editTemplate(row)">编辑</el-button>
                <el-button size="small" type="danger" @click="deleteTemplate(row)">删除</el-button>
                <el-button size="small" type="success" @click="applyTemplate(row)">应用</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div style="margin-top: 15px;">
            <el-button type="primary" @click="createNewTemplate">新建模板</el-button>
          </div>
        </el-tab-pane>
        
        <el-tab-pane label="字段配置" name="fields">
          <el-table :data="fieldsConfig" style="width: 100%">
            <el-table-column label="启用" width="80">
              <template #default="{ row }"><el-checkbox v-model="row.enabled" :disabled="row.field === 'code'" /></template>
            </el-table-column>
            <el-table-column prop="label" label="字段名称" width="120" />
            <el-table-column prop="field" label="字段标识" width="120" />
            <el-table-column label="排序" width="100">
              <template #default="{ $index }">
                <el-button-group size="small">
                  <el-button :disabled="$index === 0" @click="moveFieldUp($index)">↑</el-button>
                  <el-button :disabled="$index === fieldsConfig.length - 1" @click="moveFieldDown($index)">↓</el-button>
                </el-button-group>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
        
        <el-tab-pane label="条码设置" name="barcode">
          <el-form label-width="120px">
            <el-form-item label="条码类型">
              <el-radio-group v-model="barcodeSettings.type">
                <el-radio value="code128">一维码 (Code128)</el-radio>
                <el-radio value="qrcode">二维码 (QR Code)</el-radio>
                <el-radio value="both">两者都有</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item v-if="barcodeSettings.type === 'qrcode' || barcodeSettings.type === 'both'" label="二维码内容">
              <el-input v-model="barcodeSettings.qrcodeContent" type="textarea" :rows="3" placeholder="使用变量构建二维码内容" />
              <div style="margin-top: 10px; padding: 10px; background: #f5f7fa; border-radius: 4px;">
                <div style="font-weight: bold; margin-bottom: 8px;">可用变量（点击插入）：</div>
                <el-tag v-for="v in qrcodeVariables" :key="v.field" style="margin: 2px; cursor: pointer;" @click="insertVariable(v.field)">
                  {{ v.label }} - {{ '{' + v.field + '}' }}
                </el-tag>
              </div>
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
      <template #footer>
        <el-button @click="resetFieldsConfig">重置默认</el-button>
        <el-button type="success" @click="saveCurrentAsTemplate">保存为新模板</el-button>
        <el-button v-if="editingTemplateId" type="primary" @click="updateCurrentTemplate">更新当前模板</el-button>
        <el-button @click="templateDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 保存模板对话框 -->
    <el-dialog v-model="saveTemplateDialogVisible" title="保存模板" width="400px">
      <el-form :model="newTemplateForm" label-width="100px">
        <el-form-item label="模板名称" required>
          <el-input v-model="newTemplateForm.name" placeholder="请输入模板名称" />
        </el-form-item>
        <el-form-item label="设为默认">
          <el-switch v-model="newTemplateForm.isDefault" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="saveTemplateDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSaveTemplate" :loading="saveTemplateLoading">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { getProductList } from '@/api/product'
import { quickPrintLabel, getLabelTemplates, saveLabelTemplate, deleteLabelTemplate, getOnShelfBoxCodes, getBatchLabelDataByCodes } from '@/api/label'
import type { QuickPrintLabelData, LabelFieldConfig, BarcodeType, LabelTemplateInfo, OnShelfBoxCodeResponse } from '@/api/label'
import QRCode from 'qrcode'
import JsBarcode from 'jsbarcode'

interface ProductInfo {
  id: number
  code: string
  name: string
  spec: string
  unit: string
  shelfLife?: number
}

const formRef = ref<FormInstance>()
const loading = ref(false)
const productSearchLoading = ref(false)
const printDialogVisible = ref(false)
const templateDialogVisible = ref(false)
const saveTemplateDialogVisible = ref(false)
const saveTemplateLoading = ref(false)
const templateTab = ref('list')
const editingTemplateId = ref<number | null>(null)

const products = ref<ProductInfo[]>([])
const selectedProduct = ref<ProductInfo | null>(null)
const labelData = ref<QuickPrintLabelData[]>([])
const templates = ref<LabelTemplateInfo[]>([])
const previewBarcodes = ref<Record<string, string>>({})
const previewQRCodes = ref<Record<string, string>>({})

const newTemplateForm = ref({ name: '', isDefault: false })

// 重新打印相关变量
const reprintLoading = ref(false)
const reprintSearched = ref(false)
const reprintTotal = ref(0)
const onShelfBoxCodes = ref<OnShelfBoxCodeResponse[]>([])
const selectedReprintCodes = ref<string[]>([])
const reprintSearch = ref({
  productCode: '',
  batchNo: '',
  page: 1,
  pageSize: 20
})

const form = ref({
  productId: null as number | null,
  quantity: 100,
  quantityPerBox: 100,
  productionDate: new Date().toISOString().split('T')[0]
})

const labelStyle = ref({
  width: 65,
  height: 80,
  fontSize: 14,
  qrcodeSize: 20,
  rotation: 270
})

// 二维码可用变量（普通标签不含订单相关字段）
const qrcodeVariables = [
  { field: 'code', label: '箱码' },
  { field: 'productCode', label: '成品编码' },
  { field: 'productName', label: '成品名称' },
  { field: 'productSpec', label: '规格' },
  { field: 'batchNo', label: '批次号' },
  { field: 'quantity', label: '数量' },
  { field: 'productionDate', label: '生产日期' },
  { field: 'expiryDate', label: '过期日期' }
]

// 普通标签默认字段配置（不含订单相关字段）
const defaultFieldsConfigLocal: LabelFieldConfig[] = [
  { field: 'code', label: '箱码', enabled: true, order: 1 },
  { field: 'productCode', label: '成品编码', enabled: true, order: 2 },
  { field: 'productName', label: '成品名称', enabled: true, order: 3 },
  { field: 'productSpec', label: '规格', enabled: true, order: 4 },
  { field: 'quantity', label: '数量', enabled: true, order: 5 },
  { field: 'batchNo', label: '批次号', enabled: true, order: 6 },
  { field: 'productionDate', label: '生产日期', enabled: true, order: 7 },
  { field: 'expiryDate', label: '过期日期', enabled: true, order: 8 }
]

const fieldsConfig = ref<LabelFieldConfig[]>(JSON.parse(JSON.stringify(defaultFieldsConfigLocal)))
const barcodeSettings = ref({ type: 'code128' as BarcodeType, qrcodeContent: '{code}' })
const selectedTemplateId = ref<number | null>(null)

const insertVariable = (field: string) => {
  barcodeSettings.value.qrcodeContent += `{${field}}`
}

const loadTemplates = async () => {
  try {
    const res = await getLabelTemplates()
    templates.value = res.data || []
  } catch (error) {
    console.error('加载模板失败:', error)
  }
}

const openTemplateManager = () => {
  templateTab.value = 'list'
  templateDialogVisible.value = true
}

const createNewTemplate = () => {
  editingTemplateId.value = null
  resetFieldsConfig()
  templateTab.value = 'fields'
}

const editTemplate = (template: LabelTemplateInfo) => {
  editingTemplateId.value = template.id
  applyTemplate(template)
  templateTab.value = 'fields'
}

const deleteTemplate = async (template: LabelTemplateInfo) => {
  try {
    await ElMessageBox.confirm(`确定删除模板"${template.name}"吗？`, '确认删除', { type: 'warning' })
    await deleteLabelTemplate(template.id)
    ElMessage.success('删除成功')
    await loadTemplates()
    if (selectedTemplateId.value === template.id) {
      selectedTemplateId.value = null
      resetFieldsConfig()
    }
  } catch (error: any) {
    if (error !== 'cancel') ElMessage.error(error.response?.data?.message || '删除失败')
  }
}

const applyTemplate = (template: LabelTemplateInfo) => {
  if (template.fieldsConfig) {
    if (typeof template.fieldsConfig === 'string') {
      try { fieldsConfig.value = JSON.parse(template.fieldsConfig) } catch (e) { fieldsConfig.value = JSON.parse(JSON.stringify(defaultFieldsConfigLocal)) }
    } else if (Array.isArray(template.fieldsConfig)) {
      fieldsConfig.value = JSON.parse(JSON.stringify(template.fieldsConfig))
    } else {
      fieldsConfig.value = JSON.parse(JSON.stringify(defaultFieldsConfigLocal))
    }
  } else {
    fieldsConfig.value = JSON.parse(JSON.stringify(defaultFieldsConfigLocal))
  }
  if (template.barcodeType) barcodeSettings.value.type = template.barcodeType
  if (template.qrcodeContent) barcodeSettings.value.qrcodeContent = template.qrcodeContent
  labelStyle.value.width = template.width
  labelStyle.value.height = template.height
  selectedTemplateId.value = template.id
  editingTemplateId.value = template.id
  ElMessage.success(`已应用模板: ${template.name}`)
}

const saveCurrentAsTemplate = () => {
  newTemplateForm.value = { name: '', isDefault: false }
  saveTemplateDialogVisible.value = true
}

const updateCurrentTemplate = async () => {
  if (!editingTemplateId.value) return
  const template = templates.value.find(t => t.id === editingTemplateId.value)
  if (!template) return
  saveTemplateLoading.value = true
  try {
    await saveLabelTemplate({
      id: editingTemplateId.value,
      name: template.name,
      width: labelStyle.value.width,
      height: labelStyle.value.height,
      fieldsConfig: fieldsConfig.value,
      barcodeType: barcodeSettings.value.type,
      qrcodeContent: barcodeSettings.value.qrcodeContent
    })
    ElMessage.success('模板更新成功')
    await loadTemplates()
    // 如果当前选中的是更新的模板，重新应用以刷新预览
    if (selectedTemplateId.value === editingTemplateId.value) {
      const updatedTemplate = templates.value.find(t => t.id === editingTemplateId.value)
      if (updatedTemplate) applyTemplate(updatedTemplate)
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '更新失败')
  } finally {
    saveTemplateLoading.value = false
  }
}

const handleSaveTemplate = async () => {
  if (!newTemplateForm.value.name.trim()) { ElMessage.warning('请输入模板名称'); return }
  saveTemplateLoading.value = true
  try {
    await saveLabelTemplate({
      name: newTemplateForm.value.name,
      width: labelStyle.value.width,
      height: labelStyle.value.height,
      fieldsConfig: fieldsConfig.value,
      barcodeType: barcodeSettings.value.type,
      qrcodeContent: barcodeSettings.value.qrcodeContent,
      isDefault: newTemplateForm.value.isDefault ? 1 : 0
    })
    ElMessage.success('模板保存成功')
    saveTemplateDialogVisible.value = false
    await loadTemplates()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '保存失败')
  } finally {
    saveTemplateLoading.value = false
  }
}

const enabledFields = computed(() => {
  const config = Array.isArray(fieldsConfig.value) ? fieldsConfig.value : []
  return config.filter(f => f.enabled).sort((a, b) => a.order - b.order)
})

const generateBarcodeImage = (text: string): string => {
  try {
    const canvas = document.createElement('canvas')
    JsBarcode(canvas, text, { format: 'CODE128', width: 1.5, height: 40, displayValue: true, fontSize: 10, margin: 2 })
    return canvas.toDataURL('image/png')
  } catch (error) { return '' }
}

const generateQRContent = (label: QuickPrintLabelData): string => {
  let content = barcodeSettings.value.qrcodeContent
  content = content.replace(/{code}/g, label.code)
  content = content.replace(/{productCode}/g, label.productCode)
  content = content.replace(/{productName}/g, label.productName)
  content = content.replace(/{productSpec}/g, label.productSpec || '')
  content = content.replace(/{batchNo}/g, label.batchNo)
  content = content.replace(/{quantity}/g, String(label.quantity))
  content = content.replace(/{productionDate}/g, label.productionDate)
  content = content.replace(/{expiryDate}/g, label.expiryDate || '')
  return content
}

const generateQRCodeImage = async (content: string, size: number): Promise<string> => {
  try {
    return await QRCode.toDataURL(content, { width: size * 4, margin: 1, errorCorrectionLevel: 'M' })
  } catch (error) { return '' }
}

const generatePreviewBarcodes = async () => {
  previewBarcodes.value = {}
  previewQRCodes.value = {}
  for (const label of labelData.value) {
    if (barcodeSettings.value.type === 'code128' || barcodeSettings.value.type === 'both') {
      previewBarcodes.value[label.code] = generateBarcodeImage(label.code)
    }
    if (barcodeSettings.value.type === 'qrcode' || barcodeSettings.value.type === 'both') {
      previewQRCodes.value[label.code] = await generateQRCodeImage(generateQRContent(label), labelStyle.value.qrcodeSize)
    }
  }
}

const previewLabelStyle = computed(() => {
  const previewWidth = 180
  const ratio = labelStyle.value.height / labelStyle.value.width
  return { width: `${previewWidth}px`, height: `${previewWidth * ratio}px`, position: 'relative' as const, overflow: 'hidden', border: '2px solid #409eff', background: '#f0f9ff', borderRadius: '4px' }
})

const previewContentStyle = computed(() => {
  const rotation = labelStyle.value.rotation
  const isRotated = rotation === 90 || rotation === 270
  const previewWidth = 180
  const ratio = labelStyle.value.height / labelStyle.value.width
  const previewHeight = previewWidth * ratio
  const contentWidth = isRotated ? previewHeight : previewWidth
  const contentHeight = isRotated ? previewWidth : previewHeight
  let transformStyle: Record<string, string> = {}
  if (rotation === 90) transformStyle = { transform: 'rotate(90deg)', transformOrigin: 'top left', position: 'absolute', top: '0', left: `${previewWidth}px` }
  else if (rotation === 270) transformStyle = { transform: 'rotate(270deg)', transformOrigin: 'top left', position: 'absolute', top: `${previewHeight}px`, left: '0' }
  return { width: rotation !== 0 ? `${contentWidth - 8}px` : 'calc(100% - 8px)', height: rotation !== 0 ? `${contentHeight - 8}px` : 'calc(100% - 8px)', padding: '4px', boxSizing: 'border-box' as const, display: 'block', fontSize: `${labelStyle.value.fontSize * 0.8}px`, position: 'relative' as const, ...transformStyle }
})

const calculatedBoxCount = computed(() => form.value.quantity && form.value.quantityPerBox ? Math.ceil(form.value.quantity / form.value.quantityPerBox) : 0)
const canPrint = computed(() => form.value.productId && form.value.quantity > 0 && form.value.quantityPerBox > 0 && form.value.productionDate)

const rules: FormRules = {
  productId: [{ required: true, message: '请选择成品', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入打印总数量', trigger: 'blur' }],
  quantityPerBox: [{ required: true, message: '请输入箱装量', trigger: 'blur' }],
  productionDate: [{ required: true, message: '请选择生产日期', trigger: 'change' }]
}

const searchProducts = async (query: string) => {
  if (!query) { products.value = []; return }
  productSearchLoading.value = true
  try {
    let res = await getProductList({ page: 1, pageSize: 50, status: 1, code: query })
    if (!res.data.list || res.data.list.length === 0) {
      res = await getProductList({ page: 1, pageSize: 50, status: 1, name: query })
    }
    products.value = res.data.list || []
  } catch (error) { ElMessage.error('搜索成品失败') }
  finally { productSearchLoading.value = false }
}

const handleProductChange = (productId: number) => {
  const product = products.value.find(p => p.id === productId)
  selectedProduct.value = product || null
}

const handleTemplateChange = (templateId: number | null) => {
  if (!templateId) { resetFieldsConfig(); return }
  const template = templates.value.find(t => t.id === templateId)
  if (template) applyTemplate(template)
}

const handlePrint = async () => {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    if (!form.value.productId) { ElMessage.error('请选择成品'); return }
    loading.value = true
    try {
      const res = await quickPrintLabel({ productId: form.value.productId, quantity: form.value.quantity, boxCount: calculatedBoxCount.value, quantityPerBox: form.value.quantityPerBox, productionDate: form.value.productionDate + 'T00:00:00Z' })
      if (res.data && res.data.labelData) {
        labelData.value = res.data.labelData
        await generatePreviewBarcodes()
        printDialogVisible.value = true
        ElMessage.success(`成功生成 ${labelData.value.length} 个箱码`)
      } else { ElMessage.error('返回数据格式错误') }
    } catch (error: any) { ElMessage.error(error.response?.data?.message || '生成标签失败') }
    finally { loading.value = false }
  })
}


const handleActualPrint = async () => {
  const rotation = labelStyle.value.rotation
  const isRotated = rotation === 90 || rotation === 270
  const contentWidth = isRotated ? labelStyle.value.height : labelStyle.value.width
  const contentHeight = isRotated ? labelStyle.value.width : labelStyle.value.height
  const fontSize = labelStyle.value.fontSize
  const qrSize = labelStyle.value.qrcodeSize

  const barcodeImages: Record<string, string> = {}
  const qrCodeImages: Record<string, string> = {}
  for (const label of labelData.value) {
    if (barcodeSettings.value.type === 'code128' || barcodeSettings.value.type === 'both') barcodeImages[label.code] = generateBarcodeImage(label.code)
    if (barcodeSettings.value.type === 'qrcode' || barcodeSettings.value.type === 'both') qrCodeImages[label.code] = await generateQRCodeImage(generateQRContent(label), qrSize)
  }

  const fields = enabledFields.value
  const printContent = labelData.value.map((label, index) => {
    let barcodeHtml = ''
    if (barcodeSettings.value.type === 'code128' || barcodeSettings.value.type === 'both') {
      const img = barcodeImages[label.code]
      if (img) barcodeHtml = `<div class="barcode"><img src="${img}" /></div>`
    }
    let qrcodeHtml = ''
    if (barcodeSettings.value.type === 'qrcode' || barcodeSettings.value.type === 'both') {
      const img = qrCodeImages[label.code]
      if (img) qrcodeHtml = `<div class="qrcode-float-right"><img src="${img}" style="width:${qrSize}mm;height:${qrSize}mm;" /></div>`
    }
    const fieldsHtml = fields.filter(f => f.field !== 'code').map(f => {
      const value = getFieldValue(label, f.field)
      if (!value) return ''
      const isProductCode = f.field === 'productCode'
      const rowClass = isProductCode ? 'info-row product-code-row' : 'info-row'
      return `<div class="${rowClass}"><strong>${f.label}:</strong> ${value}</div>`
    }).filter(Boolean).join('')
    const pageBreakClass = index > 0 ? 'page-break' : ''
    return `<div class="label-item ${pageBreakClass}"><div class="label-content">
      ${barcodeHtml}
      ${qrcodeHtml}
      ${fieldsHtml}
    </div></div>`
  }).join('')

  let transformStyle = ''
  if (rotation === 90) transformStyle = `transform: rotate(90deg); transform-origin: top left; position: absolute; top: 0; left: ${labelStyle.value.width}mm;`
  else if (rotation === 270) transformStyle = `transform: rotate(270deg); transform-origin: top left; position: absolute; top: ${labelStyle.value.height}mm; left: 0;`

  const htmlContent = `<!DOCTYPE html><html><head><title>打印标签</title><style>
    @page { size: ${labelStyle.value.width}mm ${labelStyle.value.height}mm; margin: 0; }
    * { margin: 0; padding: 0; box-sizing: border-box; }
    html, body { margin: 0; padding: 0; width: ${labelStyle.value.width}mm; }
    .label-item { width: ${labelStyle.value.width}mm; height: ${labelStyle.value.height}mm; border: 1px solid #000; page-break-inside: avoid; position: relative; overflow: hidden; }
    .label-item.page-break { page-break-before: always; }
    .label-content { font-size: ${fontSize}px; padding: 2mm; position: relative; ${rotation !== 0 ? `width: ${contentWidth - 4}mm; height: ${contentHeight - 4}mm; ${transformStyle}` : 'width: 100%; height: 100%;'} }
    .barcode { text-align: center; margin-bottom: 1mm; }
    .barcode img { max-width: 100%; height: auto; max-height: 12mm; }
    .qrcode-float-right { float: right; margin: 0 0 1mm 1mm; }
    .info-row { margin: 1mm 0; line-height: 1.4; font-size: ${fontSize}px; word-wrap: break-word; white-space: normal; }
    .info-row.product-code-row { font-size: ${fontSize + 3}px; font-weight: bold; }
    @media print { html, body { margin: 0 !important; } .label-item { margin: 0; } .label-item.page-break { page-break-before: always; } }
  </style></head><body>${printContent}<script>window.onload=function(){setTimeout(function(){window.print();},200);};window.onafterprint=function(){window.close();};<\/script></body></html>`

  const printWindow = window.open('', '_blank')
  if (!printWindow) { ElMessage.error('无法打开打印窗口'); return }
  printWindow.document.write(htmlContent)
  printWindow.document.close()
  printDialogVisible.value = false
  ElMessage.success('打印窗口已打开')
}

const handleReset = () => {
  formRef.value?.resetFields()
  products.value = []; selectedProduct.value = null; labelData.value = []
  previewBarcodes.value = {}; previewQRCodes.value = {}
}

const getFieldValue = (label: QuickPrintLabelData, field: string): string => {
  const map: Record<string, () => string> = {
    code: () => label.code,
    productCode: () => label.productCode,
    productName: () => label.productName,
    productSpec: () => label.productSpec,
    quantity: () => `${label.quantity} ${label.productUnit}`,
    batchNo: () => label.batchNo,
    productionDate: () => label.productionDate,
    expiryDate: () => label.expiryDate || ''
  }
  return map[field]?.() || ''
}

const moveFieldUp = (index: number) => {
  if (index > 0) {
    const temp = fieldsConfig.value[index]
    fieldsConfig.value[index] = fieldsConfig.value[index - 1]
    fieldsConfig.value[index - 1] = temp
    fieldsConfig.value.forEach((f, i) => f.order = i + 1)
  }
}

const moveFieldDown = (index: number) => {
  if (index < fieldsConfig.value.length - 1) {
    const temp = fieldsConfig.value[index]
    fieldsConfig.value[index] = fieldsConfig.value[index + 1]
    fieldsConfig.value[index + 1] = temp
    fieldsConfig.value.forEach((f, i) => f.order = i + 1)
  }
}

const resetFieldsConfig = () => {
  fieldsConfig.value = JSON.parse(JSON.stringify(defaultFieldsConfigLocal))
  barcodeSettings.value = { type: 'code128', qrcodeContent: '{code}' }
  selectedTemplateId.value = null
  editingTemplateId.value = null
}

// ========== 重新打印相关方法 ==========

// 搜索已上架箱码
const searchOnShelfBoxCodes = async () => {
  if (!reprintSearch.value.productCode.trim()) {
    ElMessage.warning('请输入成品编码')
    return
  }
  
  reprintLoading.value = true
  reprintSearched.value = true
  
  try {
    const res = await getOnShelfBoxCodes({
      productCode: reprintSearch.value.productCode.trim(),
      batchNo: reprintSearch.value.batchNo.trim() || undefined,
      page: reprintSearch.value.page,
      pageSize: reprintSearch.value.pageSize
    })
    onShelfBoxCodes.value = res.data.list || []
    reprintTotal.value = res.data.total || 0
    selectedReprintCodes.value = []
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '搜索失败')
    onShelfBoxCodes.value = []
    reprintTotal.value = 0
  } finally {
    reprintLoading.value = false
  }
}

// 重置重新打印搜索
const resetReprintSearch = () => {
  reprintSearch.value = {
    productCode: '',
    batchNo: '',
    page: 1,
    pageSize: 20
  }
  onShelfBoxCodes.value = []
  reprintTotal.value = 0
  reprintSearched.value = false
  selectedReprintCodes.value = []
}

// 处理重新打印选择变化
const handleReprintSelectionChange = (selection: OnShelfBoxCodeResponse[]) => {
  selectedReprintCodes.value = selection.map(item => item.code)
}

// 打印单个标签
const reprintSingleLabel = async (row: OnShelfBoxCodeResponse) => {
  try {
    const res = await getBatchLabelDataByCodes([row.code])
    if (res.data && res.data.length > 0) {
      labelData.value = res.data
      await generatePreviewBarcodes()
      printDialogVisible.value = true
    } else {
      ElMessage.error('获取标签数据失败')
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '获取标签数据失败')
  }
}

// 批量打印选中的标签
const reprintSelectedLabels = async () => {
  if (selectedReprintCodes.value.length === 0) {
    ElMessage.warning('请先选择要打印的箱码')
    return
  }
  
  try {
    const res = await getBatchLabelDataByCodes(selectedReprintCodes.value)
    if (res.data && res.data.length > 0) {
      labelData.value = res.data
      await generatePreviewBarcodes()
      printDialogVisible.value = true
    } else {
      ElMessage.error('获取标签数据失败')
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '获取标签数据失败')
  }
}

onMounted(() => { loadTemplates() })
</script>

<style scoped>
.label-print-container { padding: 20px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.item-info-card { margin-bottom: 20px; background: #f5f7fa; }
.print-preview { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 15px; max-height: 500px; overflow-y: auto; padding: 10px; }
.label-item { padding: 0; }
.label-item .label-content { font-size: 10px; display: block !important; }
.label-item .barcode-img { text-align: center; margin-bottom: 3px; }
.label-item .barcode-img img { max-width: 100%; height: auto; max-height: 35px; }
.label-item .qrcode-float-right { float: right; margin: 0 0 2px 4px; }
.label-item .info-row { margin: 2px 0; line-height: 1.4; font-size: 9px; word-wrap: break-word; }
.label-item .info-row.product-code-row { font-size: 11px; font-weight: bold; }
</style>

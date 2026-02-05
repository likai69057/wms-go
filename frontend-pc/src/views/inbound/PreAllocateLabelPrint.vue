<template>
  <div class="pre-allocate-container">
    <!-- 预分配标签打印卡片 -->
    <el-card>
      <template #header>
        <div class="card-header">
          <span>预分配标签打印</span>
          <el-tag type="warning" size="small">关联销售订单直发</el-tag>
        </div>
      </template>

      <el-form :model="form" :rules="rules" ref="formRef" label-width="120px">
        <!-- 销售订单选择 -->
        <el-form-item label="销售订单" prop="salesOrderId">
          <el-select 
            v-model="form.salesOrderId" 
            filterable 
            remote 
            :remote-method="searchSalesOrders" 
            :loading="orderSearchLoading" 
            placeholder="输入订单号或客户PO搜索" 
            style="width: 100%" 
            @change="handleOrderChange"
            clearable
            default-first-option
          >
            <el-option v-for="item in salesOrders" :key="item.id" :label="`${item.orderNo} - ${item.customerName}${item.customerPo ? ' (' + item.customerPo + ')' : ''}`" :value="item.id" />
          </el-select>
        </el-form-item>

        <!-- 订单明细选择 -->
        <el-form-item label="订单明细" prop="salesOrderItemId">
          <el-select 
            v-model="form.salesOrderItemId" 
            filterable
            remote
            :remote-method="searchOrderItems"
            :loading="itemSearchLoading"
            placeholder="输入产品编码搜索，或先选择订单后下拉选择" 
            style="width: 100%" 
            @change="handleItemChange"
            clearable
            default-first-option
          >
            <el-option v-for="item in displayOrderItems" :key="item.id" :label="`${item.productCode} - ${item.productName} (客户PO: ${item.customerPo || '-'}, 需求: ${item.quantity}${item.productUnit}, 待发: ${item.quantity - item.shippedQuantity})`" :value="item.id" />
          </el-select>
        </el-form-item>

        <!-- 选中明细信息展示 -->
        <el-card v-if="selectedItem" class="item-info-card" shadow="never">
          <el-descriptions :column="3" size="small" border>
            <el-descriptions-item label="成品编码">{{ selectedItem.productCode }}</el-descriptions-item>
            <el-descriptions-item label="成品名称">{{ selectedItem.productName }}</el-descriptions-item>
            <el-descriptions-item label="需要生产">
              <el-tag type="danger">{{ needProductionQty }} {{ selectedItem.productUnit }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="需求数量">{{ selectedItem.quantity }} {{ selectedItem.productUnit }}</el-descriptions-item>
            <el-descriptions-item label="已发数量">{{ selectedItem.shippedQuantity }} {{ selectedItem.productUnit }}</el-descriptions-item>
            <el-descriptions-item label="待发数量">
              <el-tag :type="remainingQuantity > 0 ? 'warning' : 'success'">{{ remainingQuantity }} {{ selectedItem.productUnit }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="可用库存">
              <el-tag :type="availableStock > 0 ? 'success' : 'info'">{{ availableStock }} {{ selectedItem.productUnit }}</el-tag>
            </el-descriptions-item>
          </el-descriptions>
        </el-card>

        <el-divider content-position="left">打印数量设置</el-divider>

        <el-form-item label="打印总数量" prop="quantity">
          <el-input-number v-model="form.quantity" :min="1" :max="form.allowExcess ? 100000 : (needProductionQty || 100000)" :disabled="!selectedItem" />
          <span v-if="selectedItem" style="margin-left: 10px; color: #909399;">需要生产: {{ needProductionQty }}</span>
        </el-form-item>

        <el-form-item label="允许超量打印">
          <el-switch v-model="form.allowExcess" :disabled="!selectedItem" />
          <span style="margin-left: 10px; color: #909399; font-size: 12px;">开启后可打印超出订单需求的数量，超出部分将生成普通标签</span>
        </el-form-item>

        <el-form-item label="箱装量" prop="quantityPerBox">
          <el-input-number v-model="form.quantityPerBox" :min="1" :max="10000" :disabled="!selectedItem" />
          <span style="margin-left: 10px; color: #909399;">共 {{ calculatedBoxCount }} 箱</span>
        </el-form-item>

        <el-form-item label="生产日期" prop="productionDate">
          <el-date-picker v-model="form.productionDate" type="date" placeholder="选择生产日期" value-format="YYYY-MM-DD" :disabled="!selectedItem" />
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
          <el-button type="primary" @click="handlePrint" :loading="loading" :disabled="!canPrint">生成并打印预分配标签</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 批量入库二维码卡片 -->
    <el-card style="margin-top: 20px;">
      <template #header>
        <div class="card-header">
          <span>预分配批量入库</span>
          <el-tag type="success" size="small">自动识别最近一批</el-tag>
          <el-button type="primary" size="small" style="margin-left: auto;" @click="loadLatestBatch" :loading="latestBatchLoading">
            刷新
          </el-button>
        </div>
      </template>

      <!-- 最近一批预分配箱码信息 -->
      <div v-if="latestBatch && latestBatch.boxCodes && latestBatch.boxCodes.length > 0" class="latest-batch-info">
        <el-descriptions :column="3" size="small" border style="margin-bottom: 15px;">
          <el-descriptions-item label="订单号">{{ latestBatch.salesOrderNo }}</el-descriptions-item>
          <el-descriptions-item label="客户PO">{{ latestBatch.customerPo || '-' }}</el-descriptions-item>
          <el-descriptions-item label="生成时间">{{ latestBatch.createdAt }}</el-descriptions-item>
          <el-descriptions-item label="产品编码">{{ latestBatch.productCode }}</el-descriptions-item>
          <el-descriptions-item label="产品名称">{{ latestBatch.productName }}</el-descriptions-item>
          <el-descriptions-item label="箱数/总量">
            <el-tag type="warning">{{ latestBatch.boxCount }} 箱 / {{ latestBatch.totalQuantity }}</el-tag>
          </el-descriptions-item>
        </el-descriptions>

        <el-table :data="latestBatch.boxCodes" style="width: 100%" max-height="250" size="small">
          <el-table-column prop="code" label="箱码" width="180" />
          <el-table-column prop="productCode" label="产品编码" width="120" />
          <el-table-column prop="quantity" label="数量" width="80" />
          <el-table-column prop="batchNo" label="批次号" width="100" />
          <el-table-column prop="statusText" label="状态" width="80">
            <template #default="{ row }">
              <el-tag type="warning" size="small">{{ row.statusText }}</el-tag>
            </template>
          </el-table-column>
        </el-table>

        <div style="margin-top: 15px;">
          <el-button type="warning" size="large" @click="generateLatestBatchQR" :loading="batchInboundLoading">
            生成批量入库二维码
          </el-button>
        </div>
      </div>

      <el-empty v-else-if="!latestBatchLoading" description="暂无待入库的预分配箱码" :image-size="80">
        <template #description>
          <p>暂无待入库的预分配箱码</p>
          <p style="font-size: 12px; color: #909399;">请先在上方生成预分配标签</p>
        </template>
      </el-empty>

      <div v-else style="text-align: center; padding: 40px;">
        <el-icon class="is-loading" :size="32"><Loading /></el-icon>
        <p style="margin-top: 10px; color: #909399;">加载中...</p>
      </div>

      <!-- 手动选择订单（折叠） -->
      <el-collapse style="margin-top: 20px;">
        <el-collapse-item title="手动选择其他订单" name="manual">
          <el-form label-width="120px">
            <el-form-item label="选择订单">
              <el-select v-model="batchInboundOrderId" filterable remote :remote-method="searchBatchInboundOrders" :loading="batchInboundOrderSearchLoading" placeholder="请输入订单号或客户PO搜索" style="width: 100%" @change="handleBatchInboundOrderChange">
                <el-option v-for="item in batchInboundOrders" :key="item.id" :label="`${item.orderNo} - ${item.customerName}${item.customerPo ? ' (' + item.customerPo + ')' : ''}`" :value="item.id" />
              </el-select>
            </el-form-item>

            <el-form-item v-if="pendingPreAllocatedBoxCodes.length > 0" label="待入库箱码">
              <el-table :data="pendingPreAllocatedBoxCodes" style="width: 100%" max-height="200" size="small">
                <el-table-column prop="code" label="箱码" width="180" />
                <el-table-column prop="productCode" label="产品编码" width="120" />
                <el-table-column prop="quantity" label="数量" width="80" />
                <el-table-column prop="batchNo" label="批次号" width="100" />
              </el-table>
              <div style="margin-top: 10px;">
                共 {{ pendingPreAllocatedBoxCodes.length }} 箱，总数量 {{ pendingPreAllocatedTotalQty }}
              </div>
            </el-form-item>

            <el-form-item v-if="batchInboundOrderId && pendingPreAllocatedBoxCodes.length === 0 && !batchInboundOrderSearchLoading">
              <el-empty description="该订单没有待入库的预分配箱码" :image-size="60" />
            </el-form-item>

            <el-form-item v-if="pendingPreAllocatedBoxCodes.length > 0">
              <el-button type="warning" @click="generateBatchInboundQR" :loading="batchInboundLoading">
                生成批量入库二维码
              </el-button>
            </el-form-item>
          </el-form>
        </el-collapse-item>
      </el-collapse>
    </el-card>

    <!-- 批量入库二维码对话框 -->
    <el-dialog v-model="batchInboundDialogVisible" title="批量入库二维码" width="500px">
      <div v-if="batchInboundSession" class="batch-inbound-qr-container">
        <div class="batch-info">
          <el-descriptions :column="2" size="small" border>
            <el-descriptions-item label="订单号">{{ batchInboundSession.salesOrderNo }}</el-descriptions-item>
            <el-descriptions-item label="客户PO">{{ batchInboundSession.customerPo || '-' }}</el-descriptions-item>
            <el-descriptions-item label="产品编码">{{ batchInboundSession.productCode }}</el-descriptions-item>
            <el-descriptions-item label="产品名称">{{ batchInboundSession.productName }}</el-descriptions-item>
            <el-descriptions-item label="箱数">{{ batchInboundSession.boxCount }} 箱</el-descriptions-item>
            <el-descriptions-item label="总数量">{{ batchInboundSession.totalQuantity }}</el-descriptions-item>
          </el-descriptions>
        </div>
        <div class="qr-code-wrapper">
          <img v-if="batchInboundQRCode" :src="batchInboundQRCode" alt="批量入库二维码" class="batch-qr-image" />
          <p class="qr-hint">使用PDA扫描此二维码，可将以上预分配箱码批量入库到直发区</p>
        </div>
      </div>
      <template #footer>
        <el-button @click="batchInboundDialogVisible = false">关闭</el-button>
        <el-button type="primary" @click="printBatchInboundQR">打印二维码</el-button>
      </template>
    </el-dialog>

    <!-- 打印预览对话框 -->
    <el-dialog v-model="printDialogVisible" title="预分配标签预览" width="80%">
      <div v-if="labelData.length > 0" style="margin-bottom: 15px; padding: 10px; background: #f5f7fa; border-radius: 4px;">
        <span style="margin-right: 20px;"><strong>预分配标签:</strong> {{ preAllocatedCount }} 个</span>
        <span v-if="normalCount > 0" style="color: #909399;"><strong>普通标签:</strong> {{ normalCount }} 个</span>
        <span style="margin-left: 20px;"><strong>总计:</strong> {{ labelData.length }} 个</span>
      </div>
      <div class="print-preview">
        <div v-for="(label, index) in labelData" :key="index" class="label-item" :class="{ 'pre-allocated': label.isPreAllocated === true }" :style="previewLabelStyle">
          <div class="label-content" :style="previewContentStyle">
            <div v-if="barcodeSettings.type === 'code128' || barcodeSettings.type === 'both'" class="barcode-img">
              <img v-if="previewBarcodes[label.code]" :src="previewBarcodes[label.code]" alt="barcode" />
            </div>
            <div v-if="label.isPreAllocated === true" class="order-info pre-alloc">
              <span class="pre-tag">预分配</span>
              <span v-if="label.customerPo">PO: {{ label.customerPo }}</span>
            </div>
            <div v-else class="order-info normal-info">
              <span class="normal-tag">普通</span>
              <span>需上架入库</span>
            </div>
            <div v-if="barcodeSettings.type === 'qrcode' || barcodeSettings.type === 'both'" class="qrcode-float-right">
              <img v-if="previewQRCodes[label.code]" :src="previewQRCodes[label.code]" alt="qrcode" :style="{ width: labelStyle.qrcodeSize * 2 + 'px', height: labelStyle.qrcodeSize * 2 + 'px' }" />
            </div>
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
import { ref, computed, watch, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import { getSalesOrderList, getSalesOrderDetail, searchSalesOrderItemsByProduct } from '@/api/salesOrder'
import type { SalesOrderListItem, SalesOrderItem, SalesOrderItemSearchResult } from '@/api/salesOrder'
import { preAllocateLabel, getLabelTemplates, saveLabelTemplate, deleteLabelTemplate, createBatchInboundSession } from '@/api/label'
import type { PreAllocateLabelData, LabelFieldConfig, BarcodeType, LabelTemplateInfo, BatchInboundSession } from '@/api/label'
import { getPreAllocationStockInfo } from '@/api/product'
import { getPreAllocatedBoxCodes, getLatestPreAllocatedBatch } from '@/api/index'
import type { LatestPreAllocatedBatch } from '@/api/index'
import { getBatchInboundUrl } from '@/config'
import QRCode from 'qrcode'
import JsBarcode from 'jsbarcode'

const formRef = ref<FormInstance>()
const loading = ref(false)
const orderSearchLoading = ref(false)
const printDialogVisible = ref(false)
const templateDialogVisible = ref(false)
const saveTemplateDialogVisible = ref(false)
const saveTemplateLoading = ref(false)
const templateTab = ref('list')
const editingTemplateId = ref<number | null>(null)
const batchInboundDialogVisible = ref(false)
const batchInboundLoading = ref(false)
const batchInboundSession = ref<BatchInboundSession | null>(null)
const batchInboundQRCode = ref('')

// 最近一批预分配箱码
const latestBatch = ref<LatestPreAllocatedBatch | null>(null)
const latestBatchLoading = ref(false)

// 手动选择批量入库相关
const batchInboundOrderId = ref<number | null>(null)
const batchInboundOrders = ref<SalesOrderListItem[]>([])
const batchInboundOrderSearchLoading = ref(false)
const pendingPreAllocatedBoxCodes = ref<any[]>([])

const salesOrders = ref<SalesOrderListItem[]>([])
const orderItems = ref<SalesOrderItem[]>([])
const searchedOrderItems = ref<SalesOrderItemSearchResult[]>([])
const itemSearchLoading = ref(false)
const selectedItem = ref<SalesOrderItem | null>(null)

// 显示的订单明细列表：如果选择了订单，显示该订单的明细；否则显示搜索结果
const displayOrderItems = computed(() => {
  if (form.value.salesOrderId && orderItems.value.length > 0) {
    return orderItems.value.map(item => ({ ...item, salesOrderNo: '' }))
  }
  return searchedOrderItems.value
})
const labelData = ref<PreAllocateLabelData[]>([])
const templates = ref<LabelTemplateInfo[]>([])
const previewBarcodes = ref<Record<string, string>>({})
const previewQRCodes = ref<Record<string, string>>({})
const availableStock = ref(0)
const needProductionQty = ref(0)

const newTemplateForm = ref({ name: '', isDefault: false })

const form = ref({
  salesOrderId: null as number | null,
  salesOrderItemId: null as number | null,
  productId: null as number | null,
  quantity: 100,
  quantityPerBox: 100,
  productionDate: new Date().toISOString().split('T')[0],
  allowExcess: false
})

const labelStyle = ref({
  width: 65,
  height: 80,
  fontSize: 14,
  qrcodeSize: 20,
  rotation: 270
})

const qrcodeVariables = [
  { field: 'code', label: '箱码' },
  { field: 'productCode', label: '成品编码' },
  { field: 'productName', label: '成品名称' },
  { field: 'productSpec', label: '规格' },
  { field: 'batchNo', label: '批次号' },
  { field: 'quantity', label: '数量' },
  { field: 'productionDate', label: '生产日期' },
  { field: 'deliveryDate', label: '交货日期' },
  { field: 'salesOrderNo', label: '订单号' },
  { field: 'customerPo', label: '客户PO' },
  { field: 'customerName', label: '客户名称' }
]

const defaultFieldsConfigLocal: LabelFieldConfig[] = [
  { field: 'code', label: '箱码', enabled: true, order: 1 },
  { field: 'productCode', label: '成品编码', enabled: true, order: 2 },
  { field: 'productName', label: '成品名称', enabled: true, order: 3 },
  { field: 'productSpec', label: '规格', enabled: true, order: 4 },
  { field: 'quantity', label: '数量', enabled: true, order: 5 },
  { field: 'batchNo', label: '批次号', enabled: true, order: 6 },
  { field: 'productionDate', label: '生产日期', enabled: true, order: 7 },
  { field: 'deliveryDate', label: '交货日期', enabled: true, order: 8 },
  { field: 'customerName', label: '客户', enabled: false, order: 9 },
  { field: 'salesOrderNo', label: '订单号', enabled: false, order: 10 },
  { field: 'customerPo', label: '客户PO', enabled: false, order: 11 }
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

const generateQRContent = (label: PreAllocateLabelData): string => {
  let content = barcodeSettings.value.qrcodeContent
  content = content.replace(/{code}/g, label.code)
  content = content.replace(/{productCode}/g, label.productCode)
  content = content.replace(/{productName}/g, label.productName)
  content = content.replace(/{productSpec}/g, label.productSpec || '')
  content = content.replace(/{batchNo}/g, label.batchNo)
  content = content.replace(/{quantity}/g, String(label.quantity))
  content = content.replace(/{productionDate}/g, label.productionDate)
  content = content.replace(/{deliveryDate}/g, (label as any).deliveryDate || '')
  content = content.replace(/{salesOrderNo}/g, label.salesOrderNo || '')
  content = content.replace(/{customerPo}/g, label.customerPo || '')
  content = content.replace(/{customerName}/g, label.customerName || '')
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
  return { width: `${previewWidth}px`, height: `${previewWidth * ratio}px`, position: 'relative' as const, overflow: 'hidden', border: '2px solid #ffc107', background: '#fffbeb', borderRadius: '4px' }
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

const remainingQuantity = computed(() => selectedItem.value ? selectedItem.value.quantity - selectedItem.value.shippedQuantity : 0)
const calculatedBoxCount = computed(() => form.value.quantity && form.value.quantityPerBox ? Math.ceil(form.value.quantity / form.value.quantityPerBox) : 0)
const preAllocatedCount = computed(() => labelData.value.filter(l => l.isPreAllocated === true).length)
const normalCount = computed(() => labelData.value.filter(l => l.isPreAllocated === false).length)
const canPrint = computed(() => form.value.salesOrderId && form.value.salesOrderItemId && form.value.quantity > 0 && form.value.quantityPerBox > 0 && form.value.productionDate)
const pendingPreAllocatedTotalQty = computed(() => pendingPreAllocatedBoxCodes.value.reduce((sum, bc) => sum + bc.quantity, 0))

const rules: FormRules = {
  salesOrderId: [{ required: true, message: '请选择销售订单', trigger: 'change' }],
  salesOrderItemId: [{ required: true, message: '请选择订单明细', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入打印总数量', trigger: 'blur' }],
  quantityPerBox: [{ required: true, message: '请输入箱装量', trigger: 'blur' }],
  productionDate: [{ required: true, message: '请选择生产日期', trigger: 'change' }]
}

const searchSalesOrders = async (query: string) => {
  if (!query) { salesOrders.value = []; return }
  orderSearchLoading.value = true
  try {
    const res = await getSalesOrderList({ page: 1, pageSize: 50, orderNo: query })
    salesOrders.value = (res.data.list || []).filter((o: SalesOrderListItem) => o.status === 'pending' || o.status === 'partial')
    if (salesOrders.value.length === 0) {
      const res2 = await getSalesOrderList({ page: 1, pageSize: 50, customerPo: query })
      salesOrders.value = (res2.data.list || []).filter((o: SalesOrderListItem) => o.status === 'pending' || o.status === 'partial')
    }
  } catch (error) { ElMessage.error('搜索销售订单失败') }
  finally { orderSearchLoading.value = false }
}

const handleOrderChange = async (orderId: number) => {
  form.value.salesOrderItemId = null; form.value.productId = null; selectedItem.value = null; orderItems.value = []; searchedOrderItems.value = []
  if (!orderId) return
  try {
    const res = await getSalesOrderDetail(orderId)
    orderItems.value = (res.data.items || []).filter((item: SalesOrderItem) => item.quantity > item.shippedQuantity)
    if (orderItems.value.length === 0) ElMessage.warning('该订单所有明细已发货完成')
  } catch (error) { ElMessage.error('获取订单明细失败') }
}

// 订单明细搜索方法 - 支持按产品编码远程搜索
const searchOrderItems = async (query: string) => {
  // 如果已选择订单，则在本地筛选
  if (form.value.salesOrderId && orderItems.value.length > 0) {
    if (!query) {
      // 不筛选，显示全部
      return
    }
    // 本地筛选不改变 orderItems，只是让 el-select 的 filterable 生效
    return
  }
  
  // 未选择订单时，远程搜索包含该产品的所有订单明细
  if (!query || query.length < 2) {
    searchedOrderItems.value = []
    return
  }
  
  itemSearchLoading.value = true
  try {
    const res = await searchSalesOrderItemsByProduct(query)
    searchedOrderItems.value = res.data || []
  } catch (error) {
    console.error('搜索订单明细失败:', error)
    searchedOrderItems.value = []
  } finally {
    itemSearchLoading.value = false
  }
}

const handleItemChange = async (itemId: number) => {
  // 先从当前订单明细中查找
  let item = orderItems.value.find(i => i.id === itemId)
  
  // 如果没找到，从搜索结果中查找（用户先输入产品编码的情况）
  if (!item) {
    const searchedItem = searchedOrderItems.value.find(i => i.id === itemId)
    if (searchedItem) {
      // 自动填充销售订单
      if (searchedItem.salesOrderId && searchedItem.salesOrderId !== form.value.salesOrderId) {
        form.value.salesOrderId = searchedItem.salesOrderId
        // 加载该订单的明细
        try {
          const res = await getSalesOrderDetail(searchedItem.salesOrderId)
          orderItems.value = (res.data.items || []).filter((i: SalesOrderItem) => i.quantity > i.shippedQuantity)
          // 更新 salesOrders 列表以显示选中的订单
          const orderExists = salesOrders.value.some(o => o.id === searchedItem.salesOrderId)
          if (!orderExists) {
            salesOrders.value = [{
              id: searchedItem.salesOrderId,
              orderNo: searchedItem.salesOrderNo || '',
              customerName: searchedItem.customerName || '',
              customerPo: searchedItem.customerPo || '',
              status: 'pending' as any,
              statusText: '',
              totalAmount: 0,
              remark: '',
              orderDate: '',
              createdBy: '',
              createdAt: '',
              updatedBy: '',
              updatedAt: '',
              customerId: 0
            }, ...salesOrders.value]
          }
        } catch (error) {
          console.error('获取订单明细失败:', error)
        }
      }
      item = searchedItem
    }
  }
  
  if (item) {
    selectedItem.value = item
    form.value.productId = item.productId
    try {
      // 使用新的API获取考虑库存占用的库存信息
      const res = await getPreAllocationStockInfo(itemId)
      const stockInfo = res.data
      availableStock.value = stockInfo.availableStock
      needProductionQty.value = stockInfo.needProductionQty
      // 默认打印数量 = 需要生产数量（而不是待发数量）
      form.value.quantity = stockInfo.needProductionQty > 0 ? stockInfo.needProductionQty : (item.quantity - item.shippedQuantity)
    } catch (error) {
      availableStock.value = 0
      needProductionQty.value = item.quantity - item.shippedQuantity
      form.value.quantity = item.quantity - item.shippedQuantity
    }
  } else {
    selectedItem.value = null
    form.value.productId = null
    availableStock.value = 0
    needProductionQty.value = 0
    form.value.quantity = 0
  }
}

const handleTemplateChange = (templateId: number | null) => {
  if (!templateId) { resetFieldsConfig(); return }
  const template = templates.value.find(t => t.id === templateId)
  if (template) applyTemplate(template)
}

watch(() => form.value.quantity, (newVal) => {
  if (selectedItem.value && !form.value.allowExcess && newVal > needProductionQty.value) {
    form.value.quantity = needProductionQty.value
    ElMessage.warning('打印数量不能超过需要生产数量')
  }
})

watch(() => form.value.allowExcess, (newVal) => {
  if (!newVal && form.value.quantity > needProductionQty.value) form.value.quantity = needProductionQty.value
})

const handlePrint = async () => {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    if (!form.value.productId) { ElMessage.error('请选择订单明细'); return }
    loading.value = true
    try {
      const res = await preAllocateLabel({ productId: form.value.productId, salesOrderId: form.value.salesOrderId!, salesOrderItemId: form.value.salesOrderItemId!, quantity: form.value.quantity, boxCount: calculatedBoxCount.value, quantityPerBox: form.value.quantityPerBox, productionDate: form.value.productionDate + 'T00:00:00Z', allowExcess: form.value.allowExcess })
      if (res.data && res.data.labelData) {
        labelData.value = res.data.labelData
        await generatePreviewBarcodes()
        printDialogVisible.value = true
        ElMessage.success(`成功生成 ${labelData.value.length} 个箱码`)
        // 刷新最近一批预分配箱码
        await loadLatestBatch()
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
    const isPreAlloc = label.isPreAllocated === true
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
      ${isPreAlloc ? `<div class="order-info pre-alloc"><span class="pre-tag">预分配</span>${label.customerPo ? `<span>PO: ${label.customerPo}</span>` : ''}</div>` : `<div class="order-info normal"><span class="normal-tag">普通</span><span>需上架入库</span></div>`}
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
    .order-info { padding: 1px 3px; font-size: ${fontSize}px; border: 1px solid #999; margin-bottom: 1mm; }
    .order-info.pre-alloc { background: #fff3cd; border-color: #ffc107; }
    .order-info.normal { background: #e9ecef; border-color: #6c757d; }
    .pre-tag { background: #ffc107; color: #000; padding: 0 3px; margin-right: 3px; font-weight: bold; }
    .normal-tag { background: #6c757d; color: #fff; padding: 0 3px; margin-right: 3px; font-weight: bold; }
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
  salesOrders.value = []; orderItems.value = []; searchedOrderItems.value = []; selectedItem.value = null; labelData.value = []
  previewBarcodes.value = {}; previewQRCodes.value = {}
}

const getFieldValue = (label: PreAllocateLabelData, field: string): string => {
  const map: Record<string, () => string> = {
    code: () => label.code,
    productCode: () => label.productCode,
    productName: () => label.productName,
    productSpec: () => label.productSpec,
    quantity: () => `${label.quantity} ${label.productUnit}`,
    batchNo: () => label.batchNo,
    productionDate: () => label.productionDate,
    deliveryDate: () => (label as any).deliveryDate || '',
    expiryDate: () => label.expiryDate || '',
    customerName: () => label.customerName || '',
    salesOrderNo: () => label.salesOrderNo || '',
    customerPo: () => label.customerPo || ''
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

// 批量入库相关函数
const searchBatchInboundOrders = async (query: string) => {
  if (!query) { batchInboundOrders.value = []; return }
  batchInboundOrderSearchLoading.value = true
  try {
    const res = await getSalesOrderList({ page: 1, pageSize: 50, orderNo: query })
    batchInboundOrders.value = (res.data.list || []).filter((o: SalesOrderListItem) => o.status === 'pending' || o.status === 'partial')
    if (batchInboundOrders.value.length === 0) {
      const res2 = await getSalesOrderList({ page: 1, pageSize: 50, customerPo: query })
      batchInboundOrders.value = (res2.data.list || []).filter((o: SalesOrderListItem) => o.status === 'pending' || o.status === 'partial')
    }
  } catch (error) { ElMessage.error('搜索销售订单失败') }
  finally { batchInboundOrderSearchLoading.value = false }
}

const handleBatchInboundOrderChange = async (orderId: number) => {
  pendingPreAllocatedBoxCodes.value = []
  if (!orderId) return
  batchInboundOrderSearchLoading.value = true
  try {
    // 查询该订单下待入库的预分配箱码
    const res = await getPreAllocatedBoxCodes({ salesOrderId: orderId, status: 'pending_inbound', page: 1, pageSize: 1000 })
    pendingPreAllocatedBoxCodes.value = res.data.list || []
  } catch (error) {
    ElMessage.error('获取预分配箱码失败')
  } finally {
    batchInboundOrderSearchLoading.value = false
  }
}

const generateBatchInboundQR = async () => {
  if (pendingPreAllocatedBoxCodes.value.length === 0) {
    ElMessage.warning('没有待入库的预分配箱码')
    return
  }
  
  const boxCodes = pendingPreAllocatedBoxCodes.value.map(bc => bc.code)
  batchInboundLoading.value = true
  try {
    const res = await createBatchInboundSession(boxCodes)
    batchInboundSession.value = res.data
    
    // 生成二维码内容：使用URL格式，手机扫描可直接跳转
    // URL配置在 src/config/index.ts 中，上线后修改那里即可
    const qrContent = getBatchInboundUrl(boxCodes)
    batchInboundQRCode.value = await QRCode.toDataURL(qrContent, {
      width: 300,
      margin: 2,
      errorCorrectionLevel: 'M'
    })
    
    batchInboundDialogVisible.value = true
    ElMessage.success('批量入库二维码生成成功')
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '生成批量入库二维码失败')
  } finally {
    batchInboundLoading.value = false
  }
}

// 加载最近一批预分配箱码
const loadLatestBatch = async () => {
  latestBatchLoading.value = true
  try {
    const res = await getLatestPreAllocatedBatch()
    console.log('最近预分配批次API响应:', res)
    // res 是 ApiResponse<LatestPreAllocatedBatch | null>，即 {code, message, data}
    // res.data 是实际的 LatestPreAllocatedBatch 数据
    if (res && res.code === 200 && res.data) {
      latestBatch.value = res.data
      console.log('设置latestBatch:', latestBatch.value)
    } else {
      latestBatch.value = null
      console.log('无预分配批次数据')
    }
  } catch (error) {
    console.error('加载最近预分配批次失败:', error)
    latestBatch.value = null
  } finally {
    latestBatchLoading.value = false
  }
}

// 为最近一批生成批量入库二维码
const generateLatestBatchQR = async () => {
  if (!latestBatch.value || !latestBatch.value.boxCodes || latestBatch.value.boxCodes.length === 0) {
    ElMessage.warning('没有待入库的预分配箱码')
    return
  }
  
  const boxCodes = latestBatch.value.boxCodes.map(bc => bc.code)
  batchInboundLoading.value = true
  try {
    const res = await createBatchInboundSession(boxCodes)
    batchInboundSession.value = res.data
    
    // 生成二维码内容：使用URL格式，手机扫描可直接跳转
    // URL配置在 src/config/index.ts 中，上线后修改那里即可
    const qrContent = getBatchInboundUrl(boxCodes)
    batchInboundQRCode.value = await QRCode.toDataURL(qrContent, {
      width: 300,
      margin: 2,
      errorCorrectionLevel: 'M'
    })
    
    batchInboundDialogVisible.value = true
    ElMessage.success('批量入库二维码生成成功')
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '生成批量入库二维码失败')
  } finally {
    batchInboundLoading.value = false
  }
}

const printBatchInboundQR = () => {
  if (!batchInboundQRCode.value || !batchInboundSession.value) return
  
  const session = batchInboundSession.value
  const htmlContent = `<!DOCTYPE html><html><head><title>批量入库二维码</title><style>
    @page { size: 100mm 100mm; margin: 5mm; }
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body { font-family: Arial, sans-serif; padding: 5mm; }
    .title { text-align: center; font-size: 16px; font-weight: bold; margin-bottom: 5mm; }
    .info { margin-bottom: 3mm; font-size: 12px; }
    .info-row { margin: 2mm 0; }
    .info-label { font-weight: bold; }
    .qr-container { text-align: center; margin: 5mm 0; }
    .qr-container img { width: 60mm; height: 60mm; }
    .hint { text-align: center; font-size: 10px; color: #666; margin-top: 3mm; }
    @media print { body { margin: 0 !important; } }
  </style></head><body>
    <div class="title">预分配批量入库</div>
    <div class="info">
      <div class="info-row"><span class="info-label">订单号：</span>${session.salesOrderNo}</div>
      <div class="info-row"><span class="info-label">客户PO：</span>${session.customerPo || '-'}</div>
      <div class="info-row"><span class="info-label">产品：</span>${session.productCode} - ${session.productName}</div>
      <div class="info-row"><span class="info-label">箱数：</span>${session.boxCount} 箱</div>
      <div class="info-row"><span class="info-label">总数量：</span>${session.totalQuantity}</div>
    </div>
    <div class="qr-container">
      <img src="${batchInboundQRCode.value}" alt="批量入库二维码" />
    </div>
    <div class="hint">使用PDA扫描此二维码，可将以上预分配箱码批量入库到直发区</div>
    <script>window.onload=function(){setTimeout(function(){window.print();},200);};window.onafterprint=function(){window.close();};<\/script>
  </body></html>`
  
  const printWindow = window.open('', '_blank')
  if (!printWindow) { ElMessage.error('无法打开打印窗口'); return }
  printWindow.document.write(htmlContent)
  printWindow.document.close()
  ElMessage.success('打印窗口已打开')
}

onMounted(() => {
  loadTemplates()
  loadLatestBatch()
})
</script>

<style scoped>
.pre-allocate-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.item-info-card {
  margin: 15px 0;
  background: #f5f7fa;
}

.print-preview {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
  max-height: 500px;
  overflow-y: auto;
  padding: 10px;
  background: #f5f5f5;
}

.label-item {
  background: white;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.label-item.pre-allocated {
  border-color: #ffc107 !important;
  background: #fffbeb !important;
}

.label-content {
  font-family: Arial, sans-serif;
}

.barcode-img {
  text-align: center;
  margin-bottom: 4px;
}

.barcode-img img {
  max-width: 100%;
  height: auto;
}

.qrcode-float-right {
  float: right;
  margin: 0 0 4px 4px;
}

.order-info {
  padding: 2px 4px;
  font-size: 11px;
  border: 1px solid #999;
  margin-bottom: 4px;
  clear: both;
}

.order-info.pre-alloc {
  background: #fff3cd;
  border-color: #ffc107;
}

.order-info.normal-info {
  background: #e9ecef;
  border-color: #6c757d;
}

.pre-tag {
  background: #ffc107;
  color: #000;
  padding: 0 3px;
  margin-right: 4px;
  font-weight: bold;
}

.normal-tag {
  background: #6c757d;
  color: #fff;
  padding: 0 3px;
  margin-right: 4px;
  font-weight: bold;
}

.info-row {
  margin: 2px 0;
  line-height: 1.3;
  word-wrap: break-word;
}

.info-row.product-code-row {
  font-weight: bold;
}

.batch-inbound-qr-container {
  text-align: center;
}

.batch-info {
  margin-bottom: 20px;
}

.qr-code-wrapper {
  padding: 20px;
  background: #f5f7fa;
  border-radius: 8px;
}

.batch-qr-image {
  width: 250px;
  height: 250px;
}

.qr-hint {
  margin-top: 15px;
  color: #909399;
  font-size: 14px;
}

.latest-batch-info {
  padding: 10px 0;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 10px;
}
</style>

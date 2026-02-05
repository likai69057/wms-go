<template>
  <el-dialog v-model="visible" title="发货单打印" width="900px" @close="handleClose">
    <!-- 打印设置 -->
    <div class="print-settings">
      <el-form :inline="true" size="small">
        <el-form-item label="纸张大小">
          <el-select v-model="printSettings.paperSize" style="width: 120px">
            <el-option label="A4" value="A4" />
            <el-option label="A5" value="A5" />
          </el-select>
        </el-form-item>
        <el-form-item label="字体大小">
          <el-input-number v-model="printSettings.fontSize" :min="10" :max="16" />
        </el-form-item>
        <el-form-item label="显示拣货记录">
          <el-switch v-model="printSettings.showPickRecords" />
        </el-form-item>
      </el-form>
    </div>

    <!-- 打印预览 -->
    <div class="print-preview">
      <div class="shipping-note-page" :style="pageStyle">
        <!-- 标题 -->
        <div class="shipping-note-header">
          <h2>发货单</h2>
          <div class="header-info">
            <span>打印时间: {{ printTime }}</span>
          </div>
        </div>

        <!-- 基本信息 -->
        <div class="basic-info">
          <table class="info-table">
            <tbody>
              <tr>
                <td class="label">出库单号:</td>
                <td class="value">{{ orderDetail?.orderNo }}</td>
                <td class="label">销售订单:</td>
                <td class="value">{{ orderDetail?.salesOrderNo }}</td>
              </tr>
              <tr>
                <td class="label">客户名称:</td>
                <td class="value">{{ orderDetail?.customerName }}</td>
                <td class="label">出库日期:</td>
                <td class="value">{{ orderDetail?.orderDate }}</td>
              </tr>
              <tr>
                <td class="label">出库时间:</td>
                <td class="value">{{ formatDateTime(orderDetail?.shippedAt) }}</td>
                <td class="label">状态:</td>
                <td class="value">{{ orderDetail?.statusText }}</td>
              </tr>
              <tr v-if="orderDetail?.remark">
                <td class="label">备注:</td>
                <td class="value" colspan="3">{{ orderDetail?.remark }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- 发货明细 -->
        <div class="shipping-items">
          <h3>发货明细</h3>
          <table class="items-table">
            <thead>
              <tr>
                <th style="width: 40px">序号</th>
                <th style="width: 110px">成品编码</th>
                <th>成品名称</th>
                <th style="width: 90px">规格</th>
                <th style="width: 60px">单位</th>
                <th style="width: 80px">需求数量</th>
                <th style="width: 80px">实发数量</th>
                <th style="width: 100px">备注</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(item, index) in orderDetail?.items" :key="item.id">
                <td class="center">{{ index + 1 }}</td>
                <td>{{ item.productCode }}</td>
                <td>{{ item.productName }}</td>
                <td>{{ item.productSpec }}</td>
                <td class="center">{{ item.productUnit }}</td>
                <td class="center">{{ item.quantity }}</td>
                <td class="center highlight">{{ item.pickedQuantity }}</td>
                <td>{{ item.remark }}</td>
              </tr>
            </tbody>
            <tfoot>
              <tr class="total-row">
                <td colspan="5" class="right">合计:</td>
                <td class="center">{{ totalRequired }}</td>
                <td class="center highlight">{{ totalShipped }}</td>
                <td></td>
              </tr>
            </tfoot>
          </table>
        </div>

        <!-- 拣货记录（可选） -->
        <div v-if="printSettings.showPickRecords && orderDetail?.pickRecords?.length" class="pick-records">
          <h3>拣货记录</h3>
          <table class="records-table">
            <thead>
              <tr>
                <th style="width: 40px">序号</th>
                <th style="width: 180px">箱码</th>
                <th style="width: 100px">库位</th>
                <th style="width: 80px">数量</th>
                <th style="width: 80px">操作人</th>
                <th>拣货时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(record, index) in orderDetail?.pickRecords" :key="record.id">
                <td class="center">{{ index + 1 }}</td>
                <td>{{ record.boxCode }}</td>
                <td>{{ record.locationCode }}</td>
                <td class="center">{{ record.quantity }}</td>
                <td class="center">{{ record.operatorName }}</td>
                <td>{{ formatDateTime(record.pickedAt) }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- 签名区域 -->
        <div class="signature-area">
          <div class="signature-item">
            <span class="label">发货人:</span>
            <span class="line"></span>
          </div>
          <div class="signature-item">
            <span class="label">收货人:</span>
            <span class="line"></span>
          </div>
          <div class="signature-item">
            <span class="label">收货日期:</span>
            <span class="line"></span>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <el-button @click="handleClose">关闭</el-button>
      <el-button type="primary" @click="handlePrint" :loading="printing">打印</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { getOutboundOrderDetail, type OutboundOrderDetail } from '@/api/outboundOrder'

const props = defineProps<{
  visible: boolean
  orderId: number | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const visible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const printing = ref(false)
const orderDetail = ref<OutboundOrderDetail | null>(null)

const printSettings = ref({
  paperSize: 'A4',
  fontSize: 12,
  showPickRecords: false
})

const printTime = computed(() => new Date().toLocaleString('zh-CN'))

const pageStyle = computed(() => {
  const sizes: Record<string, { width: string; minHeight: string }> = {
    A4: { width: '210mm', minHeight: '297mm' },
    A5: { width: '148mm', minHeight: '210mm' }
  }
  return {
    ...sizes[printSettings.value.paperSize],
    fontSize: `${printSettings.value.fontSize}px`
  }
})

const totalRequired = computed(() => {
  return orderDetail.value?.items?.reduce((sum, item) => sum + item.quantity, 0) || 0
})

const totalShipped = computed(() => {
  return orderDetail.value?.items?.reduce((sum, item) => sum + item.pickedQuantity, 0) || 0
})

function formatDateTime(dateStr: string | undefined): string {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

async function loadData() {
  if (!props.orderId) return
  try {
    const res = await getOutboundOrderDetail(props.orderId)
    orderDetail.value = res.data
  } catch (error) {
    console.error('加载数据失败:', error)
    ElMessage.error('加载数据失败')
  }
}

function handlePrint() {
  printing.value = true
  
  const pickRecordsHtml = printSettings.value.showPickRecords && orderDetail.value?.pickRecords?.length ? `
    <div class="pick-records">
      <h3>拣货记录</h3>
      <table class="records-table">
        <thead>
          <tr>
            <th style="width:40px">序号</th>
            <th style="width:180px">箱码</th>
            <th style="width:100px">库位</th>
            <th style="width:80px">数量</th>
            <th style="width:80px">操作人</th>
            <th>拣货时间</th>
          </tr>
        </thead>
        <tbody>
          ${orderDetail.value.pickRecords.map((record, index) => `
            <tr>
              <td class="center">${index + 1}</td>
              <td>${record.boxCode}</td>
              <td>${record.locationCode}</td>
              <td class="center">${record.quantity}</td>
              <td class="center">${record.operatorName}</td>
              <td>${formatDateTime(record.pickedAt)}</td>
            </tr>
          `).join('')}
        </tbody>
      </table>
    </div>
  ` : ''

  const printContent = `
    <!DOCTYPE html>
    <html>
    <head>
      <title>发货单 - ${orderDetail.value?.orderNo}</title>
      <style>
        @page { size: ${printSettings.value.paperSize}; margin: 10mm; }
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Microsoft YaHei', sans-serif; font-size: ${printSettings.value.fontSize}px; }
        .shipping-note-page { padding: 5mm; }
        .shipping-note-header { text-align: center; margin-bottom: 10px; border-bottom: 2px solid #000; padding-bottom: 10px; }
        .shipping-note-header h2 { margin: 0 0 5px 0; font-size: 18px; }
        .header-info { font-size: 11px; color: #666; }
        .basic-info { margin-bottom: 15px; }
        .info-table { width: 100%; border-collapse: collapse; }
        .info-table td { padding: 5px 8px; border: 1px solid #ddd; }
        .info-table .label { width: 80px; background: #f5f5f5; font-weight: bold; }
        .info-table .value { min-width: 120px; }
        .shipping-items h3, .pick-records h3 { font-size: 14px; margin-bottom: 8px; border-bottom: 1px solid #333; padding-bottom: 3px; }
        .items-table, .records-table { width: 100%; border-collapse: collapse; margin-bottom: 15px; }
        .items-table th, .items-table td, .records-table th, .records-table td { border: 1px solid #333; padding: 5px 4px; text-align: left; }
        .items-table th, .records-table th { background: #f0f0f0; font-weight: bold; text-align: center; }
        .center { text-align: center; }
        .right { text-align: right; }
        .highlight { font-weight: bold; color: #409eff; }
        .total-row { background: #fafafa; font-weight: bold; }
        .signature-area { display: flex; justify-content: space-between; margin-top: 20px; padding-top: 15px; border-top: 1px dashed #999; }
        .signature-item { display: flex; align-items: center; }
        .signature-item .label { margin-right: 10px; }
        .signature-item .line { width: 100px; border-bottom: 1px solid #333; }
        @media print { body { -webkit-print-color-adjust: exact; print-color-adjust: exact; } }
      </style>
    </head>
    <body>
      <div class="shipping-note-page">
        <div class="shipping-note-header">
          <h2>发货单</h2>
          <div class="header-info">打印时间: ${printTime.value}</div>
        </div>
        <div class="basic-info">
          <table class="info-table">
            <tbody>
            <tr>
              <td class="label">出库单号:</td>
              <td class="value">${orderDetail.value?.orderNo || ''}</td>
              <td class="label">销售订单:</td>
              <td class="value">${orderDetail.value?.salesOrderNo || ''}</td>
            </tr>
            <tr>
              <td class="label">客户名称:</td>
              <td class="value">${orderDetail.value?.customerName || ''}</td>
              <td class="label">出库日期:</td>
              <td class="value">${orderDetail.value?.orderDate || ''}</td>
            </tr>
            <tr>
              <td class="label">出库时间:</td>
              <td class="value">${formatDateTime(orderDetail.value?.shippedAt)}</td>
              <td class="label">状态:</td>
              <td class="value">${orderDetail.value?.statusText || ''}</td>
            </tr>
            ${orderDetail.value?.remark ? `<tr><td class="label">备注:</td><td class="value" colspan="3">${orderDetail.value.remark}</td></tr>` : ''}
            </tbody>
          </table>
        </div>
        <div class="shipping-items">
          <h3>发货明细</h3>
          <table class="items-table">
            <thead>
              <tr>
                <th style="width:40px">序号</th>
                <th style="width:110px">成品编码</th>
                <th>成品名称</th>
                <th style="width:90px">规格</th>
                <th style="width:60px">单位</th>
                <th style="width:80px">需求数量</th>
                <th style="width:80px">实发数量</th>
                <th style="width:100px">备注</th>
              </tr>
            </thead>
            <tbody>
              ${(orderDetail.value?.items || []).map((item, index) => `
                <tr>
                  <td class="center">${index + 1}</td>
                  <td>${item.productCode}</td>
                  <td>${item.productName}</td>
                  <td>${item.productSpec}</td>
                  <td class="center">${item.productUnit}</td>
                  <td class="center">${item.quantity}</td>
                  <td class="center highlight">${item.pickedQuantity}</td>
                  <td>${item.remark || ''}</td>
                </tr>
              `).join('')}
            </tbody>
            <tfoot>
              <tr class="total-row">
                <td colspan="5" class="right">合计:</td>
                <td class="center">${totalRequired.value}</td>
                <td class="center highlight">${totalShipped.value}</td>
                <td></td>
              </tr>
            </tfoot>
          </table>
        </div>
        ${pickRecordsHtml}
        <div class="signature-area">
          <div class="signature-item"><span class="label">发货人:</span><span class="line"></span></div>
          <div class="signature-item"><span class="label">收货人:</span><span class="line"></span></div>
          <div class="signature-item"><span class="label">收货日期:</span><span class="line"></span></div>
        </div>
      </div>
      <script>window.onload=function(){setTimeout(function(){window.print();},200);window.onafterprint=function(){window.close();};};<\/script>
    </body>
    </html>
  `
  
  const printWindow = window.open('', '_blank')
  if (!printWindow) {
    ElMessage.error('无法打开打印窗口，请检查浏览器设置')
    printing.value = false
    return
  }
  
  printWindow.document.write(printContent)
  printWindow.document.close()
  printing.value = false
}

function handleClose() {
  visible.value = false
}

watch(() => props.visible, (val) => {
  if (val && props.orderId) {
    loadData()
  }
})
</script>

<style scoped>
.print-settings {
  margin-bottom: 15px;
  padding: 10px;
  background: #f5f7fa;
  border-radius: 4px;
}

.print-preview {
  max-height: 500px;
  overflow-y: auto;
  border: 1px solid #ddd;
  background: #fff;
}

.shipping-note-page {
  padding: 15px;
  margin: 0 auto;
  background: #fff;
  box-shadow: 0 0 10px rgba(0,0,0,0.1);
}

.shipping-note-header {
  text-align: center;
  margin-bottom: 15px;
  border-bottom: 2px solid #333;
  padding-bottom: 10px;
}

.shipping-note-header h2 {
  margin: 0 0 5px 0;
}

.header-info {
  font-size: 12px;
  color: #666;
}

.basic-info {
  margin-bottom: 20px;
}

.info-table {
  width: 100%;
  border-collapse: collapse;
}

.info-table td {
  padding: 8px 10px;
  border: 1px solid #ddd;
}

.info-table .label {
  width: 90px;
  background: #f5f5f5;
  font-weight: bold;
}

.shipping-items h3,
.pick-records h3 {
  font-size: 14px;
  margin-bottom: 10px;
  border-bottom: 1px solid #333;
  padding-bottom: 5px;
}

.items-table,
.records-table {
  width: 100%;
  border-collapse: collapse;
  margin-bottom: 15px;
}

.items-table th,
.items-table td,
.records-table th,
.records-table td {
  border: 1px solid #333;
  padding: 6px 8px;
  text-align: left;
}

.items-table th,
.records-table th {
  background: #f0f0f0;
  font-weight: bold;
  text-align: center;
}

.center {
  text-align: center;
}

.right {
  text-align: right;
}

.highlight {
  font-weight: bold;
  color: #409eff;
}

.total-row {
  background: #fafafa;
  font-weight: bold;
}

.pick-records {
  margin-top: 20px;
}

.signature-area {
  display: flex;
  justify-content: space-between;
  margin-top: 25px;
  padding-top: 15px;
  border-top: 1px dashed #999;
}

.signature-item {
  display: flex;
  align-items: center;
}

.signature-item .label {
  margin-right: 10px;
}

.signature-item .line {
  width: 100px;
  border-bottom: 1px solid #333;
}
</style>

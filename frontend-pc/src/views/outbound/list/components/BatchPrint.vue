<template>
  <el-dialog v-model="visible" title="批量打印" width="700px" @close="handleClose">
    <el-alert
      v-if="orders.length === 0"
      title="请先选择要打印的出库单"
      type="warning"
      :closable="false"
      show-icon
    />

    <template v-else>
      <!-- 打印类型选择 -->
      <div class="print-type-section">
        <el-form :inline="true" size="default">
          <el-form-item label="打印类型">
            <el-radio-group v-model="printType">
              <el-radio-button value="pickList">拣货单</el-radio-button>
              <el-radio-button value="shippingNote">发货单</el-radio-button>
            </el-radio-group>
          </el-form-item>
        </el-form>
      </div>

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
          <el-form-item v-if="printType === 'pickList'" label="显示推荐箱码">
            <el-switch v-model="printSettings.showRecommendedBoxCodes" />
          </el-form-item>
          <el-form-item v-if="printType === 'shippingNote'" label="显示拣货记录">
            <el-switch v-model="printSettings.showPickRecords" />
          </el-form-item>
        </el-form>
      </div>

      <!-- 待打印列表 -->
      <div class="order-list">
        <h4>待打印出库单 ({{ filteredOrders.length }})</h4>
        <el-table :data="filteredOrders" border size="small" max-height="300">
          <el-table-column prop="orderNo" label="出库单号" width="160" />
          <el-table-column prop="salesOrderNo" label="销售订单" width="160" />
          <el-table-column prop="customerName" label="客户" />
          <el-table-column prop="statusText" label="状态" width="80" align="center">
            <template #default="{ row }">
              <el-tag :type="getStatusType(row.status)" size="small">{{ row.statusText }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="可打印" width="80" align="center">
            <template #default="{ row }">
              <el-icon v-if="canPrint(row)" color="#67c23a"><Check /></el-icon>
              <el-icon v-else color="#f56c6c"><Close /></el-icon>
            </template>
          </el-table-column>
        </el-table>
        <div v-if="invalidOrders.length > 0" class="invalid-tip">
          <el-alert
            :title="`${invalidOrders.length} 个出库单状态不符合打印条件，将被跳过`"
            type="info"
            :closable="false"
            show-icon
          />
        </div>
      </div>
    </template>

    <template #footer>
      <el-button @click="handleClose">关闭</el-button>
      <el-button 
        type="primary" 
        @click="handleBatchPrint" 
        :loading="printing"
        :disabled="filteredOrders.length === 0"
      >
        批量打印 ({{ filteredOrders.length }})
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Check, Close } from '@element-plus/icons-vue'
import { getOutboundOrderDetail, getPickTasks, type OutboundOrderListItem, type OutboundOrderDetail, type PickTask } from '@/api/outboundOrder'

const props = defineProps<{
  visible: boolean
  orders: OutboundOrderListItem[]
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const visible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const printing = ref(false)
const printType = ref<'pickList' | 'shippingNote'>('pickList')

const printSettings = ref({
  paperSize: 'A4',
  fontSize: 12,
  showRecommendedBoxCodes: true,
  showPickRecords: false
})

// 根据打印类型过滤可打印的订单
const filteredOrders = computed(() => {
  return props.orders.filter(order => canPrint(order))
})

const invalidOrders = computed(() => {
  return props.orders.filter(order => !canPrint(order))
})

function canPrint(order: OutboundOrderListItem): boolean {
  if (printType.value === 'pickList') {
    return ['pending', 'picking', 'picked'].includes(order.status)
  } else {
    return ['shipped'].includes(order.status)
  }
}

function getStatusType(status: string): string {
  const map: Record<string, string> = {
    draft: 'info',
    pending: 'warning',
    picking: 'primary',
    picked: 'success',
    shipped: '',
    cancelled: 'danger'
  }
  return map[status] || 'info'
}

async function handleBatchPrint() {
  if (filteredOrders.value.length === 0) {
    ElMessage.warning('没有可打印的出库单')
    return
  }

  printing.value = true
  
  try {
    // 加载所有订单数据
    const orderDataList: { detail: OutboundOrderDetail; tasks?: PickTask[] }[] = []
    
    for (const order of filteredOrders.value) {
      const detailRes = await getOutboundOrderDetail(order.id)
      const data: { detail: OutboundOrderDetail; tasks?: PickTask[] } = { detail: detailRes.data }
      
      if (printType.value === 'pickList') {
        const tasksRes = await getPickTasks(order.id)
        data.tasks = tasksRes.data || []
      }
      
      orderDataList.push(data)
    }

    // 生成打印内容
    const printTime = new Date().toLocaleString('zh-CN')
    let pagesHtml = ''

    for (let i = 0; i < orderDataList.length; i++) {
      const { detail, tasks } = orderDataList[i]
      const pageBreak = i > 0 ? 'page-break-before: always;' : ''
      
      if (printType.value === 'pickList') {
        pagesHtml += generatePickListPage(detail, tasks || [], printTime, pageBreak)
      } else {
        pagesHtml += generateShippingNotePage(detail, printTime, pageBreak)
      }
    }

    const printContent = `
      <!DOCTYPE html>
      <html>
      <head>
        <title>批量打印 - ${printType.value === 'pickList' ? '拣货单' : '发货单'}</title>
        <style>
          @page { size: ${printSettings.value.paperSize}; margin: 10mm; }
          * { margin: 0; padding: 0; box-sizing: border-box; }
          body { font-family: 'Microsoft YaHei', sans-serif; font-size: ${printSettings.value.fontSize}px; }
          .print-page { padding: 5mm; }
          .page-header { text-align: center; margin-bottom: 10px; border-bottom: 2px solid #000; padding-bottom: 10px; }
          .page-header h2 { margin: 0 0 5px 0; font-size: 18px; }
          .header-info { font-size: 11px; color: #666; }
          .basic-info { margin-bottom: 15px; }
          .info-table { width: 100%; border-collapse: collapse; }
          .info-table td { padding: 5px 8px; border: 1px solid #ddd; }
          .info-table .label { width: 80px; background: #f5f5f5; font-weight: bold; }
          .info-table .value { min-width: 120px; }
          .items-section h3, .records-section h3 { font-size: 14px; margin-bottom: 8px; border-bottom: 1px solid #333; padding-bottom: 3px; }
          .items-table, .records-table { width: 100%; border-collapse: collapse; margin-bottom: 15px; }
          .items-table th, .items-table td, .records-table th, .records-table td { border: 1px solid #333; padding: 5px 4px; text-align: left; }
          .items-table th, .records-table th { background: #f0f0f0; font-weight: bold; text-align: center; }
          .center { text-align: center; }
          .right { text-align: right; }
          .highlight { font-weight: bold; color: #409eff; }
          .total-row { background: #fafafa; font-weight: bold; }
          .recommended-locations { font-size: 10px; }
          .location-item { margin: 1px 0; }
          .input-cell { background: #fafafa; }
          .signature-area { display: flex; justify-content: space-between; margin-top: 20px; padding-top: 15px; border-top: 1px dashed #999; }
          .signature-item { display: flex; align-items: center; }
          .signature-item .label { margin-right: 10px; }
          .signature-item .line { width: 100px; border-bottom: 1px solid #333; }
          @media print { body { -webkit-print-color-adjust: exact; print-color-adjust: exact; } }
        </style>
      </head>
      <body>
        ${pagesHtml}
        <script>window.onload=function(){setTimeout(function(){window.print();},200);window.onafterprint=function(){window.close();};};<\/script>
      </body>
      </html>
    `

    const printWindow = window.open('', '_blank')
    if (!printWindow) {
      ElMessage.error('无法打开打印窗口，请检查浏览器设置')
      return
    }

    printWindow.document.write(printContent)
    printWindow.document.close()
    ElMessage.success(`已生成 ${orderDataList.length} 个${printType.value === 'pickList' ? '拣货单' : '发货单'}`)
  } catch (error) {
    console.error('批量打印失败:', error)
    ElMessage.error('批量打印失败')
  } finally {
    printing.value = false
  }
}

function generatePickListPage(detail: OutboundOrderDetail, tasks: PickTask[], printTime: string, pageBreak: string): string {
  const getProductSpec = (productId: number) => detail.items.find(i => i.productId === productId)?.productSpec || ''
  const getProductUnit = (productId: number) => detail.items.find(i => i.productId === productId)?.productUnit || ''

  return `
    <div class="print-page" style="${pageBreak}">
      <div class="page-header">
        <h2>拣货单</h2>
        <div class="header-info">打印时间: ${printTime}</div>
      </div>
      <div class="basic-info">
        <table class="info-table">
          <tr>
            <td class="label">出库单号:</td>
            <td class="value">${detail.orderNo}</td>
            <td class="label">销售订单:</td>
            <td class="value">${detail.salesOrderNo}</td>
          </tr>
          <tr>
            <td class="label">客户名称:</td>
            <td class="value">${detail.customerName}</td>
            <td class="label">出库日期:</td>
            <td class="value">${detail.orderDate}</td>
          </tr>
          ${detail.remark ? `<tr><td class="label">备注:</td><td class="value" colspan="3">${detail.remark}</td></tr>` : ''}
        </table>
      </div>
      <div class="items-section">
        <h3>拣货明细</h3>
        <table class="items-table">
          <thead>
            <tr>
              <th style="width:40px">序号</th>
              <th style="width:100px">成品编码</th>
              <th>成品名称</th>
              <th style="width:80px">规格</th>
              <th style="width:60px">单位</th>
              <th style="width:70px">需求数量</th>
              <th style="width:70px">已拣数量</th>
              ${printSettings.value.showRecommendedBoxCodes ? '<th style="width:180px">推荐库位</th>' : ''}
              <th style="width:70px">实拣数量</th>
              <th style="width:60px">确认</th>
            </tr>
          </thead>
          <tbody>
            ${tasks.map((item, index) => `
              <tr>
                <td class="center">${index + 1}</td>
                <td>${item.productCode}</td>
                <td>${item.productName}</td>
                <td>${getProductSpec(item.productId)}</td>
                <td class="center">${getProductUnit(item.productId)}</td>
                <td class="center">${item.requiredQty}</td>
                <td class="center">${item.pickedQty}</td>
                ${printSettings.value.showRecommendedBoxCodes ? `
                  <td class="recommended-locations">
                    ${(item.recommendedBoxes || []).slice(0, 3).map((box: { locationCode: string; quantity: number }) => 
                      `<div class="location-item">${box.locationCode} (${box.quantity})</div>`
                    ).join('')}
                  </td>
                ` : ''}
                <td class="input-cell"></td>
                <td class="input-cell"></td>
              </tr>
            `).join('')}
          </tbody>
        </table>
      </div>
      <div class="signature-area">
        <div class="signature-item"><span class="label">拣货人:</span><span class="line"></span></div>
        <div class="signature-item"><span class="label">复核人:</span><span class="line"></span></div>
        <div class="signature-item"><span class="label">拣货日期:</span><span class="line"></span></div>
      </div>
    </div>
  `
}

function generateShippingNotePage(detail: OutboundOrderDetail, printTime: string, pageBreak: string): string {
  const totalRequired = detail.items.reduce((sum, item) => sum + item.quantity, 0)
  const totalShipped = detail.items.reduce((sum, item) => sum + item.pickedQuantity, 0)
  const formatDateTime = (dateStr: string | undefined) => dateStr ? new Date(dateStr).toLocaleString('zh-CN') : '-'

  const pickRecordsHtml = printSettings.value.showPickRecords && detail.pickRecords?.length ? `
    <div class="records-section">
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
          ${detail.pickRecords.map((record, index) => `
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

  return `
    <div class="print-page" style="${pageBreak}">
      <div class="page-header">
        <h2>发货单</h2>
        <div class="header-info">打印时间: ${printTime}</div>
      </div>
      <div class="basic-info">
        <table class="info-table">
          <tr>
            <td class="label">出库单号:</td>
            <td class="value">${detail.orderNo}</td>
            <td class="label">销售订单:</td>
            <td class="value">${detail.salesOrderNo}</td>
          </tr>
          <tr>
            <td class="label">客户名称:</td>
            <td class="value">${detail.customerName}</td>
            <td class="label">出库日期:</td>
            <td class="value">${detail.orderDate}</td>
          </tr>
          <tr>
            <td class="label">出库时间:</td>
            <td class="value">${formatDateTime(detail.shippedAt)}</td>
            <td class="label">状态:</td>
            <td class="value">${detail.statusText}</td>
          </tr>
          ${detail.remark ? `<tr><td class="label">备注:</td><td class="value" colspan="3">${detail.remark}</td></tr>` : ''}
        </table>
      </div>
      <div class="items-section">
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
            ${detail.items.map((item, index) => `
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
              <td class="center">${totalRequired}</td>
              <td class="center highlight">${totalShipped}</td>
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
  `
}

function handleClose() {
  visible.value = false
}

watch(() => props.visible, (val) => {
  if (val) {
    // 根据选中订单的状态自动选择打印类型
    const hasShipped = props.orders.some(o => o.status === 'shipped')
    const hasPending = props.orders.some(o => ['pending', 'picking', 'picked'].includes(o.status))
    
    if (hasShipped && !hasPending) {
      printType.value = 'shippingNote'
    } else {
      printType.value = 'pickList'
    }
  }
})
</script>

<style scoped>
.print-type-section {
  margin-bottom: 15px;
}

.print-settings {
  margin-bottom: 15px;
  padding: 10px;
  background: #f5f7fa;
  border-radius: 4px;
}

.order-list {
  margin-top: 15px;
}

.order-list h4 {
  margin-bottom: 10px;
  font-size: 14px;
}

.invalid-tip {
  margin-top: 10px;
}
</style>

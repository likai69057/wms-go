<template>
  <el-dialog v-model="dialogVisible" title="打印箱码标签" width="1200px">
    <div v-loading="loading">
      <div class="toolbar">
        <el-button type="primary" icon="Printer" @click="handlePrintAll">打印全部</el-button>
        <el-button type="success" icon="Select" @click="handlePrintSelected">打印选中</el-button>
        <span class="tip">提示：选中需要打印的箱码，点击"打印选中"按钮</span>
      </div>

      <el-table
        ref="tableRef"
        :data="boxCodeList"
        border
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="code" label="箱码" width="200" />
        <el-table-column prop="productCode" label="成品编码" width="150" />
        <el-table-column prop="productName" label="成品名称" min-width="200" />
        <el-table-column prop="quantity" label="数量" width="80" />
        <el-table-column prop="batchNo" label="批次号" width="120" />
        <el-table-column prop="productionDate" label="生产日期" width="120" />
        <el-table-column prop="expiryDate" label="过期日期" width="120">
          <template #default="{ row }">
            {{ row.expiryDate || '-' }}
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 打印内容（隐藏） -->
    <div v-if="printData.length > 0" class="print-container">
      <div id="print-content" class="print-content">
        <div v-for="(box, index) in printData" :key="index" class="box-label">
          <div class="label-header">
            <h2>箱码标签</h2>
          </div>
          <div class="label-body">
            <div class="barcode-section">
              <canvas :id="`barcode-${index}`" class="barcode-canvas"></canvas>
              <div class="barcode-text">{{ box.code }}</div>
            </div>
            <div class="info-section">
              <div class="info-row">
                <span class="label">成品编码：</span>
                <span class="value">{{ box.productCode }}</span>
              </div>
              <div class="info-row">
                <span class="label">成品名称：</span>
                <span class="value">{{ box.productName }}</span>
              </div>
              <div class="info-row">
                <span class="label">规格：</span>
                <span class="value">{{ box.productSpec || '-' }}</span>
              </div>
              <div class="info-row">
                <span class="label">数量：</span>
                <span class="value">{{ box.quantity }} {{ box.productUnit }}</span>
              </div>
              <div class="info-row">
                <span class="label">批次号：</span>
                <span class="value">{{ box.batchNo }}</span>
              </div>
              <div class="info-row">
                <span class="label">生产日期：</span>
                <span class="value">{{ box.productionDate }}</span>
              </div>
              <div class="info-row">
                <span class="label">过期日期：</span>
                <span class="value">{{ box.expiryDate || '-' }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <el-button @click="dialogVisible = false">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import JsBarcode from 'jsbarcode'
import { getBoxCodeList, type BoxCode } from '@/api/inboundOrder'

// Props
const props = defineProps<{
  visible: boolean
  orderId: number | null
}>()

// Emits
const emit = defineEmits<{
  'update:visible': [value: boolean]
}>()

// 对话框显示状态
const dialogVisible = computed({
  get: () => props.visible,
  set: (value) => emit('update:visible', value)
})

// 数据
const loading = ref(false)
const boxCodeList = ref<BoxCode[]>([])
const selectedBoxCodes = ref<BoxCode[]>([])
const printData = ref<BoxCode[]>([])
// @ts-ignore - reserved for future use
const _tableRef = ref()

// 选择变化
function handleSelectionChange(selection: BoxCode[]) {
  selectedBoxCodes.value = selection
}

// 打印全部
async function handlePrintAll() {
  if (boxCodeList.value.length === 0) {
    ElMessage.warning('没有可打印的箱码')
    return
  }
  await doPrint(boxCodeList.value)
}

// 打印选中
async function handlePrintSelected() {
  if (selectedBoxCodes.value.length === 0) {
    ElMessage.warning('请先选择要打印的箱码')
    return
  }
  await doPrint(selectedBoxCodes.value)
}

// 执行打印
async function doPrint(data: BoxCode[]) {
  printData.value = data
  
  await nextTick()
  
  // 生成条码
  data.forEach((box, index) => {
    const canvas = document.getElementById(`barcode-${index}`)
    if (canvas) {
      try {
        JsBarcode(canvas, box.code, {
          format: 'CODE128',
          width: 2,
          height: 60,
          displayValue: false
        })
      } catch (error) {
        console.error('生成条码失败:', error)
      }
    }
  })
  
  await nextTick()
  
  // 打印
  const printContent = document.getElementById('print-content')
  if (printContent) {
    const printWindow = window.open('', '_blank')
    if (printWindow) {
      printWindow.document.write(`
        <html>
          <head>
            <title>打印箱码标签</title>
            <style>
              * { margin: 0; padding: 0; box-sizing: border-box; }
              body { font-family: 'Microsoft YaHei', Arial, sans-serif; }
              .box-label {
                width: 100mm;
                height: 60mm;
                border: 1px solid #000;
                padding: 5mm;
                page-break-after: always;
                display: flex;
                flex-direction: column;
              }
              .label-header { text-align: center; margin-bottom: 3mm; border-bottom: 2px solid #000; padding-bottom: 2mm; }
              .label-header h2 { font-size: 18px; }
              .label-body { display: flex; gap: 5mm; flex: 1; }
              .barcode-section { flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; }
              .barcode-canvas { max-width: 100%; }
              .barcode-text { font-size: 12px; font-weight: bold; margin-top: 2mm; }
              .info-section { flex: 1; }
              .info-row { display: flex; margin-bottom: 2mm; font-size: 11px; }
              .info-row .label { font-weight: bold; width: 60px; flex-shrink: 0; }
              .info-row .value { flex: 1; }
              @media print {
                .box-label { page-break-after: always; }
                .box-label:last-child { page-break-after: auto; }
              }
            </style>
          </head>
          <body>
            ${printContent.innerHTML}
          </body>
        </html>
      `)
      printWindow.document.close()
      printWindow.focus()
      setTimeout(() => {
        printWindow.print()
        printWindow.close()
      }, 250)
      
      ElMessage.success('打印任务已发送')
    }
  }
  
  // 清空打印数据
  setTimeout(() => {
    printData.value = []
  }, 1000)
}

// 加载箱码列表
async function loadBoxCodeList() {
  if (!props.orderId) return

  loading.value = true
  try {
    const res = await getBoxCodeList(props.orderId)
    boxCodeList.value = res.data || []
  } catch (error) {
    console.error('加载箱码列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 监听对话框打开
watch(
  () => props.visible,
  (visible) => {
    if (visible && props.orderId) {
      loadBoxCodeList()
    } else {
      boxCodeList.value = []
      selectedBoxCodes.value = []
      printData.value = []
    }
  }
)
</script>

<style scoped>
.toolbar {
  margin-bottom: 16px;
  display: flex;
  align-items: center;
  gap: 10px;
}

.tip {
  color: #909399;
  font-size: 14px;
  margin-left: 10px;
}

.print-container {
  position: fixed;
  left: -9999px;
  top: 0;
  z-index: -1;
}

.print-content {
  background: #fff;
}

.box-label {
  width: 100mm;
  height: 60mm;
  border: 1px solid #000;
  padding: 5mm;
  margin-bottom: 5mm;
  display: flex;
  flex-direction: column;
  background: #fff;
}

.label-header {
  text-align: center;
  margin-bottom: 3mm;
  border-bottom: 2px solid #000;
  padding-bottom: 2mm;
}

.label-header h2 {
  font-size: 18px;
  margin: 0;
}

.label-body {
  display: flex;
  gap: 5mm;
  flex: 1;
}

.barcode-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.barcode-canvas {
  max-width: 100%;
}

.barcode-text {
  font-size: 12px;
  font-weight: bold;
  margin-top: 2mm;
}

.info-section {
  flex: 1;
}

.info-row {
  display: flex;
  margin-bottom: 2mm;
  font-size: 11px;
}

.info-row .label {
  font-weight: bold;
  width: 60px;
  flex-shrink: 0;
}

.info-row .value {
  flex: 1;
}
</style>


<template>
  <div class="split-page">
    <van-nav-bar
      title="扫码拆箱"
      left-arrow
      @click-left="router.back()"
    />
    
    <div class="scan-content">
      <!-- 扫码输入 -->
      <van-cell-group inset title="扫码">
        <van-field
          v-model="scanCode"
          placeholder="扫描箱码"
          clearable
          @keyup.enter="handleScan"
        >
          <template #button>
            <van-button size="small" type="primary" @click="handleScan">
              确认
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 箱码信息 -->
      <van-cell-group inset title="箱码信息" v-if="currentBoxCode">
        <van-cell title="箱码" :value="currentBoxCode.boxCode" />
        <van-cell title="成品" :value="currentBoxCode.productName" />
        <van-cell title="规格" :value="currentBoxCode.productSpec" />
        <van-cell title="当前数量" :value="currentBoxCode.quantity" />
        <van-cell title="库位" :value="currentBoxCode.locationCode" />
      </van-cell-group>
      
      <!-- 拆箱操作 -->
      <van-cell-group inset title="拆箱操作" v-if="currentBoxCode">
        <van-field
          v-model.number="splitQty"
          type="digit"
          label="拆出数量"
          :placeholder="`最大可拆: ${currentBoxCode.quantity - 1}`"
        />
        <div class="action-buttons">
          <van-button type="primary" block @click="confirmSplit" :disabled="!canSplit">
            确认拆箱
          </van-button>
        </div>
      </van-cell-group>
      
      <!-- 拆箱记录（带打印按钮） -->
      <van-cell-group inset title="拆箱记录" v-if="splitRecords.length > 0">
        <div v-for="(record, index) in splitRecords" :key="index" class="split-record">
          <van-cell
            :title="record.originalCode"
            :label="`新箱码: ${record.newCode}`"
            :value="`拆出: ${record.splitQty}`"
          />
          <div class="record-actions" v-if="record.labelData">
            <van-button 
              size="small" 
              type="success" 
              icon="printer-o"
              @click="printLabel(record)"
            >
              打印标签
            </van-button>
          </div>
        </div>
      </van-cell-group>
    </div>

    <!-- 打印预览弹窗 -->
    <van-popup v-model:show="showPrintPopup" position="bottom" :style="{ height: '80%' }">
      <div class="print-preview">
        <div class="print-header">
          <span>标签预览</span>
          <van-icon name="cross" @click="showPrintPopup = false" />
        </div>
        <div class="print-content" v-if="currentPrintLabel">
          <div class="label-preview">
            <div class="label-row">
              <span class="label-title">箱码:</span>
              <span class="label-value barcode">{{ currentPrintLabel.code }}</span>
            </div>
            <div class="label-row">
              <span class="label-title">成品编码:</span>
              <span class="label-value">{{ currentPrintLabel.productCode }}</span>
            </div>
            <div class="label-row">
              <span class="label-title">成品名称:</span>
              <span class="label-value">{{ currentPrintLabel.productName }}</span>
            </div>
            <div class="label-row">
              <span class="label-title">规格:</span>
              <span class="label-value">{{ currentPrintLabel.productSpec }}</span>
            </div>
            <div class="label-row">
              <span class="label-title">数量:</span>
              <span class="label-value highlight">{{ currentPrintLabel.quantity }} {{ currentPrintLabel.productUnit }}</span>
            </div>
            <div class="label-row">
              <span class="label-title">批次号:</span>
              <span class="label-value">{{ currentPrintLabel.batchNo }}</span>
            </div>
            <div class="label-row">
              <span class="label-title">生产日期:</span>
              <span class="label-value">{{ currentPrintLabel.productionDate }}</span>
            </div>
            <div class="label-row" v-if="currentPrintLabel.expiryDate">
              <span class="label-title">有效期至:</span>
              <span class="label-value">{{ currentPrintLabel.expiryDate }}</span>
            </div>
          </div>
        </div>
        <div class="print-actions">
          <van-button type="primary" block @click="doPrint">
            确认打印
          </van-button>
          <van-button block @click="showPrintPopup = false" style="margin-top: 10px;">
            取消
          </van-button>
        </div>
      </div>
    </van-popup>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { scanBoxCode, split, type BoxCodeInfo, type BoxCodeLabelData } from '@/api/pda'
import { addOfflineOperation } from '@/utils'
import { updateOfflineCount } from '@/utils/sync'
import { scanSuccess, scanError } from '@/utils/feedback'

const router = useRouter()

const scanCode = ref('')
const currentBoxCode = ref<BoxCodeInfo | null>(null)
const splitQty = ref(0)
const splitRecords = ref<Array<{
  originalCode: string
  newCode: string
  splitQty: number
  labelData?: BoxCodeLabelData
}>>([])

// 打印相关
const showPrintPopup = ref(false)
const currentPrintLabel = ref<BoxCodeLabelData | null>(null)

const canSplit = computed(() => {
  return currentBoxCode.value && 
         splitQty.value > 0 && 
         splitQty.value < currentBoxCode.value.quantity
})

async function handleScan() {
  if (!scanCode.value.trim()) {
    return
  }
  
  const code = scanCode.value.trim()
  scanCode.value = ''
  
  try {
    const res = await scanBoxCode(code)
    currentBoxCode.value = res.data
    splitQty.value = 0
    scanSuccess('扫码成功')
  } catch (error) {
    scanError('箱码不存在')
    showToast({
      message: '箱码不存在',
      type: 'fail'
    })
  }
}

async function confirmSplit() {
  if (!currentBoxCode.value || !canSplit.value) {
    return
  }
  
  try {
    const res = await split({
      boxCode: currentBoxCode.value.boxCode,
      splitQty: splitQty.value
    })
    
    // 保存拆箱记录，包含标签数据
    splitRecords.value.unshift({
      originalCode: currentBoxCode.value.boxCode,
      newCode: res.data.newBoxCode,
      splitQty: splitQty.value,
      labelData: res.data.labelData
    })
    
    // 更新当前箱码数量
    currentBoxCode.value.quantity -= splitQty.value
    
    scanSuccess('拆箱成功')
    
    // 如果有标签数据，提示用户可以打印
    if (res.data.labelData) {
      showToast({
        message: `拆箱成功！点击"打印标签"打印新箱码`,
        type: 'success',
        duration: 3000
      })
    } else {
      showToast({
        message: `拆箱成功，新箱码: ${res.data.newBoxCode}`,
        type: 'success'
      })
    }
    
    splitQty.value = 0
  } catch (error) {
    if (!navigator.onLine) {
      await addOfflineOperation('split', {
        boxCode: currentBoxCode.value.boxCode,
        splitQty: splitQty.value
      })
      await updateOfflineCount()
      
      splitRecords.value.unshift({
        originalCode: currentBoxCode.value.boxCode,
        newCode: '(离线生成)',
        splitQty: splitQty.value
      })
      
      scanSuccess('已保存离线数据')
      showToast({
        message: '已保存，网络恢复后自动同步',
        type: 'success'
      })
      
      splitQty.value = 0
    } else {
      scanError('拆箱失败')
    }
  }
}

// 打印标签
function printLabel(record: { labelData?: BoxCodeLabelData }) {
  if (!record.labelData) {
    showToast({
      message: '标签数据不可用',
      type: 'fail'
    })
    return
  }
  currentPrintLabel.value = record.labelData
  showPrintPopup.value = true
}

// 执行打印
function doPrint() {
  if (!currentPrintLabel.value) return
  
  // 创建打印内容
  const printContent = `
    <html>
    <head>
      <title>箱码标签</title>
      <style>
        body { font-family: Arial, sans-serif; padding: 10px; }
        .label { border: 1px solid #000; padding: 15px; width: 300px; }
        .row { margin: 8px 0; display: flex; }
        .title { font-weight: bold; width: 80px; }
        .value { flex: 1; }
        .barcode { font-size: 18px; font-weight: bold; letter-spacing: 2px; }
        .highlight { font-size: 20px; font-weight: bold; color: #1989fa; }
      </style>
    </head>
    <body>
      <div class="label">
        <div class="row">
          <span class="title">箱码:</span>
          <span class="value barcode">${currentPrintLabel.value.code}</span>
        </div>
        <div class="row">
          <span class="title">成品编码:</span>
          <span class="value">${currentPrintLabel.value.productCode}</span>
        </div>
        <div class="row">
          <span class="title">成品名称:</span>
          <span class="value">${currentPrintLabel.value.productName}</span>
        </div>
        <div class="row">
          <span class="title">规格:</span>
          <span class="value">${currentPrintLabel.value.productSpec}</span>
        </div>
        <div class="row">
          <span class="title">数量:</span>
          <span class="value highlight">${currentPrintLabel.value.quantity} ${currentPrintLabel.value.productUnit}</span>
        </div>
        <div class="row">
          <span class="title">批次号:</span>
          <span class="value">${currentPrintLabel.value.batchNo}</span>
        </div>
        <div class="row">
          <span class="title">生产日期:</span>
          <span class="value">${currentPrintLabel.value.productionDate}</span>
        </div>
        ${currentPrintLabel.value.expiryDate ? `
        <div class="row">
          <span class="title">有效期至:</span>
          <span class="value">${currentPrintLabel.value.expiryDate}</span>
        </div>
        ` : ''}
      </div>
    </body>
    </html>
  `
  
  // 打开新窗口打印
  const printWindow = window.open('', '_blank')
  if (printWindow) {
    printWindow.document.write(printContent)
    printWindow.document.close()
    printWindow.print()
    printWindow.close()
  } else {
    showToast({
      message: '无法打开打印窗口，请检查浏览器设置',
      type: 'fail'
    })
  }
  
  showPrintPopup.value = false
}
</script>

<style scoped>
.split-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.scan-content {
  padding: 12px 0;
}

.van-cell-group {
  margin-bottom: 12px;
}

.action-buttons {
  padding: 12px 16px;
}

.split-record {
  border-bottom: 1px solid #ebedf0;
}

.split-record:last-child {
  border-bottom: none;
}

.record-actions {
  padding: 8px 16px 12px;
  display: flex;
  justify-content: flex-end;
}

/* 打印预览样式 */
.print-preview {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.print-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
  border-bottom: 1px solid #ebedf0;
  font-size: 16px;
  font-weight: bold;
}

.print-content {
  flex: 1;
  padding: 16px;
  overflow-y: auto;
}

.label-preview {
  background: #fff;
  border: 2px dashed #1989fa;
  border-radius: 8px;
  padding: 16px;
}

.label-row {
  display: flex;
  margin: 10px 0;
  align-items: center;
}

.label-title {
  width: 80px;
  color: #646566;
  font-size: 14px;
}

.label-value {
  flex: 1;
  font-size: 14px;
  color: #323233;
}

.label-value.barcode {
  font-size: 16px;
  font-weight: bold;
  font-family: monospace;
  letter-spacing: 1px;
}

.label-value.highlight {
  font-size: 18px;
  font-weight: bold;
  color: #1989fa;
}

.print-actions {
  padding: 16px;
  border-top: 1px solid #ebedf0;
}
</style>

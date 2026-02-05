<template>
  <el-dialog
    v-model="dialogVisible"
    title="智能合单"
    width="900px"
    :close-on-click-modal="false"
  >
    <div v-loading="validating" class="merge-content">
      <!-- 验证结果 -->
      <div v-if="validationResult" class="validation-result">
        <el-alert
          v-if="validationResult.valid"
          type="success"
          :closable="false"
          show-icon
        >
          <template #title>
            验证通过：将为 {{ validationResult.customerCount }} 个客户生成出库单，
            共 {{ validationResult.totalQuantity }} 件产品
          </template>
        </el-alert>
        <el-alert
          v-else
          type="error"
          :closable="false"
          show-icon
        >
          <template #title>验证失败</template>
          <template #default>
            <ul class="error-list">
              <li v-for="(err, idx) in validationResult.errors" :key="idx">{{ err }}</li>
            </ul>
          </template>
        </el-alert>
      </div>

      <!-- 按客户分组预览 -->
      <div class="preview-section">
        <h4>合单预览（按客户分组）</h4>
        <div class="tip-text">
          <el-icon><InfoFilled /></el-icon>
          出库数量可修改，修改后点击"重新验证"按钮
        </div>
        <div v-for="(group, customerName) in groupedItems" :key="customerName" class="customer-group">
          <div class="group-header">
            <el-icon><User /></el-icon>
            <span class="customer-name">{{ customerName }}</span>
            <span class="group-summary">
              {{ group.length }} 项产品，共 {{ getGroupQuantity(group) }} 件
            </span>
          </div>
          <el-table :data="group" size="small" border>
            <el-table-column prop="salesOrderNo" label="销售订单" width="140" />
            <el-table-column prop="productCode" label="产品编码" width="100" />
            <el-table-column prop="productName" label="产品名称" min-width="150" show-overflow-tooltip />
            <el-table-column label="可出库" width="80" align="right">
              <template #default="{ row }">{{ row.availableQuantity }}</template>
            </el-table-column>
            <el-table-column label="出库数量" width="100" align="center">
              <template #default="{ row }">
                <el-input
                  v-model.number="mergeQuantities[row.salesOrderItemId]"
                  size="small"
                  type="number"
                  :min="1"
                  :max="row.availableQuantity"
                  @input="handleQuantityChange"
                />
              </template>
            </el-table-column>
            <el-table-column prop="deliveryDate" label="交货日期" width="100" align="center">
              <template #default="{ row }">{{ formatDate(row.deliveryDate) }}</template>
            </el-table-column>
          </el-table>
        </div>
      </div>
    </div>

    <template #footer>
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button
        type="info"
        :loading="validating"
        @click="validateItems"
      >
        重新验证
      </el-button>
      <el-button
        type="primary"
        :loading="submitting"
        :disabled="!validationResult?.valid"
        @click="handleConfirm"
      >
        确认合单
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { User, InfoFilled } from '@element-plus/icons-vue'
import {
  validateMerge,
  executeMerge,
  type PoolItem,
  type MergeValidationResult
} from '@/api/pool'

const props = defineProps<{
  visible: boolean
  items: PoolItem[]
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const validating = ref(false)
const submitting = ref(false)
const validationResult = ref<MergeValidationResult | null>(null)
// 存储每个订单明细的出库数量
const mergeQuantities = reactive<Record<number, number>>({})

const groupedItems = computed(() => {
  const groups: Record<string, PoolItem[]> = {}
  for (const item of props.items) {
    const key = item.customerName
    if (!groups[key]) groups[key] = []
    groups[key].push(item)
  }
  return groups
})

function getGroupQuantity(group: PoolItem[]) {
  return group.reduce((sum, item) => sum + (mergeQuantities[item.salesOrderItemId] || item.availableQuantity), 0)
}

function formatDate(dateStr: string | null): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  if (isNaN(date.getTime())) return '-'
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function handleQuantityChange() {
  // 数量变化后，清除验证结果，提示用户重新验证
  validationResult.value = null
}

function initQuantities() {
  // 初始化每个订单明细的出库数量为可分配数量
  for (const item of props.items) {
    mergeQuantities[item.salesOrderItemId] = item.availableQuantity
  }
}

async function validateItems() {
  if (props.items.length === 0) return
  
  validating.value = true
  try {
    const res = await validateMerge({
      items: props.items.map(item => ({
        salesOrderItemId: item.salesOrderItemId,
        quantity: mergeQuantities[item.salesOrderItemId] || item.availableQuantity
      }))
    })
    validationResult.value = res.data
  } catch (error) {
    console.error('验证失败:', error)
    validationResult.value = {
      valid: false,
      errors: ['验证请求失败，请重试'],
      customerCount: 0,
      totalQuantity: 0
    }
  } finally {
    validating.value = false
  }
}

async function handleConfirm() {
  if (!validationResult.value?.valid) return
  
  submitting.value = true
  try {
    const res = await executeMerge({
      items: props.items.map(item => ({
        salesOrderItemId: item.salesOrderItemId,
        quantity: mergeQuantities[item.salesOrderItemId] || item.availableQuantity
      }))
    })
    
    // 后端返回 MergeResult，包含 orders 数组
    if (res.data.orders && res.data.orders.length > 0) {
      ElMessage.success(`成功生成 ${res.data.totalOrders} 个出库单，共 ${res.data.totalQuantity} 件产品`)
      emit('success')
    } else {
      ElMessage.error('合单失败：未生成任何出库单')
    }
  } catch (error: any) {
    console.error('合单失败:', error)
    const msg = error?.response?.data?.message || '合单失败，请重试'
    ElMessage.error(msg)
  } finally {
    submitting.value = false
  }
}

watch(() => props.visible, (val) => {
  if (val) {
    validationResult.value = null
    initQuantities()
    validateItems()
  }
})
</script>

<style scoped>
.merge-content { min-height: 200px; }
.validation-result { margin-bottom: 16px; }
.error-list { margin: 8px 0 0; padding-left: 20px; }
.preview-section h4 { margin: 0 0 8px; color: #303133; }
.tip-text {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-bottom: 12px;
  color: #909399;
  font-size: 13px;
}
.customer-group { margin-bottom: 16px; }
.group-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: #f5f7fa;
  border-radius: 4px 4px 0 0;
}
.customer-name { font-weight: 600; color: #303133; }
.group-summary { margin-left: auto; color: #909399; font-size: 13px; }
</style>

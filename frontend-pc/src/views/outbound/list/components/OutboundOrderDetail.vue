<template>
  <el-dialog v-model="dialogVisible" title="出库单详情" width="1000px" @closed="handleDialogClosed">
    <div v-loading="loading">
      <!-- 基本信息 -->
      <el-descriptions :column="3" border>
        <el-descriptions-item label="出库单号">{{ orderDetail?.orderNo }}</el-descriptions-item>
        <el-descriptions-item label="销售订单号">{{ orderDetail?.salesOrderNo }}</el-descriptions-item>
        <el-descriptions-item label="客户">{{ orderDetail?.customerName }}</el-descriptions-item>
        <el-descriptions-item label="出库日期">{{ orderDetail?.orderDate }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusType(orderDetail?.status)">{{ orderDetail?.statusText }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="类型">{{ orderDetail?.typeText }}</el-descriptions-item>
        <el-descriptions-item label="确认时间">{{ orderDetail?.confirmedAt || '-' }}</el-descriptions-item>
        <el-descriptions-item label="出库时间">{{ orderDetail?.shippedAt || '-' }}</el-descriptions-item>
        <el-descriptions-item label="创建人">{{ orderDetail?.createdBy }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="3">{{ orderDetail?.remark || '-' }}</el-descriptions-item>
      </el-descriptions>

      <!-- 出库明细 -->
      <el-divider content-position="left">出库明细</el-divider>
      <el-table :data="orderDetail?.items || []" border stripe size="small">
        <el-table-column prop="productCode" label="成品编码" width="140" />
        <el-table-column prop="productName" label="成品名称" min-width="150" />
        <el-table-column prop="productUnit" label="单位" width="70" align="center" />
        <el-table-column prop="quantity" label="需求数量" width="100" align="center" />
        <el-table-column prop="pickedQuantity" label="已拣数量" width="100" align="center" />
        <el-table-column label="拣货进度" width="140" align="center">
          <template #default="{ row }">
            <el-progress
              :percentage="getPickProgress(row)"
              :status="row.pickedQuantity >= row.quantity ? 'success' : ''"
              :stroke-width="8"
            />
          </template>
        </el-table-column>
        <el-table-column prop="batchNo" label="批次号" width="120" />
        <el-table-column prop="remark" label="备注" min-width="100" show-overflow-tooltip />
      </el-table>

      <!-- 拣货记录 -->
      <el-divider content-position="left">拣货记录</el-divider>
      <el-table :data="orderDetail?.pickRecords || []" border stripe size="small" max-height="300">
        <el-table-column prop="boxCode" label="箱码" width="200" />
        <el-table-column prop="locationCode" label="库位" width="120" />
        <el-table-column prop="quantity" label="拣货数量" width="100" align="center" />
        <el-table-column prop="operatorName" label="操作人" width="100" align="center" />
        <el-table-column prop="pickedAt" label="拣货时间" width="160" align="center" />
      </el-table>
      <el-empty v-if="!orderDetail?.pickRecords?.length" description="暂无拣货记录" :image-size="60" />
    </div>
    <template #footer>
      <div class="dialog-footer">
        <el-button @click="dialogVisible = false">关闭</el-button>
        <el-button 
          v-if="canPartialShip" 
          type="warning" 
          :loading="partialShipLoading"
          @click="handlePartialShip"
        >
          部分出库
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getOutboundOrderDetail, partialShipOutboundOrder, type OutboundOrderDetail, type OutboundOrderItem } from '@/api/outboundOrder'

const props = defineProps<{
  visible: boolean
  orderId: number | null
}>()

const emit = defineEmits<{
  'update:visible': [value: boolean]
  'success': []
}>()

const dialogVisible = computed({
  get: () => props.visible,
  set: (value) => emit('update:visible', value)
})

const loading = ref(false)
const partialShipLoading = ref(false)
const orderDetail = ref<OutboundOrderDetail | null>(null)

// 是否可以部分出库：拣货中状态 + 有已拣货的商品 + 有未拣完的商品
const canPartialShip = computed(() => {
  if (!orderDetail.value) return false
  if (orderDetail.value.status !== 'picking') return false
  
  const items = orderDetail.value.items || []
  const hasPickedItems = items.some(item => item.pickedQuantity > 0)
  const hasUnpickedItems = items.some(item => item.pickedQuantity < item.quantity)
  
  return hasPickedItems && hasUnpickedItems
})

function getStatusType(status?: string) {
  const map: Record<string, string> = {
    draft: 'info', pending: 'warning', picking: 'primary',
    picked: 'success', shipped: '', cancelled: 'danger'
  }
  return map[status || ''] || 'info'
}

function getPickProgress(row: OutboundOrderItem) {
  if (!row.quantity) return 0
  return Math.round((row.pickedQuantity / row.quantity) * 100)
}

async function loadOrderDetail() {
  if (!props.orderId) return
  loading.value = true
  try {
    const res = await getOutboundOrderDetail(props.orderId)
    orderDetail.value = res.data
  } catch (error) {
    console.error('加载出库单详情失败:', error)
  } finally {
    loading.value = false
  }
}

async function handlePartialShip() {
  if (!props.orderId || !orderDetail.value) return
  
  const items = orderDetail.value.items || []
  const pickedQty = items.reduce((sum, item) => sum + item.pickedQuantity, 0)
  const totalQty = items.reduce((sum, item) => sum + item.quantity, 0)
  const remainingQty = totalQty - pickedQty
  
  try {
    await ElMessageBox.confirm(
      `确定要部分出库吗？\n\n已拣货：${pickedQty} 件（将出库）\n未拣货：${remainingQty} 件（将返回待出库池）`,
      '部分出库确认',
      { confirmButtonText: '确定出库', cancelButtonText: '取消', type: 'warning' }
    )
    
    partialShipLoading.value = true
    const res = await partialShipOutboundOrder(props.orderId)
    ElMessage.success(res.data.message)
    emit('success')
    dialogVisible.value = false
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('部分出库失败:', error)
      ElMessage.error(error.response?.data?.message || '部分出库失败')
    }
  } finally {
    partialShipLoading.value = false
  }
}

function handleDialogClosed() {
  orderDetail.value = null
}

watch(() => props.visible, (visible) => {
  if (visible && props.orderId) {
    loadOrderDetail()
  }
})
</script>


<style scoped>
.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>

<template>
  <el-dialog
    v-model="dialogVisible"
    :title="dialogTitle"
    width="1000px"
    :close-on-click-modal="false"
    @closed="handleDialogClosed"
  >
    <el-form ref="formRef" :model="formData" :rules="formRules" label-width="100px">
      <el-row :gutter="20">
        <el-col :span="8">
          <el-form-item label="客户PO" prop="salesOrderId">
            <el-select
              v-model="formData.salesOrderId"
              placeholder="输入客户PO号搜索"
              filterable
              remote
              :remote-method="handleSalesOrderSearch"
              :loading="salesOrderSearchLoading"
              style="width: 100%"
              :disabled="isEdit"
              @change="handleSalesOrderChange"
            >
              <el-option
                v-for="order in salesOrderOptions"
                :key="order.id"
                :label="`${order.customerPo} - ${order.customerName}`"
                :value="order.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="8">
          <el-form-item label="出库日期" prop="orderDate">
            <el-date-picker
              v-model="formData.orderDate"
              type="date"
              placeholder="请选择出库日期"
              value-format="YYYY-MM-DD"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
        <el-col :span="8">
          <el-form-item label="客户">
            <el-input :value="selectedSalesOrder?.customerName || '-'" disabled />
          </el-form-item>
        </el-col>
      </el-row>
      <el-row :gutter="20">
        <el-col :span="24">
          <el-form-item label="备注">
            <el-input v-model="formData.remark" type="textarea" :rows="2" placeholder="请输入备注" maxlength="200" />
          </el-form-item>
        </el-col>
      </el-row>

      <!-- 出库明细 -->
      <el-divider content-position="left">出库明细</el-divider>
      <el-table :data="formData.items" border stripe size="small">
        <el-table-column prop="productCode" label="成品编码" width="140" />
        <el-table-column prop="productName" label="成品名称" min-width="150" />
        <el-table-column prop="productUnit" label="单位" width="70" align="center" />
        <el-table-column label="订单数量" width="100" align="center">
          <template #default="{ row }">{{ row.orderQuantity }}</template>
        </el-table-column>
        <el-table-column label="已出数量" width="100" align="center">
          <template #default="{ row }">{{ row.shippedQuantity }}</template>
        </el-table-column>
        <el-table-column label="本次出库" width="120">
          <template #default="{ row }">
            <el-input-number
              v-model="row.quantity"
              :min="1"
              :max="row.orderQuantity - row.shippedQuantity"
              controls-position="right"
              size="small"
              style="width: 100%"
            />
          </template>
        </el-table-column>
        <el-table-column label="指定批次" width="150">
          <template #default="{ row }">
            <el-select
              v-model="row.batchNo"
              placeholder="自动(FIFO)"
              clearable
              size="small"
              style="width: 100%"
              :loading="row.batchLoading"
              @focus="loadBatchNumbers(row)"
            >
              <el-option
                v-for="batch in row.availableBatches"
                :key="batch"
                :label="batch"
                :value="batch"
              />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="备注" min-width="120">
          <template #default="{ row }">
            <el-input v-model="row.remark" placeholder="可选" size="small" />
          </template>
        </el-table-column>
      </el-table>
    </el-form>
    <template #footer>
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
    </template>
  </el-dialog>
</template>


<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import {
  getOutboundOrderDetail,
  createOutboundOrder,
  updateOutboundOrder
} from '@/api/outboundOrder'
import { getSalesOrderList, getSalesOrderDetail, type SalesOrderListItem } from '@/api/salesOrder'
import { getAvailableBatchNumbers } from '@/api/inboundOrder'

const props = defineProps<{
  visible: boolean
  isEdit: boolean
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

const dialogTitle = computed(() => (props.isEdit ? '编辑出库单' : '新增出库单'))

const formRef = ref<FormInstance>()
const submitLoading = ref(false)

// 销售订单搜索
const salesOrderSearchLoading = ref(false)
const salesOrderOptions = ref<SalesOrderListItem[]>([])
const selectedSalesOrder = ref<SalesOrderListItem | null>(null)

interface OutboundItemForm {
  productId: number
  productCode: string
  productName: string
  productUnit: string
  orderQuantity: number
  shippedQuantity: number
  quantity: number
  batchNo: string
  remark: string
  availableBatches: string[]
  batchLoading: boolean
}

const formData = reactive({
  salesOrderId: null as number | null,
  orderDate: '',
  remark: '',
  items: [] as OutboundItemForm[]
})

const formRules: FormRules = {
  salesOrderId: [{ required: true, message: '请选择销售订单', trigger: 'change' }],
  orderDate: [{ required: true, message: '请选择出库日期', trigger: 'change' }]
}

async function handleSalesOrderSearch(query: string) {
  if (!query) {
    salesOrderOptions.value = []
    return
  }
  salesOrderSearchLoading.value = true
  try {
    // 按客户PO号搜索待出库(pending)和部分出库(partial)状态的销售订单
    const res = await getSalesOrderList({ page: 1, pageSize: 20, customerPo: query })
    // 过滤掉已完成和已取消的订单
    salesOrderOptions.value = (res.data.list || []).filter(
      order => order.status === 'pending' || order.status === 'partial'
    )
  } catch (error) {
    console.error('搜索销售订单失败:', error)
    salesOrderOptions.value = []
  } finally {
    salesOrderSearchLoading.value = false
  }
}

async function handleSalesOrderChange(salesOrderId: number | null) {
  formData.items = []
  selectedSalesOrder.value = null
  if (!salesOrderId) return

  try {
    const res = await getSalesOrderDetail(salesOrderId)
    const order = res.data
    selectedSalesOrder.value = salesOrderOptions.value.find(o => o.id === salesOrderId) || null
    
    formData.items = order.items.map(item => ({
      productId: item.productId,
      productCode: item.productCode,
      productName: item.productName,
      productUnit: item.productUnit || '',
      orderQuantity: item.quantity,
      shippedQuantity: item.shippedQuantity || 0,
      quantity: item.quantity - (item.shippedQuantity || 0),
      batchNo: '',
      remark: '',
      availableBatches: [],
      batchLoading: false
    })).filter(item => item.quantity > 0)
  } catch (error) {
    console.error('加载销售订单详情失败:', error)
  }
}

// 加载产品可用批次号
async function loadBatchNumbers(row: OutboundItemForm) {
  if (row.availableBatches.length > 0) return // 已加载过
  
  row.batchLoading = true
  try {
    const res = await getAvailableBatchNumbers(row.productId)
    row.availableBatches = res.data || []
  } catch (error) {
    console.error('加载批次号失败:', error)
    row.availableBatches = []
  } finally {
    row.batchLoading = false
  }
}

async function handleSubmit() {
  if (!formRef.value) return

  if (formData.items.length === 0) {
    ElMessage.warning('请选择销售订单并确认出库明细')
    return
  }

  const validItems = formData.items.filter(item => item.quantity > 0)
  if (validItems.length === 0) {
    ElMessage.warning('请至少填写一个出库数量')
    return
  }

  await formRef.value.validate(async (valid) => {
    if (!valid) return

    submitLoading.value = true
    try {
      const data = {
        salesOrderId: formData.salesOrderId!,
        orderDate: formData.orderDate,
        remark: formData.remark || undefined,
        items: validItems.map(item => ({
          productId: item.productId,
          quantity: item.quantity,
          batchNo: item.batchNo || undefined,
          remark: item.remark || undefined
        }))
      }

      if (props.isEdit && props.orderId) {
        await updateOutboundOrder(props.orderId, { orderDate: data.orderDate, remark: data.remark, items: data.items })
        ElMessage.success('更新成功')
      } else {
        await createOutboundOrder(data)
        ElMessage.success('创建成功')
      }
      emit('success')
    } catch (error) {
      console.error('提交失败:', error)
    } finally {
      submitLoading.value = false
    }
  })
}

function handleDialogClosed() {
  formRef.value?.resetFields()
  formData.salesOrderId = null
  formData.orderDate = ''
  formData.remark = ''
  formData.items = []
  salesOrderOptions.value = []
  selectedSalesOrder.value = null
}

async function loadOrderData() {
  if (!props.orderId) return
  try {
    const res = await getOutboundOrderDetail(props.orderId)
    const data = res.data
    formData.salesOrderId = data.salesOrderId
    formData.orderDate = data.orderDate
    formData.remark = data.remark || ''
    
    // 加载销售订单选项（显示客户PO）
    salesOrderOptions.value = [{ id: data.salesOrderId, orderNo: data.salesOrderNo, customerPo: data.customerPo || data.salesOrderNo, customerName: data.customerName } as SalesOrderListItem]
    selectedSalesOrder.value = salesOrderOptions.value[0]
    
    formData.items = data.items.map(item => ({
      productId: item.productId,
      productCode: item.productCode,
      productName: item.productName,
      productUnit: item.productUnit || '',
      orderQuantity: item.quantity,
      shippedQuantity: 0,
      quantity: item.quantity,
      batchNo: item.batchNo || '',
      remark: item.remark || '',
      availableBatches: [],
      batchLoading: false
    }))
  } catch (error) {
    console.error('加载出库单数据失败:', error)
  }
}

watch(() => props.visible, (visible) => {
  if (visible) {
    if (props.isEdit && props.orderId) {
      loadOrderData()
    } else {
      formData.orderDate = new Date().toISOString().split('T')[0]
    }
  }
})
</script>

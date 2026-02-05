<template>
  <el-dialog
    v-model="dialogVisible"
    :title="dialogTitle"
    width="1100px"
    :close-on-click-modal="false"
    @closed="handleDialogClosed"
  >
    <el-form ref="formRef" :model="formData" :rules="formRules" label-width="100px">
      <el-row :gutter="20">
        <el-col :span="8">
          <el-form-item label="入库类型" prop="type">
            <el-select
              v-model="formData.type"
              placeholder="请选择入库类型"
              style="width: 100%"
              :disabled="isEdit"
            >
              <el-option label="生产入库" value="production" />
              <el-option label="退货入库" value="return" />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="8">
          <el-form-item label="入库日期" prop="orderDate">
            <el-date-picker
              v-model="formData.orderDate"
              type="date"
              placeholder="请选择入库日期"
              value-format="YYYY-MM-DD"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
        <el-col :span="8">
          <el-form-item label="默认仓库">
            <el-select
              v-model="defaultWarehouseId"
              placeholder="选择仓库加载库位"
              style="width: 100%"
              clearable
              @change="handleWarehouseChange"
            >
              <el-option
                v-for="wh in warehouseOptions"
                :key="wh.id"
                :label="wh.name"
                :value="wh.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
      </el-row>
      <el-row v-if="formData.type === 'return'" :gutter="20">
        <el-col :span="12">
          <el-form-item label="关联单号" prop="relatedOrderNo">
            <el-input
              v-model="formData.relatedOrderNo"
              placeholder="请输入原出库单号或销售订单号"
              maxlength="50"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="退货原因" prop="returnReason">
            <el-input
              v-model="formData.returnReason"
              placeholder="请输入退货原因"
              maxlength="200"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <!-- 入库明细 -->
      <el-divider content-position="left">入库明细</el-divider>
      <el-form-item>
        <el-button type="primary" icon="Plus" @click="handleAddItem">添加成品</el-button>
      </el-form-item>
      <el-table :data="formData.items" border stripe size="small">
        <el-table-column label="成品编码" width="180">
          <template #default="{ row, $index }">
            <el-select
              v-model="row.productId"
              placeholder="输入编码搜索"
              filterable
              remote
              :remote-method="(query: string) => handleProductSearch(query, $index)"
              :loading="productSearchLoading"
              style="width: 100%"
              @change="handleProductChange($index)"
            >
              <el-option
                v-for="product in getProductOptions($index)"
                :key="product.id"
                :label="product.code"
                :value="product.id"
              />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="成品名称" min-width="150">
          <template #default="{ row }">
            {{ getProductName(row.productId) }}
          </template>
        </el-table-column>
        <el-table-column label="单位" width="60">
          <template #default="{ row }">
            {{ getProductUnit(row.productId) }}
          </template>
        </el-table-column>
        <el-table-column label="入库总数" width="110">
          <template #default="{ row }">
            <el-input-number
              v-model="row.totalQuantity"
              :min="1"
              :max="999999"
              controls-position="right"
              size="small"
              style="width: 100%"
            />
          </template>
        </el-table-column>
        <el-table-column label="每箱数量" width="100">
          <template #default="{ row }">
            <el-input-number
              v-model="row.quantityPerBox"
              :min="1"
              :max="99999"
              controls-position="right"
              size="small"
              style="width: 100%"
            />
          </template>
        </el-table-column>
        <el-table-column label="整箱数" width="70" align="center">
          <template #default="{ row }">
            {{ calculateBoxCount(row) }}
          </template>
        </el-table-column>
        <el-table-column label="尾数" width="70" align="center">
          <template #default="{ row }">
            <span :class="{ 'text-warning': calculateRemainder(row) > 0 }">
              {{ calculateRemainder(row) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="生产日期" width="150">
          <template #default="{ row }">
            <el-date-picker
              v-model="row.productionDate"
              type="date"
              placeholder="选择日期"
              value-format="YYYY-MM-DD"
              size="small"
              style="width: 100%"
            />
          </template>
        </el-table-column>
        <el-table-column label="入库库位" width="140">
          <template #default="{ row }">
            <el-select
              v-model="row.locationId"
              placeholder="选择库位"
              size="small"
              style="width: 100%"
              clearable
              filterable
            >
              <el-option
                v-for="loc in locationOptions"
                :key="loc.id"
                :label="loc.code"
                :value="loc.id"
              />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="70">
          <template #default="{ $index }">
            <el-button type="danger" link icon="Delete" @click="handleRemoveItem($index)">删除</el-button>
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
  getInboundOrderDetail,
  createInboundOrder,
  updateInboundOrder,
  type InboundType
} from '@/api/inboundOrder'
import { getProductList, type ProductListItem } from '@/api/product'
import { getWarehouseOptions, type WarehouseOption } from '@/api/warehouse'
import { getLocationOptions, type LocationOption } from '@/api/location'

// Props
const props = defineProps<{
  visible: boolean
  isEdit: boolean
  orderId: number | null
}>()

// Emits
const emit = defineEmits<{
  'update:visible': [value: boolean]
  'success': []
}>()

// 对话框显示状态
const dialogVisible = computed({
  get: () => props.visible,
  set: (value) => emit('update:visible', value)
})

const dialogTitle = computed(() => (props.isEdit ? '编辑入库单' : '新增入库单'))

// 表单引用
const formRef = ref<FormInstance>()
const submitLoading = ref(false)

// 仓库和库位选项
const warehouseOptions = ref<WarehouseOption[]>([])
const locationOptions = ref<LocationOption[]>([])
const defaultWarehouseId = ref<number | null>(null)

// 入库明细项接口
interface InboundItemForm {
  id?: number
  productId: number | null
  totalQuantity: number
  quantityPerBox: number
  productionDate: string
  locationId: number | null
}

// 表单数据
const formData = reactive({
  type: 'production' as InboundType,
  orderDate: '',
  relatedOrderNo: '',
  returnReason: '',
  items: [] as InboundItemForm[]
})

// 表单验证规则
const formRules: FormRules = {
  type: [{ required: true, message: '请选择入库类型', trigger: 'change' }],
  orderDate: [{ required: true, message: '请选择入库日期', trigger: 'change' }],
  relatedOrderNo: [
    {
      required: true,
      message: '请输入关联单号',
      trigger: 'blur',
      validator: (_rule, value, callback) => {
        if (formData.type === 'return' && !value) {
          callback(new Error('退货入库必须填写关联单号'))
        } else {
          callback()
        }
      }
    }
  ]
}

// 成品搜索相关
const productSearchLoading = ref(false)
const productOptionsMap = ref<Map<number, ProductListItem[]>>(new Map())
const selectedProductsCache = ref<Map<number, ProductListItem>>(new Map())

// 远程搜索成品
async function handleProductSearch(query: string, rowIndex: number) {
  if (!query) {
    productOptionsMap.value.set(rowIndex, [])
    return
  }

  productSearchLoading.value = true
  try {
    const res = await getProductList({
      page: 1,
      pageSize: 50,
      status: 1,
      code: query
    })
    const products = res.data.list || []
    productOptionsMap.value.set(rowIndex, products)

    // 缓存搜索到的成品信息
    products.forEach((p) => {
      selectedProductsCache.value.set(p.id, p)
    })
  } catch (error) {
    console.error('搜索成品失败:', error)
    productOptionsMap.value.set(rowIndex, [])
  } finally {
    productSearchLoading.value = false
  }
}

// 获取某行的成品选项
function getProductOptions(rowIndex: number): ProductListItem[] {
  return productOptionsMap.value.get(rowIndex) || []
}

// 成品选择变化
function handleProductChange(index: number) {
  const item = formData.items[index]
  if (item.productId) {
    const options = productOptionsMap.value.get(index) || []
    const product = options.find((p) => p.id === item.productId)
    if (product) {
      selectedProductsCache.value.set(product.id, product)
    }
  }
}

// 获取成品名称
function getProductName(productId: number | null): string {
  if (!productId) return '-'
  const product = selectedProductsCache.value.get(productId)
  return product?.name || '-'
}

// 获取成品单位
function getProductUnit(productId: number | null): string {
  if (!productId) return '-'
  const product = selectedProductsCache.value.get(productId)
  return product?.unit || '-'
}

// 计算箱数（整箱）
function calculateBoxCount(row: InboundItemForm): number {
  if (!row.quantityPerBox || row.quantityPerBox <= 0) return 0
  return Math.floor(row.totalQuantity / row.quantityPerBox)
}

// 计算尾数
function calculateRemainder(row: InboundItemForm): number {
  if (!row.quantityPerBox || row.quantityPerBox <= 0) return 0
  return row.totalQuantity % row.quantityPerBox
}

// 加载仓库选项
async function loadWarehouseOptions() {
  try {
    const res = await getWarehouseOptions()
    warehouseOptions.value = res.data || []
  } catch (error) {
    console.error('加载仓库选项失败:', error)
  }
}

// 仓库变更处理
async function handleWarehouseChange(warehouseId: number | null) {
  locationOptions.value = []
  if (!warehouseId) return

  try {
    const res = await getLocationOptions(warehouseId)
    locationOptions.value = res.data || []
  } catch (error) {
    console.error('加载库位选项失败:', error)
  }
}

// 添加明细
function handleAddItem() {
  formData.items.push({
    productId: null,
    totalQuantity: 100,
    quantityPerBox: 100,
    productionDate: new Date().toISOString().split('T')[0],
    locationId: null
  })
}

// 删除明细
function handleRemoveItem(index: number) {
  formData.items.splice(index, 1)
  productOptionsMap.value.delete(index)
}

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return

  // 验证明细
  if (formData.items.length === 0) {
    ElMessage.warning('请添加入库明细')
    return
  }

  for (let i = 0; i < formData.items.length; i++) {
    const item = formData.items[i]
    if (!item.productId) {
      ElMessage.warning(`请选择第 ${i + 1} 行的成品`)
      return
    }
    if (!item.productionDate) {
      ElMessage.warning(`请选择第 ${i + 1} 行的生产日期`)
      return
    }
  }

  await formRef.value.validate(async (valid) => {
    if (!valid) return

    submitLoading.value = true
    try {
      const data = {
        type: formData.type,
        orderDate: formData.orderDate,
        relatedOrderNo: formData.relatedOrderNo || undefined,
        returnReason: formData.returnReason || undefined,
        items: formData.items.map((item) => ({
          id: item.id,
          productId: item.productId!,
          totalQuantity: item.totalQuantity,
          quantityPerBox: item.quantityPerBox,
          productionDate: item.productionDate,
          locationId: item.locationId || undefined
        }))
      }

      if (props.isEdit && props.orderId) {
        await updateInboundOrder(props.orderId, data)
        ElMessage.success('更新成功')
      } else {
        await createInboundOrder(data)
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

// 对话框关闭
function handleDialogClosed() {
  formRef.value?.resetFields()
  formData.type = 'production'
  formData.orderDate = ''
  formData.relatedOrderNo = ''
  formData.returnReason = ''
  formData.items = []
  productOptionsMap.value.clear()
  selectedProductsCache.value.clear()
  defaultWarehouseId.value = null
  locationOptions.value = []
}

// 加载入库单数据（编辑时）
async function loadOrderData() {
  if (!props.orderId) return

  try {
    const res = await getInboundOrderDetail(props.orderId)
    const data = res.data
    formData.type = data.type
    formData.orderDate = data.orderDate
    formData.relatedOrderNo = data.relatedOrderNo || ''
    formData.returnReason = data.returnReason || ''
    formData.items = data.items.map((item, index) => {
      // 缓存成品信息
      const productInfo: ProductListItem = {
        id: item.productId,
        code: item.productCode,
        name: item.productName,
        spec: item.productSpec,
        unit: item.productUnit,
        categoryId: null,
        categoryName: '',
        barcode: '',
        version: '',
        description: '',
        shelfLifeDays: null,
        warningDays: null,
        minStock: null,
        maxStock: null,
        status: 1,
        createdAt: ''
      }
      selectedProductsCache.value.set(item.productId, productInfo)
      productOptionsMap.value.set(index, [productInfo])

      return {
        id: item.id,
        productId: item.productId,
        totalQuantity: item.totalQuantity,
        quantityPerBox: item.quantityPerBox,
        productionDate: item.productionDate,
        locationId: item.locationId
      }
    })
  } catch (error) {
    console.error('加载入库单数据失败:', error)
  }
}

// 监听对话框打开
watch(
  () => props.visible,
  (visible) => {
    if (visible) {
      loadWarehouseOptions()
      if (props.isEdit && props.orderId) {
        loadOrderData()
      } else {
        // 新增时设置默认日期
        formData.orderDate = new Date().toISOString().split('T')[0]
      }
    }
  }
)
</script>

<style scoped>
.text-warning {
  color: #e6a23c;
  font-weight: bold;
}
</style>


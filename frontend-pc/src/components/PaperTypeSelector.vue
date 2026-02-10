<template>
  <el-select
    v-model="selectedValue"
    v-bind="$attrs"
    :loading="loading"
    :placeholder="placeholder"
    :disabled="disabled"
    :clearable="clearable"
    filterable
    style="width: 100%"
    @change="handleChange"
  >
    <el-option
      v-for="item in options"
      :key="item.id"
      :label="formatLabel(item)"
      :value="item.id"
    >
      <span class="paper-type-option">
        <span class="paper-type-name">{{ item.name }}</span>
        <span class="paper-type-info">| {{ item.grammage }}g/m²</span>
        <span v-if="item.brand" class="paper-type-info">| {{ item.brand }}</span>
      </span>
    </el-option>
  </el-select>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { getPaperTypeOptions, type PaperTypeOption } from '@/api/paperType'

// 组件名称
defineOptions({
  name: 'PaperTypeSelector',
  inheritAttrs: false
})

// Props定义
interface Props {
  modelValue?: number | null
  categoryId?: number | null
  placeholder?: string
  disabled?: boolean
  clearable?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: null,
  categoryId: null,
  placeholder: '请选择纸质',
  disabled: false,
  clearable: true
})

// Emits定义
const emit = defineEmits<{
  (e: 'update:modelValue', value: number | null): void
  (e: 'change', value: number | null, paperType: PaperTypeOption | null): void
}>()

// 状态
const loading = ref(false)
const options = ref<PaperTypeOption[]>([])

// 计算属性：双向绑定值
const selectedValue = computed({
  get: () => props.modelValue,
  set: (value) => {
    emit('update:modelValue', value)
  }
})

/**
 * 格式化下拉选项标签
 * @param item 纸质选项
 * @returns 格式化后的标签文本
 */
function formatLabel(item: PaperTypeOption): string {
  const parts = [item.name, `${item.grammage}g/m²`]
  if (item.brand) {
    parts.push(item.brand)
  }
  return parts.join(' | ')
}

/**
 * 获取纸质选项数据（仅启用状态）
 */
async function fetchOptions() {
  loading.value = true
  try {
    const res = await getPaperTypeOptions(props.categoryId || undefined)
    options.value = res.data || []
  } catch (error) {
    console.error('获取纸质选项失败:', error)
    options.value = []
  } finally {
    loading.value = false
  }
}

/**
 * 根据ID查找纸质选项
 * @param id 纸质ID
 * @returns 找到的纸质选项或null
 */
function findOptionById(id: number): PaperTypeOption | null {
  return options.value.find(item => item.id === id) || null
}

/**
 * 处理选择变化
 * @param value 选中的值
 */
function handleChange(value: number | null) {
  const paperType = value ? findOptionById(value) : null
  emit('change', value, paperType)
}

// 监听categoryId变化，重新获取选项
watch(
  () => props.categoryId,
  () => {
    // 清空当前选择
    if (props.modelValue) {
      emit('update:modelValue', null)
      emit('change', null, null)
    }
    fetchOptions()
  }
)

// 组件挂载时获取数据
onMounted(() => {
  fetchOptions()
})

/**
 * 刷新选项数据
 */
function refresh() {
  fetchOptions()
}

/**
 * 获取当前选中的纸质信息
 * @returns 选中的纸质选项或null
 */
function getSelectedPaperType(): PaperTypeOption | null {
  if (!props.modelValue) return null
  return findOptionById(props.modelValue)
}

// 暴露方法
defineExpose({
  refresh,
  getSelectedPaperType
})
</script>

<style scoped>
.paper-type-option {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.paper-type-name {
  color: #303133;
}

.paper-type-info {
  color: #909399;
  font-size: 12px;
}
</style>

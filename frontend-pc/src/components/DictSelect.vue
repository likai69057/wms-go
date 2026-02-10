<template>
  <el-select
    v-model="selectedValue"
    v-bind="$attrs"
    :loading="loading"
    :placeholder="placeholder"
    :disabled="disabled"
    :clearable="clearable"
    :multiple="multiple"
    :filterable="filterable"
    @change="handleChange"
  >
    <el-option
      v-for="option in options"
      :key="option.value"
      :label="option.label"
      :value="option.value"
    />
  </el-select>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, computed } from 'vue'
import { getDictionaryOptions, type DictionaryOption } from '@/api/dictionary'

// 组件名称
defineOptions({
  name: 'DictSelect',
  inheritAttrs: false
})

// Props定义
interface Props {
  modelValue?: string | string[] | null
  typeCode: string
  placeholder?: string
  disabled?: boolean
  clearable?: boolean
  multiple?: boolean
  filterable?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: null,
  placeholder: '请选择',
  disabled: false,
  clearable: true,
  multiple: false,
  filterable: false
})

// Emits定义
const emit = defineEmits<{
  (e: 'update:modelValue', value: string | string[] | null): void
  (e: 'change', value: string | string[] | null): void
}>()

// 选项缓存（模块级别，跨组件实例共享）
const optionsCache = new Map<string, DictionaryOption[]>()

// 状态
const loading = ref(false)
const options = ref<DictionaryOption[]>([])

// 计算属性：双向绑定值
const selectedValue = computed({
  get: () => props.modelValue,
  set: (value) => {
    emit('update:modelValue', value)
  }
})

// 获取字典选项
async function fetchOptions() {
  if (!props.typeCode) {
    options.value = []
    return
  }

  // 检查缓存
  if (optionsCache.has(props.typeCode)) {
    options.value = optionsCache.get(props.typeCode)!
    return
  }

  loading.value = true
  try {
    const res = await getDictionaryOptions(props.typeCode)
    const data = res.data || []
    // 存入缓存
    optionsCache.set(props.typeCode, data)
    options.value = data
  } catch (error) {
    console.error(`获取字典选项失败 [${props.typeCode}]:`, error)
    options.value = []
  } finally {
    loading.value = false
  }
}

// 处理选择变化
function handleChange(value: string | string[] | null) {
  emit('change', value)
}

// 监听typeCode变化，重新获取选项
watch(
  () => props.typeCode,
  () => {
    fetchOptions()
  },
  { immediate: false }
)

// 组件挂载时获取选项
onMounted(() => {
  fetchOptions()
})

// 暴露方法：刷新选项（清除缓存并重新获取）
function refresh() {
  if (props.typeCode) {
    optionsCache.delete(props.typeCode)
  }
  fetchOptions()
}

// 暴露方法：清除所有缓存
function clearCache() {
  optionsCache.clear()
}

defineExpose({
  refresh,
  clearCache
})
</script>

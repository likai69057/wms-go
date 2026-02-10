<template>
  <el-tree-select
    v-model="selectedValue"
    v-bind="$attrs"
    :data="treeData"
    :props="treeSelectProps"
    :loading="loading"
    :placeholder="placeholder"
    :disabled="disabled"
    :clearable="clearable"
    :filterable="filterable"
    :filter-node-method="filterNode"
    :render-after-expand="false"
    check-strictly
    style="width: 100%"
    @change="handleChange"
  >
    <template #default="{ data }">
      <span class="category-option">
        <span class="category-name">{{ data.name }}</span>
        <span class="category-code">({{ data.code }})</span>
      </span>
    </template>
  </el-tree-select>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, computed } from 'vue'
import { getCategoryTree, type CategoryTreeNode } from '@/api/materialCategory'

// 组件名称
defineOptions({
  name: 'MaterialCategorySelector',
  inheritAttrs: false
})

// Props定义
interface Props {
  modelValue?: number | null
  enabledOnly?: boolean
  placeholder?: string
  disabled?: boolean
  clearable?: boolean
  filterable?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: null,
  enabledOnly: true,
  placeholder: '请选择物料类别',
  disabled: false,
  clearable: true,
  filterable: false
})

// Emits定义
const emit = defineEmits<{
  (e: 'update:modelValue', value: number | null): void
  (e: 'change', value: number | null, node: CategoryTreeNode | null): void
}>()

// 树形选择器配置
const treeSelectProps = {
  label: 'name',
  value: 'id',
  children: 'children'
}

// 状态
const loading = ref(false)
const treeData = ref<CategoryTreeNode[]>([])

// 计算属性：双向绑定值
const selectedValue = computed({
  get: () => props.modelValue,
  set: (value) => {
    emit('update:modelValue', value)
  }
})

/**
 * 过滤树形数据，仅保留启用的类别
 * @param nodes 原始树节点数组
 * @returns 过滤后的树节点数组
 */
function filterEnabledCategories(nodes: CategoryTreeNode[]): CategoryTreeNode[] {
  return nodes
    .filter(node => node.status === 'enabled')
    .map(node => ({
      ...node,
      children: node.children ? filterEnabledCategories(node.children) : []
    }))
}

/**
 * 获取类别树数据
 */
async function fetchTreeData() {
  loading.value = true
  try {
    const res = await getCategoryTree()
    let data = res.data || []
    
    // 如果仅显示启用类别，进行过滤
    if (props.enabledOnly) {
      data = filterEnabledCategories(data)
    }
    
    treeData.value = data
  } catch (error) {
    console.error('获取物料类别树失败:', error)
    treeData.value = []
  } finally {
    loading.value = false
  }
}

/**
 * 在树形数据中查找指定ID的类别
 * @param nodes 树节点数组
 * @param id 类别ID
 * @returns 找到的类别节点或null
 */
function findCategoryById(nodes: CategoryTreeNode[], id: number): CategoryTreeNode | null {
  for (const node of nodes) {
    if (node.id === id) {
      return node
    }
    if (node.children && node.children.length > 0) {
      const found = findCategoryById(node.children, id)
      if (found) return found
    }
  }
  return null
}

/**
 * 处理选择变化
 * @param value 选中的值
 */
function handleChange(value: number | null) {
  const node = value ? findCategoryById(treeData.value, value) : null
  emit('change', value, node)
}

/**
 * 过滤节点方法
 * @param value 搜索值
 * @param data 节点数据
 * @returns 是否匹配
 */
function filterNode(value: string, data: CategoryTreeNode): boolean {
  if (!value) return true
  const searchValue = value.toLowerCase()
  return data.name.toLowerCase().includes(searchValue) || data.code.toLowerCase().includes(searchValue)
}

// 监听 enabledOnly 变化，重新获取数据
watch(
  () => props.enabledOnly,
  () => {
    fetchTreeData()
  }
)

// 组件挂载时获取数据
onMounted(() => {
  fetchTreeData()
})

/**
 * 刷新数据
 */
function refresh() {
  fetchTreeData()
}

/**
 * 获取当前选中的类别节点
 * @returns 选中的类别节点或null
 */
function getSelectedCategory(): CategoryTreeNode | null {
  if (!props.modelValue) return null
  return findCategoryById(treeData.value, props.modelValue)
}

// 暴露方法
defineExpose({
  refresh,
  getSelectedCategory
})
</script>

<style scoped>
.category-option {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.category-name {
  color: #303133;
}

.category-code {
  color: #909399;
  font-size: 12px;
}
</style>

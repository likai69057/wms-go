<template>
  <div class="material-category-container">
    <!-- 左侧：树形结构 -->
    <el-card class="tree-card" shadow="never">
      <template #header>
        <div class="card-header">
          <span>物料类别</span>
          <el-button type="primary" icon="Plus" size="small" @click="handleCreate">新增</el-button>
        </div>
      </template>

      <!-- 搜索框 -->
      <div class="search-box">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索编码或名称"
          clearable
          prefix-icon="Search"
          @input="handleSearchInput"
          @clear="handleSearchClear"
        />
      </div>

      <!-- 展开/折叠按钮 -->
      <div class="tree-actions">
        <el-button-group size="small">
          <el-button @click="handleExpandAll">
            <el-icon><ArrowDown /></el-icon>
            展开全部
          </el-button>
          <el-button @click="handleCollapseAll">
            <el-icon><ArrowUp /></el-icon>
            折叠全部
          </el-button>
        </el-button-group>
      </div>

      <!-- 树形结构 -->
      <div class="tree-wrapper">
        <el-tree
          ref="treeRef"
          v-loading="treeLoading"
          :data="treeData"
          :props="treeProps"
          :expand-on-click-node="false"
          :highlight-current="true"
          :default-expand-all="false"
          :filter-node-method="filterNode"
          :draggable="true"
          :allow-drop="allowDrop"
          node-key="id"
          @node-click="handleNodeClick"
          @node-drop="handleNodeDrop"
        >
          <template #default="{ data }">
            <div class="tree-node">
              <span class="node-label">
                <span class="node-name">{{ data.name }}</span>
                <span class="node-code">({{ data.code }})</span>
                <el-tag v-if="data.categoryType" type="primary" size="small" class="node-type">
                  {{ getCategoryTypeLabel(data.categoryType) }}
                </el-tag>
              </span>
              <span class="node-status">
                <el-tag
                  v-if="data.status === 'disabled'"
                  type="danger"
                  size="small"
                >
                  禁用
                </el-tag>
              </span>
            </div>
          </template>
        </el-tree>
        <el-empty v-if="!treeLoading && treeData.length === 0" description="暂无数据" />
      </div>
    </el-card>

    <!-- 类别编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEditMode ? '编辑类别' : '新增类别'"
      width="600px"
      :close-on-click-modal="false"
      @close="handleDialogClose"
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="formRules"
        label-width="100px"
        label-position="right"
      >
        <!-- 基本信息 -->
        <el-divider content-position="left">基本信息</el-divider>
        
        <el-form-item v-if="isEditMode" label="类别编码">
          <el-input :model-value="formData.code" disabled />
          <div class="form-tip">类别编码由系统自动生成，不可修改</div>
        </el-form-item>

        <el-form-item label="类别名称" prop="name">
          <el-input
            v-model="formData.name"
            placeholder="请输入类别名称"
            maxlength="100"
            show-word-limit
          />
        </el-form-item>

        <el-form-item label="类别类型" prop="categoryType">
          <el-select
            v-model="formData.categoryType"
            placeholder="请选择类别类型（可选）"
            style="width: 100%"
            clearable
          >
            <el-option
              v-for="item in categoryTypeOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
          <div class="form-tip">顶级类别建议设置类型，子类别可继承父类别类型</div>
        </el-form-item>

        <el-form-item label="父级类别" prop="parentId">
          <el-tree-select
            v-model="formData.parentId"
            :data="parentOptions"
            :props="{ label: 'name', value: 'id', children: 'children' }"
            placeholder="请选择父级类别（不选则为根类别）"
            clearable
            check-strictly
            :render-after-expand="false"
            style="width: 100%"
          />
        </el-form-item>

        <el-form-item label="备注" prop="remark">
          <el-input
            v-model="formData.remark"
            type="textarea"
            placeholder="请输入备注"
            :rows="3"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>

        <!-- 类别配置 -->
        <el-divider content-position="left">类别配置</el-divider>

        <el-form-item label="物料编码前缀" prop="config.materialCodePrefix">
          <el-input
            v-model="formData.config.materialCodePrefix"
            placeholder="如：YZ-（原纸）、FC-（辅材）"
            maxlength="20"
          />
          <div class="form-tip">该类别下物料编码的统一前缀</div>
        </el-form-item>

        <el-form-item label="计价方式" prop="config.pricingMethod">
          <el-select
            v-model="formData.config.pricingMethod"
            placeholder="请选择计价方式"
            style="width: 100%"
            clearable
          >
            <el-option
              v-for="item in pricingMethodOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>

        <el-form-item label="库存预警" prop="config.enableStockWarning">
          <el-switch
            v-model="formData.config.enableStockWarning"
            active-text="启用"
            inactive-text="禁用"
          />
          <div class="form-tip">启用后，该类别下的物料将参与库存预警检查</div>
        </el-form-item>
      </el-form>

      <template #footer>
        <div class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitLoading" @click="handleSubmit">
            {{ isEditMode ? '保存' : '创建' }}
          </el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 右侧：详情表单 -->
    <el-card class="detail-card" shadow="never">
      <template #header>
        <div class="card-header">
          <span>{{ selectedCategory ? '类别详情' : '请选择类别' }}</span>
          <div v-if="selectedCategory" class="header-actions">
            <el-button type="primary" icon="Edit" size="small" @click="handleEdit">编辑</el-button>
            <el-button
              :type="selectedCategory.status === 'enabled' ? 'warning' : 'success'"
              :icon="selectedCategory.status === 'enabled' ? 'Lock' : 'Unlock'"
              size="small"
              @click="handleToggleStatus"
            >
              {{ selectedCategory.status === 'enabled' ? '禁用' : '启用' }}
            </el-button>
            <el-button type="danger" icon="Delete" size="small" @click="handleDelete">删除</el-button>
          </div>
        </div>
      </template>

      <!-- 详情内容 -->
      <div v-if="selectedCategory" class="detail-content">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="类别编码">{{ selectedCategory.code }}</el-descriptions-item>
          <el-descriptions-item label="类别名称">{{ selectedCategory.name }}</el-descriptions-item>
          <el-descriptions-item label="类别类型">
            <el-tag v-if="selectedCategory.categoryType" type="primary" size="small">
              {{ getCategoryTypeLabel(selectedCategory.categoryType) }}
            </el-tag>
            <span v-else>-</span>
          </el-descriptions-item>
          <el-descriptions-item label="层级">{{ selectedCategory.level }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="selectedCategory.status === 'enabled' ? 'success' : 'danger'">
              {{ selectedCategory.status === 'enabled' ? '启用' : '禁用' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="排序序号">{{ selectedCategory.sortOrder }}</el-descriptions-item>
          <el-descriptions-item label="路径" :span="2">{{ selectedCategory.path }}</el-descriptions-item>
          <el-descriptions-item label="备注" :span="2">{{ selectedCategory.remark || '-' }}</el-descriptions-item>
        </el-descriptions>

        <!-- 类别配置 -->
        <div class="config-section">
          <h4>类别配置</h4>
          <el-descriptions :column="2" border v-if="selectedCategory.config">
            <el-descriptions-item label="物料编码前缀">
              {{ selectedCategory.config.materialCodePrefix || '-' }}
            </el-descriptions-item>
            <el-descriptions-item label="计价方式">
              {{ getPricingMethodLabel(selectedCategory.config.pricingMethod) }}
            </el-descriptions-item>
            <el-descriptions-item label="库存预警">
              <el-tag :type="selectedCategory.config.enableStockWarning ? 'success' : 'info'" size="small">
                {{ selectedCategory.config.enableStockWarning ? '已启用' : '未启用' }}
              </el-tag>
            </el-descriptions-item>
          </el-descriptions>
          <el-empty v-else description="暂无配置" :image-size="60" />
        </div>
      </div>

      <!-- 未选择提示 -->
      <el-empty v-else description="请在左侧选择一个类别查看详情" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type ElTree, type FormInstance, type FormRules } from 'element-plus'
import { ArrowDown, ArrowUp } from '@element-plus/icons-vue'
import {
  getCategoryTree,
  createCategory,
  updateCategory,
  deleteCategory,
  toggleCategoryStatus,
  moveCategory,
  type CategoryTreeNode,
  type CategoryType,
  type PricingMethod,
  type CreateCategoryRequest,
  type UpdateCategoryRequest,
  type MoveCategoryRequest
} from '@/api/materialCategory'

// 树形结构数据
const treeRef = ref<InstanceType<typeof ElTree>>()
const treeLoading = ref(false)
const treeData = ref<CategoryTreeNode[]>([])
const searchKeyword = ref('')

// 树形结构配置
const treeProps = {
  children: 'children',
  label: 'name'
}

// 选中的类别
const selectedCategory = ref<CategoryTreeNode | null>(null)

// ==================== 对话框相关 ====================

// 对话框状态
const dialogVisible = ref(false)
const isEditMode = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const parentOptions = ref<CategoryTreeNode[]>([])

// 表单数据
interface FormData {
  code: string
  name: string
  categoryType: CategoryType | ''
  parentId: number | null
  remark: string
  config: {
    materialCodePrefix: string
    pricingMethod: PricingMethod | ''
    enableStockWarning: boolean
  }
}

const initialFormData: FormData = {
  code: '',
  name: '',
  categoryType: '',
  parentId: null,
  remark: '',
  config: {
    materialCodePrefix: '',
    pricingMethod: '',
    enableStockWarning: false
  }
}

const formData = reactive<FormData>({ ...initialFormData })

// 当前编辑的类别ID
const editingCategoryId = ref<number | null>(null)

// 类别类型选项
const categoryTypeOptions = [
  { value: 'paper', label: '纸张' },
  { value: 'ink', label: '油墨' },
  { value: 'auxiliary', label: '辅料' },
  { value: 'packaging', label: '包装材料' },
  { value: 'other', label: '其他' }
]

// 计价方式选项
const pricingMethodOptions = [
  { value: 'by_quantity', label: '按数量' },
  { value: 'by_weight', label: '按重量' },
  { value: 'by_area', label: '按面积' }
]

// 表单验证规则
const formRules: FormRules = {
  name: [
    { required: true, message: '请输入类别名称', trigger: 'blur' },
    { min: 1, max: 100, message: '类别名称长度为1-100个字符', trigger: 'blur' }
  ],
  remark: [
    { max: 500, message: '备注长度不能超过500个字符', trigger: 'blur' }
  ]
}

// 计价方式标签映射
const pricingMethodLabels: Record<PricingMethod, string> = {
  by_quantity: '按数量',
  by_weight: '按重量',
  by_area: '按面积'
}

// 类别类型标签映射
const categoryTypeLabels: Record<CategoryType, string> = {
  paper: '纸张',
  ink: '油墨',
  auxiliary: '辅料',
  packaging: '包装材料',
  other: '其他'
}

// 获取计价方式标签
function getPricingMethodLabel(method?: PricingMethod): string {
  if (!method) return '-'
  return pricingMethodLabels[method] || method
}

// 获取类别类型标签
function getCategoryTypeLabel(type?: CategoryType | ''): string {
  if (!type) return '-'
  return categoryTypeLabels[type as CategoryType] || type
}

// 获取树形数据
async function fetchTreeData(keyword?: string) {
  treeLoading.value = true
  try {
    const res = await getCategoryTree(keyword)
    treeData.value = res.data || []
  } catch (error) {
    console.error('获取类别树失败:', error)
    ElMessage.error('获取类别树失败')
  } finally {
    treeLoading.value = false
  }
}

// 搜索输入处理（实时过滤）
let searchTimer: ReturnType<typeof setTimeout> | null = null
function handleSearchInput(value: string) {
  if (searchTimer) {
    clearTimeout(searchTimer)
  }
  searchTimer = setTimeout(() => {
    if (value) {
      // 使用后端搜索
      fetchTreeData(value)
    } else {
      // 清空时重新加载全部数据
      fetchTreeData()
    }
  }, 300)
}

// 清空搜索
function handleSearchClear() {
  fetchTreeData()
}

// 过滤节点（本地过滤，配合后端搜索使用）
function filterNode(value: string, data: CategoryTreeNode): boolean {
  if (!value) return true
  const keyword = value.toLowerCase()
  return (
    data.code.toLowerCase().includes(keyword) ||
    data.name.toLowerCase().includes(keyword)
  )
}

// 展开全部
function handleExpandAll() {
  const tree = treeRef.value
  if (!tree) return
  
  const nodes = tree.store?.nodesMap
  if (nodes) {
    Object.values(nodes).forEach((node: any) => {
      node.expanded = true
    })
  }
}

// 折叠全部
function handleCollapseAll() {
  const tree = treeRef.value
  if (!tree) return
  
  const nodes = tree.store?.nodesMap
  if (nodes) {
    Object.values(nodes).forEach((node: any) => {
      node.expanded = false
    })
  }
}

// 节点点击处理
function handleNodeClick(data: CategoryTreeNode) {
  selectedCategory.value = data
  // 高亮当前选中节点
  treeRef.value?.setCurrentKey(data.id)
}

// ==================== 拖拽排序相关 ====================

/**
 * 检查是否是节点的后代
 * @param node 要检查的节点
 * @param targetId 目标节点ID
 * @returns 如果 targetId 是 node 的后代则返回 true
 */
function isDescendant(node: CategoryTreeNode, targetId: number): boolean {
  if (node.id === targetId) return true
  if (node.children && node.children.length > 0) {
    return node.children.some(child => isDescendant(child, targetId))
  }
  return false
}

// 拖拽放置类型
type DropType = 'prev' | 'inner' | 'next' | 'before' | 'after' | 'none'

/**
 * 判断是否允许放置
 * 防止将节点拖拽到其子孙节点下（循环引用）
 * @param draggingNode 正在拖拽的节点
 * @param dropNode 目标放置节点
 * @param type 放置类型：'prev' | 'inner' | 'next'
 * @returns 是否允许放置
 */
function allowDrop(draggingNode: any, dropNode: any, type: DropType): boolean {
  const draggingData = draggingNode.data as CategoryTreeNode
  const dropData = dropNode.data as CategoryTreeNode
  
  // 如果是放置到节点内部（作为子节点），需要检查循环引用
  if (type === 'inner') {
    // 不能将节点拖拽到其自身或其后代节点内部
    if (isDescendant(draggingData, dropData.id)) {
      return false
    }
  }
  
  // 如果是放置到节点前后（同级），需要检查目标节点的父节点
  // 不能将节点拖拽到其后代节点的同级位置（因为这会使其成为后代的兄弟，间接成为后代的父节点的子节点）
  if (type === 'prev' || type === 'next' || type === 'before' || type === 'after') {
    // 获取目标节点的父节点
    const dropParent = dropNode.parent
    if (dropParent && dropParent.data) {
      const dropParentData = dropParent.data as CategoryTreeNode
      // 如果目标父节点是被拖拽节点的后代，则不允许
      if (isDescendant(draggingData, dropParentData.id)) {
        return false
      }
    }
  }
  
  return true
}

/**
 * 处理节点拖拽放置
 * @param draggingNode 被拖拽的节点
 * @param dropNode 目标节点
 * @param dropType 放置类型：'before' | 'after' | 'inner'
 * @param _ev 拖拽事件
 */
async function handleNodeDrop(
  draggingNode: any,
  dropNode: any,
  dropType: DropType,
  _ev: DragEvent
) {
  const draggingData = draggingNode.data as CategoryTreeNode
  const dropData = dropNode.data as CategoryTreeNode
  
  // 计算目标父节点ID和目标位置索引
  let targetParentId: number | null = null
  let targetIndex = 0
  
  if (dropType === 'inner') {
    // 放置到节点内部，目标父节点就是放置节点
    targetParentId = dropData.id
    // 作为第一个子节点
    targetIndex = 0
  } else {
    // 放置到节点前后，目标父节点是放置节点的父节点
    targetParentId = dropData.parentId
    
    // 获取同级节点列表来计算目标索引
    const siblings = dropNode.parent?.childNodes || []
    const dropIndex = siblings.findIndex((node: any) => node.data.id === dropData.id)
    
    if (dropType === 'before') {
      targetIndex = dropIndex
    } else {
      // dropType === 'after'
      targetIndex = dropIndex + 1
    }
  }
  
  // 调用移动 API
  try {
    const moveData: MoveCategoryRequest = {
      targetParentId,
      targetIndex
    }
    
    await moveCategory(draggingData.id, moveData)
    ElMessage.success('移动成功')
    
    // 刷新树形数据
    await fetchTreeData(searchKeyword.value || undefined)
    
    // 如果移动的是当前选中的类别，更新选中状态
    if (selectedCategory.value && selectedCategory.value.id === draggingData.id) {
      const updatedCategory = findCategoryById(treeData.value, draggingData.id)
      if (updatedCategory) {
        selectedCategory.value = updatedCategory
      }
    }
  } catch (error: any) {
    console.error('移动类别失败:', error)
    // 错误消息由请求拦截器处理，这里刷新树形数据恢复原状
    await fetchTreeData(searchKeyword.value || undefined)
  }
}

// 新增类别
async function handleCreate() {
  // 重置表单数据
  resetFormData()
  isEditMode.value = false
  editingCategoryId.value = null
  
  // 加载父级类别选项
  await loadParentOptions()
  
  dialogVisible.value = true
}

// 编辑类别
async function handleEdit() {
  if (!selectedCategory.value) return
  
  const category = selectedCategory.value
  
  // 设置表单数据
  formData.code = category.code
  formData.name = category.name
  formData.categoryType = category.categoryType || ''
  formData.parentId = category.parentId
  formData.remark = category.remark || ''
  
  // 设置配置数据
  if (category.config) {
    formData.config.materialCodePrefix = category.config.materialCodePrefix || ''
    formData.config.pricingMethod = category.config.pricingMethod || ''
    formData.config.enableStockWarning = category.config.enableStockWarning || false
  } else {
    formData.config.materialCodePrefix = ''
    formData.config.pricingMethod = ''
    formData.config.enableStockWarning = false
  }
  
  isEditMode.value = true
  editingCategoryId.value = category.id
  
  // 加载父级类别选项（排除当前类别及其子类别）
  await loadParentOptions(category.id)
  
  dialogVisible.value = true
}

// 重置表单数据
function resetFormData() {
  formData.code = ''
  formData.name = ''
  formData.categoryType = ''
  formData.parentId = null
  formData.remark = ''
  formData.config.materialCodePrefix = ''
  formData.config.pricingMethod = ''
  formData.config.enableStockWarning = false
}

// 加载父级类别选项
async function loadParentOptions(excludeId?: number) {
  try {
    const res = await getCategoryTree()
    // 如果是编辑模式，需要过滤掉当前类别及其子类别
    if (excludeId) {
      parentOptions.value = filterTreeExclude(res.data || [], excludeId)
    } else {
      parentOptions.value = res.data || []
    }
  } catch (error) {
    console.error('加载父级类别选项失败:', error)
    parentOptions.value = []
  }
}

// 过滤树形数据，排除指定ID及其子节点
function filterTreeExclude(nodes: CategoryTreeNode[], excludeId: number): CategoryTreeNode[] {
  return nodes
    .filter(node => node.id !== excludeId)
    .map(node => ({
      ...node,
      children: node.children ? filterTreeExclude(node.children, excludeId) : []
    }))
}

// 对话框关闭处理
function handleDialogClose() {
  formRef.value?.resetFields()
  resetFormData()
}

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return
  
  try {
    // 表单验证
    const valid = await formRef.value.validate()
    if (!valid) return
    
    submitLoading.value = true
    
    // 构建配置对象
    const config = {
      materialCodePrefix: formData.config.materialCodePrefix || '',
      pricingMethod: formData.config.pricingMethod || 'by_quantity',
      enableStockWarning: formData.config.enableStockWarning,
      extendedConfig: {}
    }
    
    if (isEditMode.value && editingCategoryId.value) {
      // 更新类别
      const updateData: UpdateCategoryRequest = {
        name: formData.name,
        categoryType: formData.categoryType || undefined,
        parentId: formData.parentId,
        remark: formData.remark,
        config: config
      }
      
      await updateCategory(editingCategoryId.value, updateData)
      ElMessage.success('更新成功')
    } else {
      // 创建类别（不需要传 code，后端自动生成）
      const createData: CreateCategoryRequest = {
        name: formData.name,
        categoryType: formData.categoryType || undefined,
        parentId: formData.parentId,
        remark: formData.remark,
        config: config
      }
      
      await createCategory(createData)
      ElMessage.success('创建成功')
    }
    
    // 关闭对话框
    dialogVisible.value = false
    
    // 刷新树形数据
    await fetchTreeData(searchKeyword.value || undefined)
    
    // 如果是编辑模式，更新选中的类别
    if (isEditMode.value && editingCategoryId.value && selectedCategory.value) {
      // 重新获取选中类别的最新数据
      const updatedCategory = findCategoryById(treeData.value, editingCategoryId.value)
      if (updatedCategory) {
        selectedCategory.value = updatedCategory
      }
    }
  } catch (error: any) {
    console.error('提交失败:', error)
    // 错误消息由请求拦截器处理
  } finally {
    submitLoading.value = false
  }
}

// 在树形数据中查找指定ID的类别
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

// 切换状态
async function handleToggleStatus() {
  if (!selectedCategory.value) return

  const category = selectedCategory.value
  const newStatus = category.status === 'enabled' ? 'disabled' : 'enabled'
  const action = newStatus === 'enabled' ? '启用' : '禁用'

  try {
    await ElMessageBox.confirm(
      `确定要${action}类别 "${category.name}" 吗？${newStatus === 'disabled' ? '禁用后，所有子类别也将被禁用。' : ''}`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await toggleCategoryStatus(category.id, { status: newStatus })
    ElMessage.success(`${action}成功`)
    
    // 刷新树形数据
    await fetchTreeData(searchKeyword.value || undefined)
    
    // 更新选中的类别状态
    if (selectedCategory.value && selectedCategory.value.id === category.id) {
      selectedCategory.value.status = newStatus
    }
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('切换状态失败:', error)
    }
  }
}

// 删除类别
async function handleDelete() {
  if (!selectedCategory.value) return

  const category = selectedCategory.value

  try {
    await ElMessageBox.confirm(
      `确定要删除类别 "${category.name}" 吗？删除后无法恢复。`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deleteCategory(category.id)
    ElMessage.success('删除成功')
    
    // 清空选中
    selectedCategory.value = null
    
    // 刷新树形数据
    await fetchTreeData(searchKeyword.value || undefined)
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
    }
  }
}

// 初始化
onMounted(() => {
  fetchTreeData()
})
</script>

<style scoped>
.material-category-container {
  display: flex;
  gap: 16px;
  height: 100%;
  padding: 0;
}

/* 左侧树形卡片 */
.tree-card {
  width: 350px;
  min-width: 300px;
  display: flex;
  flex-direction: column;
}

.tree-card :deep(.el-card__body) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 16px;
}

/* 右侧详情卡片 */
.detail-card {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.detail-card :deep(.el-card__body) {
  flex: 1;
  overflow: auto;
  padding: 16px;
}

/* 卡片头部 */
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 8px;
}

/* 搜索框 */
.search-box {
  margin-bottom: 12px;
}

/* 树形操作按钮 */
.tree-actions {
  margin-bottom: 12px;
  display: flex;
  justify-content: center;
}

/* 树形容器 */
.tree-wrapper {
  flex: 1;
  overflow: auto;
  border: 1px solid #ebeef5;
  border-radius: 4px;
  padding: 8px;
}

/* 树节点样式 */
.tree-node {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding-right: 8px;
}

.node-label {
  display: flex;
  align-items: center;
  gap: 4px;
}

.node-name {
  font-weight: 500;
}

.node-code {
  color: #909399;
  font-size: 12px;
}

.node-type {
  margin-left: 6px;
}

.node-status {
  margin-left: 8px;
}

/* 详情内容 */
.detail-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* 配置区域 */
.config-section {
  margin-top: 8px;
}

.config-section h4 {
  margin: 0 0 12px 0;
  color: #303133;
  font-size: 14px;
  font-weight: 600;
}

/* 高亮当前选中节点 */
:deep(.el-tree--highlight-current .el-tree-node.is-current > .el-tree-node__content) {
  background-color: #ecf5ff;
}

/* 树节点悬停效果 */
:deep(.el-tree-node__content:hover) {
  background-color: #f5f7fa;
}

/* 对话框表单样式 */
.form-tip {
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
  margin-top: 4px;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

/* 分割线样式 */
:deep(.el-divider--horizontal) {
  margin: 16px 0;
}

:deep(.el-divider__text) {
  font-size: 14px;
  font-weight: 500;
  color: #606266;
}
</style>

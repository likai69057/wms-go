<template>
  <div class="page-container">
    <el-row :gutter="16" class="dictionary-layout">
      <!-- 左侧面板：字典类型列表 -->
      <el-col :span="8">
        <el-card shadow="never" class="type-card">
          <template #header>
            <div class="card-header">
              <span>字典类型</span>
              <el-button type="primary" icon="Plus" size="small" @click="handleCreateType">新增</el-button>
            </div>
          </template>

          <!-- 搜索 -->
          <el-input
            v-model="typeSearchKeyword"
            placeholder="搜索类型编码或名称"
            clearable
            prefix-icon="Search"
            class="type-search"
            @input="handleTypeSearch"
          />

          <!-- 类型列表 -->
          <div v-loading="typeLoading" class="type-list">
            <div
              v-for="item in filteredTypeList"
              :key="item.id"
              :class="['type-item', { active: selectedType?.id === item.id }]"
              @click="handleSelectType(item)"
            >
              <div class="type-info">
                <div class="type-name">{{ item.name }}</div>
                <div class="type-code">{{ item.code }}</div>
              </div>
              <div class="type-actions">
                <el-tag size="small" type="info">{{ item.itemCount }}项</el-tag>
                <el-button type="primary" link icon="Edit" size="small" @click.stop="handleEditType(item)" />
                <el-button type="danger" link icon="Delete" size="small" @click.stop="handleDeleteType(item)" />
              </div>
            </div>
            <el-empty v-if="!typeLoading && filteredTypeList.length === 0" description="暂无字典类型" />
          </div>
        </el-card>
      </el-col>

      <!-- 右侧面板：字典项列表 -->
      <el-col :span="16">
        <el-card shadow="never" class="item-card">
          <template #header>
            <div class="card-header">
              <span>
                字典项
                <template v-if="selectedType">
                  - {{ selectedType.name }} ({{ selectedType.code }})
                </template>
              </span>
              <el-button
                type="primary"
                icon="Plus"
                size="small"
                :disabled="!selectedType"
                @click="handleCreateItem"
              >
                新增
              </el-button>
            </div>
          </template>

          <!-- 字典项表格 -->
          <el-table
            v-loading="itemLoading"
            :data="itemList"
            border
            stripe
            empty-text="请先选择左侧的字典类型"
          >
            <el-table-column prop="code" label="编码" width="150" />
            <el-table-column prop="name" label="名称" min-width="150" />
            <el-table-column prop="sortOrder" label="排序" width="100">
              <template #default="{ row }">
                <el-input-number
                  v-model="row.sortOrder"
                  :min="0"
                  :max="9999"
                  size="small"
                  controls-position="right"
                  @change="handleSortOrderChange(row)"
                />
              </template>
            </el-table-column>
            <el-table-column prop="status" label="状态" width="100">
              <template #default="{ row }">
                <el-switch
                  v-model="row.status"
                  active-value="enabled"
                  inactive-value="disabled"
                  @change="handleStatusChange(row)"
                />
              </template>
            </el-table-column>
            <el-table-column prop="remark" label="备注" min-width="150" show-overflow-tooltip />
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" link icon="Edit" @click="handleEditItem(row)">编辑</el-button>
                <el-button type="danger" link icon="Delete" @click="handleDeleteItem(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>

    <!-- 字典类型对话框 -->
    <el-dialog
      v-model="typeDialogVisible"
      :title="typeDialogTitle"
      width="500px"
      :close-on-click-modal="false"
      @closed="handleTypeDialogClosed"
    >
      <el-form
        ref="typeFormRef"
        :model="typeFormData"
        :rules="typeFormRules"
        label-width="100px"
      >
        <el-form-item label="类型编码" prop="code">
          <el-input
            v-model="typeFormData.code"
            placeholder="请输入类型编码（小写字母、数字、下划线）"
            :disabled="isEditType"
            maxlength="50"
          />
        </el-form-item>
        <el-form-item label="类型名称" prop="name">
          <el-input v-model="typeFormData.name" placeholder="请输入类型名称" maxlength="100" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input
            v-model="typeFormData.description"
            type="textarea"
            :rows="3"
            placeholder="请输入描述"
            maxlength="500"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="typeDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="typeSubmitLoading" @click="handleTypeSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 字典项对话框 -->
    <el-dialog
      v-model="itemDialogVisible"
      :title="itemDialogTitle"
      width="500px"
      :close-on-click-modal="false"
      @closed="handleItemDialogClosed"
    >
      <el-form
        ref="itemFormRef"
        :model="itemFormData"
        :rules="itemFormRules"
        label-width="100px"
      >
        <el-form-item label="字典项编码" prop="code">
          <el-input
            v-model="itemFormData.code"
            placeholder="请输入字典项编码"
            maxlength="50"
          />
        </el-form-item>
        <el-form-item label="字典项名称" prop="name">
          <el-input v-model="itemFormData.name" placeholder="请输入字典项名称" maxlength="100" />
        </el-form-item>
        <el-form-item label="排序序号" prop="sortOrder">
          <el-input-number
            v-model="itemFormData.sortOrder"
            :min="0"
            :max="9999"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="itemFormData.status">
            <el-radio value="enabled">启用</el-radio>
            <el-radio value="disabled">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注" prop="remark">
          <el-input
            v-model="itemFormData.remark"
            type="textarea"
            :rows="3"
            placeholder="请输入备注"
            maxlength="500"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="itemDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="itemSubmitLoading" @click="handleItemSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  getDictionaryTypes,
  createDictionaryType,
  updateDictionaryType,
  deleteDictionaryType,
  getDictionaryItems,
  createDictionaryItem,
  updateDictionaryItem,
  deleteDictionaryItem,
  type DictionaryTypeListItem,
  type DictionaryItem
} from '@/api/dictionary'

// ==================== 字典类型相关 ====================

const typeLoading = ref(false)
const typeList = ref<DictionaryTypeListItem[]>([])
const typeSearchKeyword = ref('')
const selectedType = ref<DictionaryTypeListItem | null>(null)

// 过滤后的类型列表
const filteredTypeList = computed(() => {
  if (!typeSearchKeyword.value) return typeList.value
  const keyword = typeSearchKeyword.value.toLowerCase()
  return typeList.value.filter(
    item => item.code.toLowerCase().includes(keyword) || item.name.toLowerCase().includes(keyword)
  )
})

// 类型对话框
const typeDialogVisible = ref(false)
const isEditType = ref(false)
const typeSubmitLoading = ref(false)
const typeFormRef = ref<FormInstance>()
const editingTypeId = ref<number | null>(null)

const typeDialogTitle = computed(() => (isEditType.value ? '编辑字典类型' : '新增字典类型'))

const typeFormData = reactive({
  code: '',
  name: '',
  description: ''
})

// 类型编码验证规则
const validateTypeCode = (_rule: any, value: string, callback: any) => {
  if (!value) {
    callback(new Error('请输入类型编码'))
  } else if (!/^[a-z0-9_]{2,50}$/.test(value)) {
    callback(new Error('类型编码只能包含小写字母、数字和下划线，长度2-50'))
  } else {
    callback()
  }
}

const typeFormRules: FormRules = {
  code: [{ required: true, validator: validateTypeCode, trigger: 'blur' }],
  name: [
    { required: true, message: '请输入类型名称', trigger: 'blur' },
    { min: 1, max: 100, message: '名称长度为1-100个字符', trigger: 'blur' }
  ]
}

// 获取字典类型列表
async function fetchTypeList() {
  typeLoading.value = true
  try {
    const res = await getDictionaryTypes({ page: 1, pageSize: 1000 })
    typeList.value = res.data.list || []
  } catch (error) {
    console.error('获取字典类型列表失败:', error)
    ElMessage.error('获取字典类型列表失败')
  } finally {
    typeLoading.value = false
  }
}

// 搜索类型
function handleTypeSearch() {
  // 搜索是前端过滤，不需要额外操作
}

// 选择类型
function handleSelectType(item: DictionaryTypeListItem) {
  selectedType.value = item
  fetchItemList()
}

// 新增类型
function handleCreateType() {
  isEditType.value = false
  editingTypeId.value = null
  typeDialogVisible.value = true
}

// 编辑类型
function handleEditType(row: DictionaryTypeListItem) {
  isEditType.value = true
  editingTypeId.value = row.id
  typeFormData.code = row.code
  typeFormData.name = row.name
  typeFormData.description = row.description || ''
  typeDialogVisible.value = true
}

// 类型对话框关闭
function handleTypeDialogClosed() {
  typeFormRef.value?.resetFields()
  typeFormData.code = ''
  typeFormData.name = ''
  typeFormData.description = ''
  editingTypeId.value = null
}

// 提交类型表单
async function handleTypeSubmit() {
  if (!typeFormRef.value) return

  await typeFormRef.value.validate(async (valid) => {
    if (!valid) return

    typeSubmitLoading.value = true
    try {
      if (isEditType.value && editingTypeId.value) {
        await updateDictionaryType(editingTypeId.value, {
          name: typeFormData.name,
          description: typeFormData.description
        })
        ElMessage.success('更新成功')
        // 如果编辑的是当前选中的类型，更新选中状态
        if (selectedType.value?.id === editingTypeId.value) {
          selectedType.value.name = typeFormData.name
          selectedType.value.description = typeFormData.description
        }
      } else {
        await createDictionaryType({
          code: typeFormData.code,
          name: typeFormData.name,
          description: typeFormData.description
        })
        ElMessage.success('创建成功')
      }
      typeDialogVisible.value = false
      fetchTypeList()
    } catch (error: any) {
      console.error('提交失败:', error)
      // 错误消息由请求拦截器处理
    } finally {
      typeSubmitLoading.value = false
    }
  })
}

// 删除类型
async function handleDeleteType(row: DictionaryTypeListItem) {
  try {
    await ElMessageBox.confirm(
      `确定要删除字典类型 "${row.name}" 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deleteDictionaryType(row.id)
    ElMessage.success('删除成功')

    // 如果删除的是当前选中的类型，清空选中状态和字典项列表
    if (selectedType.value?.id === row.id) {
      selectedType.value = null
      itemList.value = []
    }

    fetchTypeList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
      // 错误消息由请求拦截器处理
    }
  }
}

// ==================== 字典项相关 ====================

const itemLoading = ref(false)
const itemList = ref<DictionaryItem[]>([])

// 字典项对话框
const itemDialogVisible = ref(false)
const isEditItem = ref(false)
const itemSubmitLoading = ref(false)
const itemFormRef = ref<FormInstance>()
const editingItemId = ref<number | null>(null)

const itemDialogTitle = computed(() => (isEditItem.value ? '编辑字典项' : '新增字典项'))

const itemFormData = reactive({
  code: '',
  name: '',
  sortOrder: 0,
  status: 'enabled' as 'enabled' | 'disabled',
  remark: ''
})

const itemFormRules: FormRules = {
  code: [
    { required: true, message: '请输入字典项编码', trigger: 'blur' },
    { min: 1, max: 50, message: '编码长度为1-50个字符', trigger: 'blur' }
  ],
  name: [
    { required: true, message: '请输入字典项名称', trigger: 'blur' },
    { min: 1, max: 100, message: '名称长度为1-100个字符', trigger: 'blur' }
  ]
}

// 获取字典项列表
async function fetchItemList() {
  if (!selectedType.value) {
    itemList.value = []
    return
  }

  itemLoading.value = true
  try {
    const res = await getDictionaryItems(selectedType.value.code)
    itemList.value = res.data || []
  } catch (error) {
    console.error('获取字典项列表失败:', error)
    ElMessage.error('获取字典项列表失败')
  } finally {
    itemLoading.value = false
  }
}

// 新增字典项
function handleCreateItem() {
  if (!selectedType.value) {
    ElMessage.warning('请先选择字典类型')
    return
  }
  isEditItem.value = false
  editingItemId.value = null
  // 设置默认排序序号为当前最大值+1
  const maxSortOrder = itemList.value.length > 0
    ? Math.max(...itemList.value.map(item => item.sortOrder))
    : 0
  itemFormData.sortOrder = maxSortOrder + 1
  itemDialogVisible.value = true
}

// 编辑字典项
function handleEditItem(row: DictionaryItem) {
  isEditItem.value = true
  editingItemId.value = row.id
  itemFormData.code = row.code
  itemFormData.name = row.name
  itemFormData.sortOrder = row.sortOrder
  itemFormData.status = row.status
  itemFormData.remark = row.remark || ''
  itemDialogVisible.value = true
}

// 字典项对话框关闭
function handleItemDialogClosed() {
  itemFormRef.value?.resetFields()
  itemFormData.code = ''
  itemFormData.name = ''
  itemFormData.sortOrder = 0
  itemFormData.status = 'enabled'
  itemFormData.remark = ''
  editingItemId.value = null
}

// 提交字典项表单
async function handleItemSubmit() {
  if (!itemFormRef.value || !selectedType.value) return

  await itemFormRef.value.validate(async (valid) => {
    if (!valid) return

    itemSubmitLoading.value = true
    try {
      if (isEditItem.value && editingItemId.value) {
        await updateDictionaryItem(editingItemId.value, {
          code: itemFormData.code,
          name: itemFormData.name,
          sortOrder: itemFormData.sortOrder,
          status: itemFormData.status,
          remark: itemFormData.remark
        })
        ElMessage.success('更新成功')
      } else {
        await createDictionaryItem({
          typeId: selectedType.value!.id,
          typeCode: selectedType.value!.code,
          code: itemFormData.code,
          name: itemFormData.name,
          sortOrder: itemFormData.sortOrder,
          status: itemFormData.status,
          remark: itemFormData.remark
        })
        ElMessage.success('创建成功')
      }
      itemDialogVisible.value = false
      fetchItemList()
      // 刷新类型列表以更新itemCount
      fetchTypeList()
    } catch (error: any) {
      console.error('提交失败:', error)
      // 错误消息由请求拦截器处理
    } finally {
      itemSubmitLoading.value = false
    }
  })
}

// 删除字典项
async function handleDeleteItem(row: DictionaryItem) {
  try {
    await ElMessageBox.confirm(
      `确定要删除字典项 "${row.name}" 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deleteDictionaryItem(row.id)
    ElMessage.success('删除成功')
    fetchItemList()
    // 刷新类型列表以更新itemCount
    fetchTypeList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
      // 错误消息由请求拦截器处理
    }
  }
}

// 状态切换
async function handleStatusChange(row: DictionaryItem) {
  try {
    await updateDictionaryItem(row.id, { status: row.status })
    ElMessage.success(row.status === 'enabled' ? '已启用' : '已禁用')
  } catch (error) {
    console.error('状态更新失败:', error)
    // 恢复原状态
    row.status = row.status === 'enabled' ? 'disabled' : 'enabled'
  }
}

// 排序序号变更
async function handleSortOrderChange(row: DictionaryItem) {
  try {
    await updateDictionaryItem(row.id, { sortOrder: row.sortOrder })
    ElMessage.success('排序已更新')
    // 重新获取列表以保持排序
    fetchItemList()
  } catch (error) {
    console.error('排序更新失败:', error)
    // 重新获取列表以恢复原值
    fetchItemList()
  }
}

// 初始化
onMounted(() => {
  fetchTypeList()
})
</script>

<style scoped>
.page-container {
  height: 100%;
  padding: 0;
}

.dictionary-layout {
  height: 100%;
}

.type-card,
.item-card {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.type-card :deep(.el-card__body),
.item-card :deep(.el-card__body) {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.type-search {
  margin-bottom: 12px;
}

.type-list {
  flex: 1;
  overflow-y: auto;
}

.type-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  margin-bottom: 8px;
  border: 1px solid #ebeef5;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.2s;
}

.type-item:hover {
  background-color: #f5f7fa;
  border-color: #c0c4cc;
}

.type-item.active {
  background-color: #ecf5ff;
  border-color: #409eff;
}

.type-info {
  flex: 1;
  min-width: 0;
}

.type-name {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 4px;
}

.type-code {
  font-size: 12px;
  color: #909399;
}

.type-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.item-card :deep(.el-table) {
  flex: 1;
}
</style>

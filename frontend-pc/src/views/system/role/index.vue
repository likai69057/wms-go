<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>角色管理</span>
          <el-button type="primary" icon="Plus" @click="handleCreate">新增角色</el-button>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="角色名称">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入角色名称"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 角色列表 -->
      <el-table v-loading="loading" :data="roleList" border stripe>
        <el-table-column prop="id" label="ID" width="80" align="center" />
        <el-table-column prop="name" label="角色名称" min-width="150" />
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column prop="createdAt" label="创建时间" min-width="170" align="center" />
        <el-table-column label="操作" width="250" fixed="right" align="center">
          <template #default="{ row }">
            <el-button type="primary" link icon="Edit" @click="handleEdit(row)">编辑</el-button>
            <el-button type="success" link icon="Key" @click="handlePermission(row)">权限</el-button>
            <el-button type="danger" link icon="Delete" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="queryParams.page"
          v-model:page-size="queryParams.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 新增/编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="500px"
      :close-on-click-modal="false"
      @closed="handleDialogClosed"
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="formRules"
        label-width="80px"
      >
        <el-form-item label="角色名称" prop="name">
          <el-input
            v-model="formData.name"
            placeholder="请输入角色名称"
            maxlength="50"
          />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input
            v-model="formData.description"
            type="textarea"
            placeholder="请输入角色描述"
            maxlength="200"
            :rows="3"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 权限分配对话框 -->
    <el-dialog
      v-model="permissionDialogVisible"
      title="分配权限"
      width="600px"
      :close-on-click-modal="false"
      @closed="handlePermissionDialogClosed"
    >
      <div class="permission-dialog-content">
        <div class="permission-header">
          <span>角色：{{ currentRole?.name }}</span>
          <div class="permission-actions">
            <el-button size="small" @click="handleExpandAll">展开全部</el-button>
            <el-button size="small" @click="handleCollapseAll">收起全部</el-button>
            <el-button size="small" @click="handleSelectAll">全选</el-button>
            <el-button size="small" @click="handleDeselectAll">取消全选</el-button>
          </div>
        </div>
        <el-tree
          ref="permissionTreeRef"
          v-loading="permissionLoading"
          :data="permissionTree"
          :props="treeProps"
          show-checkbox
          node-key="id"
          :default-expand-all="false"
          :check-strictly="false"
          class="permission-tree"
        >
          <template #default="{ node, data }">
            <span class="tree-node">
              <el-icon v-if="data.icon" class="tree-icon">
                <component :is="data.icon" />
              </el-icon>
              <span>{{ node.label }}</span>
              <el-tag v-if="data.type === 'button'" size="small" type="info" class="tree-tag">按钮</el-tag>
            </span>
          </template>
        </el-tree>
      </div>
      <template #footer>
        <el-button @click="permissionDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="permissionSubmitLoading" @click="handlePermissionSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import type { ElTree } from 'element-plus'
import {
  getRoleList,
  getRoleDetail,
  createRole,
  updateRole,
  deleteRole,
  assignRolePermissions,
  getAllPermissions,
  type RoleListItem,
  type RoleQueryParams,
  type PermissionTreeNode
} from '@/api/role'

// 查询参数
const queryParams = reactive<RoleQueryParams>({
  page: 1,
  pageSize: 10,
  name: ''
})

// 列表数据
const loading = ref(false)
const roleList = ref<RoleListItem[]>([])
const total = ref(0)

// 对话框
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑角色' : '新增角色'))

// 表单数据
const formData = reactive({
  name: '',
  description: ''
})

// 表单验证规则
const formRules: FormRules = {
  name: [
    { required: true, message: '请输入角色名称', trigger: 'blur' },
    { min: 2, max: 50, message: '角色名称长度为2-50个字符', trigger: 'blur' }
  ],
  description: [
    { max: 200, message: '描述长度不能超过200个字符', trigger: 'blur' }
  ]
}

// 权限分配对话框
const permissionDialogVisible = ref(false)
const permissionLoading = ref(false)
const permissionSubmitLoading = ref(false)
const permissionTreeRef = ref<InstanceType<typeof ElTree>>()
const permissionTree = ref<PermissionTreeNode[]>([])
const currentRole = ref<RoleListItem | null>(null)

const treeProps = {
  children: 'children',
  label: 'name'
}

// 获取角色列表
async function fetchRoleList() {
  loading.value = true
  try {
    const res = await getRoleList(queryParams)
    roleList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取角色列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchRoleList()
}

// 重置搜索
function handleReset() {
  queryParams.name = ''
  queryParams.page = 1
  fetchRoleList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchRoleList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchRoleList()
}

// 新增角色
function handleCreate() {
  isEdit.value = false
  editingId.value = null
  dialogVisible.value = true
}

// 编辑角色
function handleEdit(row: RoleListItem) {
  isEdit.value = true
  editingId.value = row.id
  formData.name = row.name
  formData.description = row.description || ''
  dialogVisible.value = true
}

// 对话框关闭
function handleDialogClosed() {
  formRef.value?.resetFields()
  formData.name = ''
  formData.description = ''
  editingId.value = null
}

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return

  await formRef.value.validate(async (valid) => {
    if (!valid) return

    submitLoading.value = true
    try {
      if (isEdit.value && editingId.value) {
        await updateRole(editingId.value, {
          name: formData.name,
          description: formData.description
        })
        ElMessage.success('更新成功')
      } else {
        await createRole({
          name: formData.name,
          description: formData.description
        })
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchRoleList()
    } catch (error) {
      console.error('提交失败:', error)
    } finally {
      submitLoading.value = false
    }
  })
}

// 删除角色
async function handleDelete(row: RoleListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除角色 "${row.name}" 吗？删除后无法恢复。`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await deleteRole(row.id)
    ElMessage.success('删除成功')
    fetchRoleList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
    }
  }
}

// 打开权限分配对话框
async function handlePermission(row: RoleListItem) {
  currentRole.value = row
  permissionDialogVisible.value = true
  permissionLoading.value = true

  try {
    // 获取所有权限
    const permRes = await getAllPermissions()
    permissionTree.value = permRes.data || []

    // 获取角色已有权限
    const roleRes = await getRoleDetail(row.id)
    const checkedIds = roleRes.data.permissionIds || []

    // 等待树渲染完成后设置选中状态
    setTimeout(() => {
      if (permissionTreeRef.value) {
        // 只设置叶子节点为选中状态，避免父节点被自动选中
        const leafIds = getLeafNodeIds(permissionTree.value, checkedIds)
        permissionTreeRef.value.setCheckedKeys(leafIds)
      }
    }, 100)
  } catch (error) {
    console.error('获取权限数据失败:', error)
    ElMessage.error('获取权限数据失败')
  } finally {
    permissionLoading.value = false
  }
}

// 获取叶子节点ID（用于正确设置选中状态）
function getLeafNodeIds(nodes: PermissionTreeNode[], checkedIds: number[]): number[] {
  const leafIds: number[] = []
  const checkedSet = new Set(checkedIds)

  function traverse(nodeList: PermissionTreeNode[]) {
    for (const node of nodeList) {
      if (node.children && node.children.length > 0) {
        traverse(node.children)
      } else {
        // 叶子节点
        if (checkedSet.has(node.id)) {
          leafIds.push(node.id)
        }
      }
    }
  }

  traverse(nodes)
  return leafIds
}

// 权限对话框关闭
function handlePermissionDialogClosed() {
  currentRole.value = null
  permissionTree.value = []
  if (permissionTreeRef.value) {
    permissionTreeRef.value.setCheckedKeys([])
  }
}

// 展开全部
function handleExpandAll() {
  if (permissionTreeRef.value) {
    const nodes = permissionTreeRef.value.store.nodesMap
    for (const key in nodes) {
      nodes[key].expanded = true
    }
  }
}

// 收起全部
function handleCollapseAll() {
  if (permissionTreeRef.value) {
    const nodes = permissionTreeRef.value.store.nodesMap
    for (const key in nodes) {
      nodes[key].expanded = false
    }
  }
}

// 全选
function handleSelectAll() {
  if (permissionTreeRef.value) {
    const allIds = getAllNodeIds(permissionTree.value)
    permissionTreeRef.value.setCheckedKeys(allIds)
  }
}

// 取消全选
function handleDeselectAll() {
  if (permissionTreeRef.value) {
    permissionTreeRef.value.setCheckedKeys([])
  }
}

// 获取所有节点ID
function getAllNodeIds(nodes: PermissionTreeNode[]): number[] {
  const ids: number[] = []
  function traverse(nodeList: PermissionTreeNode[]) {
    for (const node of nodeList) {
      ids.push(node.id)
      if (node.children && node.children.length > 0) {
        traverse(node.children)
      }
    }
  }
  traverse(nodes)
  return ids
}

// 提交权限分配
async function handlePermissionSubmit() {
  if (!currentRole.value || !permissionTreeRef.value) return

  permissionSubmitLoading.value = true
  try {
    // 获取选中的节点（包括半选中的父节点）
    const checkedKeys = permissionTreeRef.value.getCheckedKeys() as number[]
    const halfCheckedKeys = permissionTreeRef.value.getHalfCheckedKeys() as number[]
    const allCheckedIds = [...checkedKeys, ...halfCheckedKeys]

    await assignRolePermissions(currentRole.value.id, allCheckedIds)
    ElMessage.success('权限分配成功')
    permissionDialogVisible.value = false
  } catch (error) {
    console.error('权限分配失败:', error)
  } finally {
    permissionSubmitLoading.value = false
  }
}

// 初始化
fetchRoleList()
</script>

<style scoped>
.page-container {
  height: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.search-form {
  margin-bottom: 16px;
}

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.permission-dialog-content {
  max-height: 400px;
  overflow-y: auto;
}

.permission-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid #ebeef5;
}

.permission-header span {
  font-weight: 500;
  color: #303133;
}

.permission-actions {
  display: flex;
  gap: 8px;
}

.permission-tree {
  background: transparent;
}

.tree-node {
  display: flex;
  align-items: center;
  gap: 6px;
}

.tree-icon {
  font-size: 16px;
  color: #909399;
}

.tree-tag {
  margin-left: 8px;
}

:deep(.el-tree-node__content) {
  height: 32px;
}
</style>

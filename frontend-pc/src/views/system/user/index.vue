<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>用户管理</span>
          <el-button
            v-if="hasCreatePermission"
            type="primary"
            icon="Plus"
            @click="handleCreate"
          >
            新增用户
          </el-button>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="用户名">
          <el-input
            v-model="queryParams.username"
            placeholder="请输入用户名"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="姓名">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入姓名"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 120px">
            <el-option label="启用" :value="1" />
            <el-option label="禁用" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 用户列表 -->
      <el-table v-loading="loading" :data="userList" border stripe header-cell-class-name="table-header-center" cell-class-name="table-cell-center">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" min-width="120" />
        <el-table-column prop="name" label="姓名" min-width="120" />
        <el-table-column prop="phone" label="手机号" min-width="130" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" min-width="170" />
        <el-table-column v-if="hasAnyActionPermission" label="操作" width="350" fixed="right">
          <template #default="{ row }">
            <div class="action-buttons">
              <div class="action-row">
                <el-button
                  v-if="hasEditPermission"
                  type="primary"
                  link
                  icon="Edit"
                  @click="handleEdit(row)"
                >
                  编辑
                </el-button>
                <el-button
                  v-if="hasAssignRolePermission"
                  type="success"
                  link
                  icon="UserFilled"
                  @click="handleAssignRole(row)"
                >
                  分配角色
                </el-button>
                <el-button
                  v-if="hasStatusPermission"
                  :type="row.status === 1 ? 'warning' : 'success'"
                  link
                  :icon="row.status === 1 ? 'Lock' : 'Unlock'"
                  @click="handleToggleStatus(row)"
                >
                  {{ row.status === 1 ? '禁用' : '启用' }}
                </el-button>
              </div>
              <div class="action-row">
                <el-button
                  v-if="hasResetPwdPermission"
                  type="info"
                  link
                  icon="Key"
                  @click="handleResetPassword(row)"
                >
                  重置密码
                </el-button>
                <el-button
                  v-if="hasDeletePermission"
                  type="danger"
                  link
                  icon="Delete"
                  @click="handleDelete(row)"
                >
                  删除
                </el-button>
              </div>
            </div>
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
        <el-form-item label="用户名" prop="username">
          <el-input
            v-model="formData.username"
            placeholder="请输入用户名"
            :disabled="isEdit"
            maxlength="50"
          />
        </el-form-item>
        <el-form-item v-if="!isEdit" label="密码" prop="password">
          <el-input
            v-model="formData.password"
            type="password"
            placeholder="请输入密码"
            show-password
            maxlength="50"
          />
        </el-form-item>
        <el-form-item label="姓名" prop="name">
          <el-input v-model="formData.name" placeholder="请输入姓名" maxlength="50" />
        </el-form-item>
        <el-form-item label="手机号" prop="phone">
          <el-input v-model="formData.phone" placeholder="请输入手机号" maxlength="20" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 重置密码对话框 -->
    <el-dialog
      v-model="resetPwdDialogVisible"
      title="重置密码"
      width="400px"
      :close-on-click-modal="false"
      @closed="handleResetPwdDialogClosed"
    >
      <el-form
        ref="resetPwdFormRef"
        :model="resetPwdForm"
        :rules="resetPwdRules"
        label-width="80px"
      >
        <el-form-item label="用户">
          <span>{{ resetPwdUser?.username }} ({{ resetPwdUser?.name }})</span>
        </el-form-item>
        <el-form-item label="新密码" prop="newPassword">
          <el-input
            v-model="resetPwdForm.newPassword"
            type="password"
            placeholder="请输入新密码"
            show-password
            maxlength="50"
          />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input
            v-model="resetPwdForm.confirmPassword"
            type="password"
            placeholder="请再次输入新密码"
            show-password
            maxlength="50"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="resetPwdDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="resetPwdLoading" @click="handleResetPwdSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 分配角色对话框 -->
    <el-dialog
      v-model="roleDialogVisible"
      title="分配角色"
      width="500px"
      :close-on-click-modal="false"
      @closed="handleRoleDialogClosed"
    >
      <div class="role-dialog-content">
        <div class="role-header">
          <span>用户：{{ currentUser?.username }} ({{ currentUser?.name }})</span>
        </div>
        <el-checkbox-group v-model="selectedRoleIds" v-loading="roleLoading" class="role-checkbox-group">
          <el-checkbox
            v-for="role in roleList"
            :key="role.id"
            :value="role.id"
            class="role-checkbox"
          >
            <div class="role-item">
              <span class="role-name">{{ role.name }}</span>
              <span v-if="role.description" class="role-desc">{{ role.description }}</span>
            </div>
          </el-checkbox>
        </el-checkbox-group>
        <el-empty v-if="!roleLoading && roleList.length === 0" description="暂无可分配的角色" />
      </div>
      <template #footer>
        <el-button @click="roleDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="roleSubmitLoading" @click="handleRoleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { useUserStore } from '@/stores/user'
import {
  getUserList,
  createUser,
  updateUser,
  deleteUser,
  updateUserStatus,
  resetUserPassword,
  type UserListItem,
  type UserQueryParams
} from '@/api/user'
import {
  getRoleList,
  getUserRoles,
  assignUserRoles,
  type RoleListItem
} from '@/api/role'

const userStore = useUserStore()

// 权限检查
const hasCreatePermission = computed(() => userStore.hasPermission('system:user:create'))
const hasEditPermission = computed(() => userStore.hasPermission('system:user:update'))
const hasDeletePermission = computed(() => userStore.hasPermission('system:user:delete'))
const hasStatusPermission = computed(() => userStore.hasPermission('system:user:status'))
const hasResetPwdPermission = computed(() => userStore.hasPermission('system:user:password'))
const hasAssignRolePermission = computed(() => userStore.hasPermission('system:role:permission'))

// 是否有任何操作权限（用于控制操作列的显示）
const hasAnyActionPermission = computed(() => {
  return hasEditPermission.value ||
    hasDeletePermission.value ||
    hasStatusPermission.value ||
    hasResetPwdPermission.value ||
    hasAssignRolePermission.value
})

// 查询参数
const queryParams = reactive<UserQueryParams>({
  page: 1,
  pageSize: 10,
  username: '',
  name: '',
  status: undefined
})

// 列表数据
const loading = ref(false)
const userList = ref<UserListItem[]>([])
const total = ref(0)

// 对话框
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const editingId = ref<number | null>(null)

const dialogTitle = computed(() => (isEdit.value ? '编辑用户' : '新增用户'))

// 表单数据
const formData = reactive({
  username: '',
  password: '',
  name: '',
  phone: ''
})

// 表单验证规则
const formRules = computed<FormRules>(() => ({
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 50, message: '用户名长度为3-50个字符', trigger: 'blur' }
  ],
  password: isEdit.value
    ? []
    : [
        { required: true, message: '请输入密码', trigger: 'blur' },
        { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
      ],
  name: [
    { required: true, message: '请输入姓名', trigger: 'blur' },
    { max: 50, message: '姓名长度不能超过50个字符', trigger: 'blur' }
  ],
  phone: [{ max: 20, message: '手机号长度不能超过20个字符', trigger: 'blur' }]
}))

// 重置密码对话框
const resetPwdDialogVisible = ref(false)
const resetPwdLoading = ref(false)
const resetPwdFormRef = ref<FormInstance>()
const resetPwdUser = ref<UserListItem | null>(null)

const resetPwdForm = reactive({
  newPassword: '',
  confirmPassword: ''
})

const validateConfirmPassword = (_rule: any, value: string, callback: any) => {
  if (value !== resetPwdForm.newPassword) {
    callback(new Error('两次输入的密码不一致'))
  } else {
    callback()
  }
}

const resetPwdRules: FormRules = {
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' }
  ]
}

// 分配角色对话框
const roleDialogVisible = ref(false)
const roleLoading = ref(false)
const roleSubmitLoading = ref(false)
const currentUser = ref<UserListItem | null>(null)
const roleList = ref<RoleListItem[]>([])
const selectedRoleIds = ref<number[]>([])

// 获取用户列表
async function fetchUserList() {
  loading.value = true
  try {
    const res = await getUserList(queryParams)
    userList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取用户列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchUserList()
}

// 重置搜索
function handleReset() {
  queryParams.username = ''
  queryParams.name = ''
  queryParams.status = undefined
  queryParams.page = 1
  fetchUserList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchUserList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchUserList()
}

// 新增用户
function handleCreate() {
  isEdit.value = false
  editingId.value = null
  dialogVisible.value = true
}

// 编辑用户
function handleEdit(row: UserListItem) {
  isEdit.value = true
  editingId.value = row.id
  formData.username = row.username
  formData.name = row.name
  formData.phone = row.phone || ''
  formData.password = ''
  dialogVisible.value = true
}

// 对话框关闭
function handleDialogClosed() {
  formRef.value?.resetFields()
  formData.username = ''
  formData.password = ''
  formData.name = ''
  formData.phone = ''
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
        await updateUser(editingId.value, {
          name: formData.name,
          phone: formData.phone
        })
        ElMessage.success('更新成功')
      } else {
        await createUser({
          username: formData.username,
          password: formData.password,
          name: formData.name,
          phone: formData.phone
        })
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchUserList()
    } catch (error) {
      console.error('提交失败:', error)
    } finally {
      submitLoading.value = false
    }
  })
}

// 切换用户状态
async function handleToggleStatus(row: UserListItem) {
  const newStatus = row.status === 1 ? 0 : 1
  const action = newStatus === 1 ? '启用' : '禁用'

  try {
    await ElMessageBox.confirm(`确定要${action}用户 "${row.username}" 吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await updateUserStatus(row.id, newStatus as 0 | 1)
    ElMessage.success(`${action}成功`)
    fetchUserList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('更新状态失败:', error)
    }
  }
}

// 删除用户
async function handleDelete(row: UserListItem) {
  try {
    await ElMessageBox.confirm(`确定要删除用户 "${row.username}" 吗？删除后无法恢复。`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await deleteUser(row.id)
    ElMessage.success('删除成功')
    fetchUserList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
    }
  }
}

// 打开重置密码对话框
function handleResetPassword(row: UserListItem) {
  resetPwdUser.value = row
  resetPwdDialogVisible.value = true
}

// 重置密码对话框关闭
function handleResetPwdDialogClosed() {
  resetPwdFormRef.value?.resetFields()
  resetPwdForm.newPassword = ''
  resetPwdForm.confirmPassword = ''
  resetPwdUser.value = null
}

// 提交重置密码
async function handleResetPwdSubmit() {
  if (!resetPwdFormRef.value || !resetPwdUser.value) return

  await resetPwdFormRef.value.validate(async (valid) => {
    if (!valid) return

    resetPwdLoading.value = true
    try {
      await resetUserPassword(resetPwdUser.value!.id, {
        newPassword: resetPwdForm.newPassword
      })
      ElMessage.success('密码重置成功')
      resetPwdDialogVisible.value = false
    } catch (error) {
      console.error('重置密码失败:', error)
    } finally {
      resetPwdLoading.value = false
    }
  })
}

// 打开分配角色对话框
async function handleAssignRole(row: UserListItem) {
  currentUser.value = row
  roleDialogVisible.value = true
  roleLoading.value = true

  try {
    // 获取所有角色
    const rolesRes = await getRoleList({ page: 1, pageSize: 100 })
    roleList.value = rolesRes.data.list || []

    // 获取用户已有角色
    const userRolesRes = await getUserRoles(row.id)
    selectedRoleIds.value = userRolesRes.data || []
  } catch (error) {
    console.error('获取角色数据失败:', error)
    ElMessage.error('获取角色数据失败')
  } finally {
    roleLoading.value = false
  }
}

// 分配角色对话框关闭
function handleRoleDialogClosed() {
  currentUser.value = null
  roleList.value = []
  selectedRoleIds.value = []
}

// 提交分配角色
async function handleRoleSubmit() {
  if (!currentUser.value) return

  roleSubmitLoading.value = true
  try {
    await assignUserRoles(currentUser.value.id, selectedRoleIds.value)
    ElMessage.success('角色分配成功')
    roleDialogVisible.value = false
  } catch (error) {
    console.error('角色分配失败:', error)
  } finally {
    roleSubmitLoading.value = false
  }
}

// 初始化
fetchUserList()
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

.action-buttons {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.action-row {
  display: flex;
  justify-content: space-evenly;
}

:deep(.table-header-center) {
  text-align: center !important;
}

:deep(.table-cell-center) {
  text-align: center !important;
}

/* 分配角色对话框样式 */
.role-dialog-content {
  min-height: 150px;
}

.role-header {
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid #ebeef5;
  font-weight: 500;
  color: #303133;
}

.role-checkbox-group {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.role-checkbox {
  margin-right: 0 !important;
  height: auto !important;
}

.role-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.role-name {
  font-size: 14px;
  color: #303133;
}

.role-desc {
  font-size: 12px;
  color: #909399;
}
</style>

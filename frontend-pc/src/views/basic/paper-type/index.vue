<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>纸质管理</span>
          <el-button type="primary" icon="Plus" @click="handleCreate">新增纸质</el-button>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="纸质名称">
          <el-input v-model="queryParams.name" placeholder="请输入名称" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="所属类别" style="width: 320px">
          <MaterialCategorySelector
            v-model="queryParams.categoryId"
            :enabled-only="false"
            placeholder="请选择类别"
            clearable
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="请选择" clearable style="width: 120px">
            <el-option label="启用" value="enabled" />
            <el-option label="禁用" value="disabled" />
          </el-select>
        </el-form-item>
        <el-form-item label="品牌">
          <el-input v-model="queryParams.brand" placeholder="请输入品牌" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 列表 -->
      <el-table v-loading="loading" :data="list" border stripe>
        <el-table-column prop="code" label="纸质编码" min-width="130" />
        <el-table-column prop="name" label="纸质名称" min-width="160" />
        <el-table-column prop="categoryName" label="所属类别" width="120" />
        <el-table-column prop="paperKind" label="纸张类型" width="100">
          <template #default="{ row }">
            {{ getPaperKindName(row.paperKind) }}
          </template>
        </el-table-column>
        <el-table-column prop="grammage" label="克重(g/m²)" width="110" align="right" />
        <el-table-column prop="brand" label="品牌" width="100">
          <template #default="{ row }">
            {{ row.brand || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="origin" label="产地" width="100">
          <template #default="{ row }">
            {{ row.origin || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="80" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === 'enabled' ? 'success' : 'danger'" size="small">
              {{ row.status === 'enabled' ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdBy" label="创建人" width="100">
          <template #default="{ row }">
            {{ row.createdBy || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="updatedAt" label="更新时间" width="160" />
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link icon="Edit" @click="handleEdit(row)">编辑</el-button>
            <el-button
              :type="row.status === 'enabled' ? 'warning' : 'success'"
              link
              @click="handleToggleStatus(row)"
            >
              {{ row.status === 'enabled' ? '禁用' : '启用' }}
            </el-button>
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
    <PaperTypeForm
      v-model:visible="formDialogVisible"
      :paper-type-id="editingId"
      @success="handleFormSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { MaterialCategorySelector } from '@/components'
import {
  getPaperTypeList,
  updatePaperType,
  deletePaperType,
  type PaperType,
  type PaperTypeQueryParams
} from '@/api/paperType'
import PaperTypeForm from './components/PaperTypeForm.vue'

// 查询参数
const queryParams = reactive<PaperTypeQueryParams>({
  page: 1,
  pageSize: 10,
  name: '',
  categoryId: undefined,
  status: undefined,
  brand: ''
})

// 纸张类型名称映射
const paperKindMap: Record<string, string> = {
  coated: '铜版纸',
  whiteboard: '白卡纸',
  kraft: '牛皮纸',
  corrugated: '瓦楞纸',
  offset: '胶版纸',
  newsprint: '新闻纸',
  other: '其他'
}

function getPaperKindName(kind?: string): string {
  return kind ? paperKindMap[kind] || kind : '-'
}

// 列表状态
const loading = ref(false)
const list = ref<PaperType[]>([])
const total = ref(0)

// 表单对话框状态
const formDialogVisible = ref(false)
const editingId = ref<number | null>(null)

/**
 * 获取纸质列表
 */
async function fetchList() {
  loading.value = true
  try {
    const res = await getPaperTypeList(queryParams)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取纸质列表失败:', error)
  } finally {
    loading.value = false
  }
}

/**
 * 搜索
 */
function handleSearch() {
  queryParams.page = 1
  fetchList()
}

/**
 * 重置搜索条件
 */
function handleReset() {
  queryParams.name = ''
  queryParams.categoryId = undefined
  queryParams.status = undefined
  queryParams.brand = ''
  queryParams.page = 1
  fetchList()
}

/**
 * 每页条数变化
 */
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchList()
}

/**
 * 当前页变化
 */
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchList()
}

/**
 * 新增纸质
 */
function handleCreate() {
  editingId.value = null
  formDialogVisible.value = true
}

/**
 * 编辑纸质
 */
function handleEdit(row: PaperType) {
  editingId.value = row.id
  formDialogVisible.value = true
}

/**
 * 切换启用/禁用状态
 */
async function handleToggleStatus(row: PaperType) {
  const newStatus = row.status === 'enabled' ? 'disabled' : 'enabled'
  const action = newStatus === 'enabled' ? '启用' : '禁用'

  try {
    await ElMessageBox.confirm(
      `确定要${action}纸质 "${row.name}" 吗？`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updatePaperType(row.id, {
      name: row.name,
      categoryId: row.categoryId,
      paperKind: row.paperKind,
      grammage: row.grammage,
      brand: row.brand || undefined,
      origin: row.origin || undefined,
      status: newStatus,
      remark: row.remark || undefined
    })
    ElMessage.success(`${action}成功`)
    fetchList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('切换状态失败:', error)
    }
  }
}

/**
 * 删除纸质
 */
async function handleDelete(row: PaperType) {
  try {
    await ElMessageBox.confirm(
      `确定要删除纸质 "${row.name}" 吗？删除后无法恢复。`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deletePaperType(row.id)
    ElMessage.success('删除成功')
    fetchList()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
    }
  }
}

/**
 * 表单提交成功回调
 */
function handleFormSuccess() {
  fetchList()
}

// 初始化
onMounted(() => {
  fetchList()
})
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
</style>

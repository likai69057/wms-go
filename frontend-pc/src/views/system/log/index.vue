<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <span>操作日志</span>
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
        <el-form-item label="操作类型">
          <el-select v-model="queryParams.operationType" placeholder="全部" clearable style="width: 140px">
            <el-option
              v-for="item in operationTypes"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="操作时间">
          <el-date-picker
            v-model="dateRange"
            type="datetimerange"
            range-separator="至"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
            value-format="YYYY-MM-DD HH:mm:ss"
            :shortcuts="dateShortcuts"
            style="width: 360px"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 日志列表 -->
      <el-table
        v-loading="loading"
        :data="logList"
        border
        stripe
        header-cell-class-name="table-header-center"
        cell-class-name="table-cell-center"
      >
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="操作人" min-width="100" />
        <el-table-column prop="operationType" label="操作类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getOperationTypeTag(row.operationType)">
              {{ getOperationTypeLabel(row.operationType) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="operationContent" label="操作内容" min-width="200" show-overflow-tooltip />
        <el-table-column prop="requestMethod" label="请求方式" width="90">
          <template #default="{ row }">
            <el-tag :type="getMethodTag(row.requestMethod)" size="small">
              {{ row.requestMethod }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="requestUrl" label="请求地址" min-width="180" show-overflow-tooltip />
        <el-table-column prop="responseCode" label="状态码" width="80">
          <template #default="{ row }">
            <el-tag :type="row.responseCode === 200 ? 'success' : 'danger'" size="small">
              {{ row.responseCode }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="duration" label="耗时(ms)" width="90" />
        <el-table-column prop="ipAddress" label="IP地址" width="130" />
        <el-table-column prop="createdAt" label="操作时间" width="170" />
        <el-table-column label="操作" width="80" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link icon="View" @click="handleViewDetail(row)">详情</el-button>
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

    <!-- 详情对话框 -->
    <el-dialog
      v-model="detailDialogVisible"
      title="日志详情"
      width="700px"
      :close-on-click-modal="true"
    >
      <el-descriptions v-if="logDetail" :column="2" border>
        <el-descriptions-item label="日志ID">{{ logDetail.id }}</el-descriptions-item>
        <el-descriptions-item label="操作人">{{ logDetail.username }}</el-descriptions-item>
        <el-descriptions-item label="操作类型">
          <el-tag :type="getOperationTypeTag(logDetail.operationType)">
            {{ getOperationTypeLabel(logDetail.operationType) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="操作时间">{{ logDetail.createdAt }}</el-descriptions-item>
        <el-descriptions-item label="请求方式">
          <el-tag :type="getMethodTag(logDetail.requestMethod)" size="small">
            {{ logDetail.requestMethod }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="状态码">
          <el-tag :type="logDetail.responseCode === 200 ? 'success' : 'danger'" size="small">
            {{ logDetail.responseCode }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="请求地址" :span="2">{{ logDetail.requestUrl }}</el-descriptions-item>
        <el-descriptions-item label="操作内容" :span="2">{{ logDetail.operationContent }}</el-descriptions-item>
        <el-descriptions-item label="IP地址">{{ logDetail.ipAddress }}</el-descriptions-item>
        <el-descriptions-item label="耗时">{{ logDetail.duration }} ms</el-descriptions-item>
        <el-descriptions-item label="User-Agent" :span="2">
          <span class="user-agent-text">{{ logDetail.userAgent || '-' }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="请求参数" :span="2">
          <pre v-if="logDetail.requestParams" class="request-params">{{ formatJson(logDetail.requestParams) }}</pre>
          <span v-else>-</span>
        </el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import {
  getOperationLogList,
  getOperationLogDetail,
  getOperationTypes,
  type OperationLogListItem,
  type OperationLogDetail,
  type OperationLogQueryParams,
  type OperationTypeOption
} from '@/api/operationLog'

// 操作类型列表
const operationTypes = ref<OperationTypeOption[]>([])

// 查询参数
const queryParams = reactive<OperationLogQueryParams>({
  page: 1,
  pageSize: 10,
  username: '',
  operationType: undefined,
  startTime: undefined,
  endTime: undefined
})

// 日期范围
const dateRange = ref<[string, string] | null>(null)

// 日期快捷选项
const dateShortcuts = [
  {
    text: '今天',
    value: () => {
      const today = new Date()
      today.setHours(0, 0, 0, 0)
      const end = new Date()
      end.setHours(23, 59, 59, 999)
      return [today, end]
    }
  },
  {
    text: '最近7天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 7)
      return [start, end]
    }
  },
  {
    text: '最近30天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 30)
      return [start, end]
    }
  }
]

// 列表数据
const loading = ref(false)
const logList = ref<OperationLogListItem[]>([])
const total = ref(0)

// 详情对话框
const detailDialogVisible = ref(false)
const logDetail = ref<OperationLogDetail | null>(null)

// 获取操作类型标签颜色
function getOperationTypeTag(type: string): string {
  const tagMap: Record<string, string> = {
    login: 'success',
    logout: 'info',
    create: 'primary',
    update: 'warning',
    delete: 'danger',
    inbound: 'success',
    outbound: 'primary',
    putaway: 'success',
    pick: 'primary',
    transfer: 'warning',
    split: 'warning',
    scrap: 'danger',
    inventory: 'info',
    adjustment: 'warning',
    freeze: 'danger',
    unfreeze: 'success',
    quality_change: 'warning'
  }
  return tagMap[type] || 'info'
}

// 获取操作类型标签文本
function getOperationTypeLabel(type: string): string {
  const item = operationTypes.value.find(t => t.value === type)
  return item?.label || type
}

// 获取请求方法标签颜色
function getMethodTag(method: string): string {
  const tagMap: Record<string, string> = {
    GET: 'success',
    POST: 'primary',
    PUT: 'warning',
    DELETE: 'danger'
  }
  return tagMap[method] || 'info'
}

// 格式化JSON
function formatJson(jsonStr: string): string {
  try {
    const obj = JSON.parse(jsonStr)
    return JSON.stringify(obj, null, 2)
  } catch {
    return jsonStr
  }
}

// 获取操作类型列表
async function fetchOperationTypes() {
  try {
    const res = await getOperationTypes()
    operationTypes.value = res.data || []
  } catch (error) {
    console.error('获取操作类型列表失败:', error)
  }
}

// 获取日志列表
async function fetchLogList() {
  loading.value = true
  try {
    // 处理日期范围
    if (dateRange.value && dateRange.value.length === 2) {
      queryParams.startTime = dateRange.value[0]
      queryParams.endTime = dateRange.value[1]
    } else {
      queryParams.startTime = undefined
      queryParams.endTime = undefined
    }

    const res = await getOperationLogList(queryParams)
    logList.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取操作日志列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchLogList()
}

// 重置搜索
function handleReset() {
  queryParams.username = ''
  queryParams.operationType = undefined
  dateRange.value = null
  queryParams.startTime = undefined
  queryParams.endTime = undefined
  queryParams.page = 1
  fetchLogList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchLogList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchLogList()
}

// 查看详情
async function handleViewDetail(row: OperationLogListItem) {
  try {
    const res = await getOperationLogDetail(row.id)
    logDetail.value = res.data
    detailDialogVisible.value = true
  } catch (error) {
    console.error('获取日志详情失败:', error)
  }
}

// 初始化
onMounted(() => {
  fetchOperationTypes()
  fetchLogList()
})
</script>

<style scoped>
.page-container {
  height: 100%;
}

.search-form {
  margin-bottom: 16px;
}

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

:deep(.table-header-center) {
  text-align: center !important;
}

:deep(.table-cell-center) {
  text-align: center !important;
}

.user-agent-text {
  word-break: break-all;
  font-size: 12px;
  color: #606266;
}

.request-params {
  margin: 0;
  padding: 8px;
  background-color: #f5f7fa;
  border-radius: 4px;
  font-size: 12px;
  max-height: 200px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>

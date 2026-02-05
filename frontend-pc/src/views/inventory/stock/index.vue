<template>
  <div class="page-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>库存查询</span>
          <div class="header-buttons">
            <el-button type="success" icon="Download" @click="handleExport">导出</el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :model="queryParams" inline class="search-form">
        <el-form-item label="成品编码">
          <el-input
            v-model="queryParams.productCode"
            placeholder="请输入成品编码"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="成品名称">
          <el-input
            v-model="queryParams.productName"
            placeholder="请输入成品名称"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="仓库">
          <el-select v-model="queryParams.warehouseId" placeholder="全部" clearable style="width: 150px" @change="handleWarehouseChange">
            <el-option v-for="w in warehouseOptions" :key="w.id" :label="w.name" :value="w.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="库位">
          <el-select v-model="queryParams.locationId" placeholder="全部" clearable style="width: 150px" :disabled="!queryParams.warehouseId">
            <el-option v-for="l in locationOptions" :key="l.id" :label="l.code" :value="l.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="质量状态">
          <el-select v-model="queryParams.qualityStatus" placeholder="全部" clearable style="width: 120px">
            <el-option label="良品" value="good" />
            <el-option label="次品" value="defective" />
            <el-option label="待检" value="pending_check" />
          </el-select>
        </el-form-item>
        <el-form-item label="箱码状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 120px">
            <el-option label="待上架" value="pending_putaway" />
            <el-option label="已上架" value="on_shelf" />
            <el-option label="已拣货" value="picked" />
            <el-option label="已报损" value="scrapped" />
            <el-option label="已拆完" value="split" />
          </el-select>
        </el-form-item>
        <el-form-item label="冻结状态">
          <el-select v-model="queryParams.isFrozen" placeholder="全部" clearable style="width: 100px">
            <el-option label="已冻结" :value="1" />
            <el-option label="未冻结" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item class="search-buttons">
          <el-switch
            v-model="queryParams.includeZeroStock"
            active-text="显示库存为0"
            style="margin-right: 12px"
          />
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 库存汇总信息 -->
      <div class="summary-container">
        <el-descriptions :column="4" border size="small">
          <el-descriptions-item label="总数量">
            <span class="summary-value">{{ summary.totalQty }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="可用数量">
            <span class="summary-value available">{{ summary.availableQty }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="冻结数量">
            <span class="summary-value frozen">{{ summary.frozenQty }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="预分配数量">
            <span class="summary-value pre-allocated">{{ summary.preAllocatedQty }}</span>
          </el-descriptions-item>
        </el-descriptions>
      </div>

      <!-- 库存列表 -->
      <el-table v-loading="loading" :data="stockList" border stripe>
        <el-table-column prop="productCode" label="成品编码" width="150" />
        <el-table-column prop="productName" label="成品名称" min-width="200" show-overflow-tooltip />
        <el-table-column prop="productUnit" label="单位" width="80" align="center" />
        <el-table-column prop="totalQty" label="总数量" width="100" align="right" />
        <el-table-column prop="availableQty" label="可用数量" width="100" align="right">
          <template #default="{ row }">
            <span class="qty-available">{{ row.availableQty }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="frozenQty" label="冻结数量" width="100" align="right">
          <template #default="{ row }">
            <span :class="{ 'qty-frozen': row.frozenQty > 0 }">{{ row.frozenQty }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="preAllocatedQty" label="预分配数量" width="110" align="right">
          <template #default="{ row }">
            <span :class="{ 'qty-pre-allocated': row.preAllocatedQty > 0 }">{{ row.preAllocatedQty }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="locationDistribution" label="库位分布" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-if="row.locationDistribution && row.locationDistribution.length > 0">
              {{ formatLocationDistribution(row.locationDistribution) }}
            </span>
            <span v-else class="no-location">-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right" align="center">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleViewBoxCodes(row)">查看箱码</el-button>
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

    <!-- 箱码明细弹窗 -->
    <el-dialog
      v-model="boxCodeDialogVisible"
      :title="`箱码明细 - ${currentProduct?.productName || ''}`"
      width="1000px"
      :close-on-click-modal="false"
    >
      <!-- 批量操作按钮 -->
      <div class="batch-actions">
        <el-button
          type="warning"
          :disabled="selectedBoxCodes.length === 0 || !hasUnfrozenSelected"
          @click="handleBatchFreeze"
        >
          批量冻结 ({{ unfrozenSelectedCount }})
        </el-button>
        <el-button
          type="success"
          :disabled="selectedBoxCodes.length === 0 || !hasFrozenSelected"
          @click="handleBatchUnfreeze"
        >
          批量解冻 ({{ frozenSelectedCount }})
        </el-button>
        <el-button
          type="primary"
          :disabled="selectedBoxCodes.length === 0"
          @click="handleBatchQualityStatus"
        >
          批量修改质量状态 ({{ selectedBoxCodes.length }})
        </el-button>
        <span v-if="selectedBoxCodes.length > 0" class="selected-count">
          已选择 {{ selectedBoxCodes.length }} 个箱码
        </span>
      </div>

      <el-table
        ref="boxCodeTableRef"
        v-loading="boxCodeLoading"
        :data="boxCodeList"
        border
        stripe
        max-height="400"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="50" />
        <el-table-column prop="code" label="箱码" width="200" />
        <el-table-column prop="locationCode" label="库位" width="100" />
        <el-table-column prop="batchNo" label="批次号" width="120" />
        <el-table-column prop="quantity" label="数量" width="80" align="right" />
        <el-table-column prop="expiryDate" label="过期日期" width="110">
          <template #default="{ row }">
            {{ row.expiryDate || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="qualityStatus" label="质量状态" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="getQualityStatusType(row.qualityStatus)" size="small">
              {{ getQualityStatusText(row.qualityStatus) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="isFrozen" label="冻结" width="70" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.isFrozen" type="danger" size="small">是</el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="260" align="center" fixed="right">
          <template #default="{ row }">
            <div class="action-buttons">
              <el-button type="primary" link size="small" @click="handleViewBoxCodeDetail(row.code)">详情</el-button>
              <el-button
                v-if="!row.isFrozen"
                type="warning"
                link
                size="small"
                @click="handleSingleFreeze(row)"
              >冻结</el-button>
              <el-button
                v-else
                type="success"
                link
                size="small"
                @click="handleSingleUnfreeze(row)"
              >解冻</el-button>
              <el-button type="primary" link size="small" @click="handleSingleQualityStatus(row)">质量</el-button>
              <el-button
                v-if="row.quantity > 1 && row.qualityStatus === 'good' && !row.isFrozen"
                type="info"
                link
                size="small"
                @click="handleSplitBoxCode(row)"
              >拆箱</el-button>
              <el-dropdown trigger="click" @command="(cmd: string) => handleHistoryCommand(cmd, row.code)">
                <el-button type="info" link size="small">
                  记录<el-icon class="el-icon--right"><arrow-down /></el-icon>
                </el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="freeze">冻结/解冻记录</el-dropdown-item>
                    <el-dropdown-item command="quality">质量变更记录</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </template>
        </el-table-column>
      </el-table>
      <div class="dialog-pagination">
        <el-pagination
          v-model:current-page="boxCodePage"
          v-model:page-size="boxCodePageSize"
          :page-sizes="[10, 20, 50]"
          :total="boxCodeTotal"
          layout="total, sizes, prev, pager, next"
          small
          @size-change="handleBoxCodeSizeChange"
          @current-change="handleBoxCodePageChange"
        />
      </div>
    </el-dialog>

    <!-- 箱码详情弹窗 -->
    <el-dialog
      v-model="detailDialogVisible"
      title="箱码详情"
      width="700px"
    >
      <el-descriptions v-if="boxCodeDetail" :column="2" border>
        <el-descriptions-item label="箱码">{{ boxCodeDetail.code }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusType(boxCodeDetail.status)" size="small">
            {{ boxCodeDetail.statusText }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="成品编码">{{ boxCodeDetail.productCode }}</el-descriptions-item>
        <el-descriptions-item label="成品名称">{{ boxCodeDetail.productName }}</el-descriptions-item>
        <el-descriptions-item label="规格">{{ boxCodeDetail.productSpec || '-' }}</el-descriptions-item>
        <el-descriptions-item label="单位">{{ boxCodeDetail.productUnit }}</el-descriptions-item>
        <el-descriptions-item label="批次号">{{ boxCodeDetail.batchNo }}</el-descriptions-item>
        <el-descriptions-item label="当前数量">{{ boxCodeDetail.quantity }}</el-descriptions-item>
        <el-descriptions-item label="初始数量">{{ boxCodeDetail.initialQuantity }}</el-descriptions-item>
        <el-descriptions-item label="库位">{{ boxCodeDetail.locationCode || '-' }}</el-descriptions-item>
        <el-descriptions-item label="仓库">{{ boxCodeDetail.warehouseName || '-' }}</el-descriptions-item>
        <el-descriptions-item label="生产日期">{{ boxCodeDetail.productionDate }}</el-descriptions-item>
        <el-descriptions-item label="过期日期">{{ boxCodeDetail.expiryDate || '-' }}</el-descriptions-item>
        <el-descriptions-item label="质量状态">
          <el-tag :type="getQualityStatusType(boxCodeDetail.qualityStatus)" size="small">
            {{ boxCodeDetail.qualityStatusText }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="冻结状态">
          <el-tag v-if="boxCodeDetail.isFrozen" type="danger" size="small">已冻结</el-tag>
          <span v-else>未冻结</span>
        </el-descriptions-item>
        <el-descriptions-item label="预分配">
          <el-tag v-if="boxCodeDetail.isPreAllocated" type="warning" size="small">是</el-tag>
          <span v-else>否</span>
        </el-descriptions-item>
        <el-descriptions-item v-if="boxCodeDetail.salesOrderNo" label="关联订单">
          {{ boxCodeDetail.salesOrderNo }}
        </el-descriptions-item>
        <el-descriptions-item v-if="boxCodeDetail.parentBoxCode" label="父箱码">
          {{ boxCodeDetail.parentBoxCode }}
        </el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ boxCodeDetail.createdAt }}</el-descriptions-item>
        <el-descriptions-item label="更新时间">{{ boxCodeDetail.updatedAt }}</el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 冻结原因弹窗 -->
    <el-dialog
      v-model="freezeDialogVisible"
      title="冻结箱码"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form ref="freezeFormRef" :model="freezeForm" :rules="freezeRules" label-width="100px">
        <el-form-item label="冻结箱码">
          <div class="freeze-box-codes">
            <el-tag
              v-for="code in freezeForm.boxCodes"
              :key="code"
              class="freeze-tag"
              size="small"
            >
              {{ code }}
            </el-tag>
          </div>
        </el-form-item>
        <el-form-item label="冻结原因" prop="reason">
          <el-input
            v-model="freezeForm.reason"
            type="textarea"
            :rows="3"
            placeholder="请输入冻结原因（必填）"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="freezeDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="freezeLoading" @click="handleConfirmFreeze">确认冻结</el-button>
      </template>
    </el-dialog>

    <!-- 解冻确认弹窗 -->
    <el-dialog
      v-model="unfreezeDialogVisible"
      title="解冻箱码"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form :model="unfreezeForm" label-width="100px">
        <el-form-item label="解冻箱码">
          <div class="freeze-box-codes">
            <el-tag
              v-for="code in unfreezeForm.boxCodes"
              :key="code"
              class="freeze-tag"
              type="success"
              size="small"
            >
              {{ code }}
            </el-tag>
          </div>
        </el-form-item>
        <el-form-item label="解冻原因">
          <el-input
            v-model="unfreezeForm.reason"
            type="textarea"
            :rows="3"
            placeholder="请输入解冻原因（选填）"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="unfreezeDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="unfreezeLoading" @click="handleConfirmUnfreeze">确认解冻</el-button>
      </template>
    </el-dialog>

    <!-- 冻结/解冻历史弹窗 -->
    <el-dialog
      v-model="freezeHistoryDialogVisible"
      :title="`冻结/解冻记录 - ${currentFreezeHistoryCode}`"
      width="700px"
    >
      <el-table v-loading="freezeHistoryLoading" :data="freezeHistoryList" border stripe max-height="400">
        <el-table-column prop="action" label="操作类型" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.action === 'freeze' ? 'danger' : 'success'" size="small">
              {{ row.action === 'freeze' ? '冻结' : '解冻' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="reason" label="原因" min-width="200" show-overflow-tooltip />
        <el-table-column prop="operatorName" label="操作人" width="100" />
        <el-table-column prop="createdAt" label="操作时间" width="170" />
      </el-table>
      <template #footer>
        <el-button @click="freezeHistoryDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 质量状态修改弹窗 -->
    <el-dialog
      v-model="qualityStatusDialogVisible"
      title="修改质量状态"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form ref="qualityStatusFormRef" :model="qualityStatusForm" :rules="qualityStatusRules" label-width="100px">
        <el-form-item label="选中箱码">
          <div class="quality-box-codes">
            <el-tag
              v-for="code in qualityStatusForm.boxCodes"
              :key="code"
              class="quality-tag"
              size="small"
            >
              {{ code }}
            </el-tag>
          </div>
        </el-form-item>
        <el-form-item label="质量状态" prop="qualityStatus">
          <el-select v-model="qualityStatusForm.qualityStatus" placeholder="请选择质量状态" style="width: 100%">
            <el-option label="良品" value="good">
              <el-tag type="success" size="small">良品</el-tag>
            </el-option>
            <el-option label="次品" value="defective">
              <el-tag type="danger" size="small">次品</el-tag>
            </el-option>
            <el-option label="待检" value="pending_check">
              <el-tag type="warning" size="small">待检</el-tag>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="变更原因" prop="reason">
          <el-input
            v-model="qualityStatusForm.reason"
            type="textarea"
            :rows="3"
            placeholder="请输入变更原因（必填）"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="qualityStatusDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="qualityStatusLoading" @click="handleConfirmQualityStatus">确认修改</el-button>
      </template>
    </el-dialog>

    <!-- 质量变更历史弹窗 -->
    <el-dialog
      v-model="qualityHistoryDialogVisible"
      :title="`质量变更记录 - ${currentQualityHistoryCode}`"
      width="750px"
    >
      <el-table v-loading="qualityHistoryLoading" :data="qualityHistoryList" border stripe max-height="400">
        <el-table-column prop="oldStatus" label="原状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getQualityStatusType(row.oldStatus)" size="small">
              {{ getQualityStatusText(row.oldStatus) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="" width="50" align="center">
          <template #default>
            <span>→</span>
          </template>
        </el-table-column>
        <el-table-column prop="newStatus" label="新状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getQualityStatusType(row.newStatus)" size="small">
              {{ getQualityStatusText(row.newStatus) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="reason" label="变更原因" min-width="180" show-overflow-tooltip />
        <el-table-column prop="operatorName" label="操作人" width="100" />
        <el-table-column prop="createdAt" label="操作时间" width="170" />
      </el-table>
      <template #footer>
        <el-button @click="qualityHistoryDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 拆箱弹窗 -->
    <el-dialog
      v-model="splitDialogVisible"
      title="拆箱操作"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form ref="splitFormRef" :model="splitForm" :rules="splitRules" label-width="100px">
        <el-form-item label="箱码">
          <el-input v-model="splitForm.boxCode" disabled />
        </el-form-item>
        <el-form-item label="成品">
          <el-input :value="splitForm.productName" disabled />
        </el-form-item>
        <el-form-item label="当前数量">
          <el-input-number :model-value="splitForm.currentQty" disabled :controls="false" style="width: 100%" />
        </el-form-item>
        <el-form-item label="拆出数量" prop="splitQty">
          <el-input-number
            v-model="splitForm.splitQty"
            :min="1"
            :max="splitForm.currentQty - 1"
            :controls="true"
            style="width: 100%"
          />
          <div class="split-hint">
            拆出后原箱码剩余: {{ splitForm.currentQty - (splitForm.splitQty || 0) }}
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="splitDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="splitLoading" @click="handleConfirmSplit">确认拆箱</el-button>
      </template>
    </el-dialog>

    <!-- 拆箱结果弹窗 -->
    <el-dialog
      v-model="splitResultDialogVisible"
      title="拆箱成功"
      width="450px"
    >
      <el-descriptions v-if="splitResult" :column="1" border>
        <el-descriptions-item label="新箱码">
          <span class="split-result-code">{{ splitResult.newBoxCode }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="新箱码数量">
          <span class="split-result-qty">{{ splitResult.newQty }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="原箱码剩余数量">
          <span class="split-result-remaining">{{ splitResult.remainingQty }}</span>
        </el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button type="primary" @click="splitResultDialogVisible = false">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules, type TableInstance } from 'element-plus'
import { ArrowDown } from '@element-plus/icons-vue'
import {
  queryStock,
  getBoxCodeDetail,
  getProductBoxCodes,
  exportStock,
  freezeBoxCodes,
  unfreezeBoxCodes,
  getFreezeHistory,
  updateQualityStatus,
  getQualityChangeHistory,
  splitBoxCode,
  type StockQueryParams,
  type StockSummaryItem,
  type StockTotalSummary,
  type BoxCodeDetail,
  type ProductBoxCodeItem,
  type FreezeRecord,
  type QualityChangeRecord,
  type SplitResponse,
  type LocationStock
} from '@/api/inventory'
import { getWarehouseOptions, type WarehouseOption } from '@/api/warehouse'
import { getLocationOptions, type LocationOption } from '@/api/location'

// 查询参数
const queryParams = reactive<StockQueryParams>({
  page: 1,
  pageSize: 20,
  productCode: '',
  productName: '',
  warehouseId: undefined,
  locationId: undefined,
  qualityStatus: undefined,
  status: undefined,
  isFrozen: undefined,
  includeZeroStock: false
})

// 列表数据
const loading = ref(false)
const stockList = ref<StockSummaryItem[]>([])
const total = ref(0)
const summary = ref<StockTotalSummary>({
  totalQty: 0,
  availableQty: 0,
  frozenQty: 0,
  preAllocatedQty: 0
})

// 下拉选项
const warehouseOptions = ref<WarehouseOption[]>([])
const locationOptions = ref<LocationOption[]>([])

// 箱码明细弹窗
const boxCodeDialogVisible = ref(false)
const boxCodeLoading = ref(false)
const boxCodeList = ref<ProductBoxCodeItem[]>([])
const boxCodeTotal = ref(0)
const boxCodePage = ref(1)
const boxCodePageSize = ref(10)
const currentProduct = ref<StockSummaryItem | null>(null)

// 箱码详情弹窗
const detailDialogVisible = ref(false)
const boxCodeDetail = ref<BoxCodeDetail | null>(null)

// 箱码选择
const boxCodeTableRef = ref<TableInstance>()
const selectedBoxCodes = ref<ProductBoxCodeItem[]>([])

// 冻结相关
const freezeDialogVisible = ref(false)
const freezeLoading = ref(false)
const freezeFormRef = ref<FormInstance>()
const freezeForm = reactive({
  boxCodes: [] as string[],
  reason: ''
})
const freezeRules: FormRules = {
  reason: [
    { required: true, message: '请输入冻结原因', trigger: 'blur' },
    { min: 1, max: 500, message: '冻结原因长度为1-500个字符', trigger: 'blur' }
  ]
}

// 解冻相关
const unfreezeDialogVisible = ref(false)
const unfreezeLoading = ref(false)
const unfreezeForm = reactive({
  boxCodes: [] as string[],
  reason: ''
})

// 冻结历史相关
const freezeHistoryDialogVisible = ref(false)
const freezeHistoryLoading = ref(false)
const freezeHistoryList = ref<FreezeRecord[]>([])
const currentFreezeHistoryCode = ref('')

// 质量状态修改相关
const qualityStatusDialogVisible = ref(false)
const qualityStatusLoading = ref(false)
const qualityStatusFormRef = ref<FormInstance>()
const qualityStatusForm = reactive({
  boxCodes: [] as string[],
  qualityStatus: '',
  reason: ''
})
const qualityStatusRules: FormRules = {
  qualityStatus: [
    { required: true, message: '请选择质量状态', trigger: 'change' }
  ],
  reason: [
    { required: true, message: '请输入变更原因', trigger: 'blur' },
    { min: 1, max: 500, message: '变更原因长度为1-500个字符', trigger: 'blur' }
  ]
}

// 质量变更历史相关
const qualityHistoryDialogVisible = ref(false)
const qualityHistoryLoading = ref(false)
const qualityHistoryList = ref<QualityChangeRecord[]>([])
const currentQualityHistoryCode = ref('')

// 拆箱相关
const splitDialogVisible = ref(false)
const splitLoading = ref(false)
const splitFormRef = ref<FormInstance>()
const splitForm = reactive({
  boxCode: '',
  productName: '',
  currentQty: 0,
  splitQty: 1
})
const splitRules: FormRules = {
  splitQty: [
    { required: true, message: '请输入拆出数量', trigger: 'blur' },
    {
      validator: (_rule: any, value: number, callback: (error?: Error) => void) => {
        if (value < 1) {
          callback(new Error('拆出数量至少为1'))
        } else if (value >= splitForm.currentQty) {
          callback(new Error('拆出数量必须小于当前数量'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

// 拆箱结果相关
const splitResultDialogVisible = ref(false)
const splitResult = ref<SplitResponse | null>(null)

// 计算属性：已选择的未冻结箱码数量
const unfrozenSelectedCount = computed(() => {
  return selectedBoxCodes.value.filter(item => !item.isFrozen).length
})

// 计算属性：已选择的已冻结箱码数量
const frozenSelectedCount = computed(() => {
  return selectedBoxCodes.value.filter(item => item.isFrozen).length
})

// 计算属性：是否有未冻结的箱码被选中
const hasUnfrozenSelected = computed(() => {
  return unfrozenSelectedCount.value > 0
})

// 计算属性：是否有已冻结的箱码被选中
const hasFrozenSelected = computed(() => {
  return frozenSelectedCount.value > 0
})

// 获取仓库选项
async function fetchWarehouseOptions() {
  try {
    const res = await getWarehouseOptions()
    warehouseOptions.value = res.data || []
  } catch (error) {
    console.error('获取仓库选项失败:', error)
  }
}

// 获取库位选项
async function fetchLocationOptions(warehouseId: number) {
  try {
    const res = await getLocationOptions(warehouseId)
    locationOptions.value = res.data || []
  } catch (error) {
    console.error('获取库位选项失败:', error)
  }
}

// 仓库变化时获取库位
function handleWarehouseChange(warehouseId: number | undefined) {
  queryParams.locationId = undefined
  locationOptions.value = []
  if (warehouseId) {
    fetchLocationOptions(warehouseId)
  }
}

// 获取库存列表
async function fetchStockList() {
  loading.value = true
  try {
    const res = await queryStock(queryParams)
    stockList.value = res.data.list || []
    total.value = res.data.total || 0
    summary.value = res.data.summary || {
      totalQty: 0,
      availableQty: 0,
      frozenQty: 0,
      preAllocatedQty: 0
    }
  } catch (error) {
    console.error('获取库存列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  queryParams.page = 1
  fetchStockList()
}

// 重置搜索
function handleReset() {
  queryParams.productCode = ''
  queryParams.productName = ''
  queryParams.warehouseId = undefined
  queryParams.locationId = undefined
  queryParams.qualityStatus = undefined
  queryParams.status = undefined
  queryParams.isFrozen = undefined
  queryParams.includeZeroStock = false
  queryParams.page = 1
  locationOptions.value = []
  fetchStockList()
}

// 分页大小改变
function handleSizeChange(size: number) {
  queryParams.pageSize = size
  queryParams.page = 1
  fetchStockList()
}

// 页码改变
function handleCurrentChange(page: number) {
  queryParams.page = page
  fetchStockList()
}

// 查看箱码明细
async function handleViewBoxCodes(row: StockSummaryItem) {
  currentProduct.value = row
  boxCodePage.value = 1
  boxCodeDialogVisible.value = true
  await fetchBoxCodeList()
}

// 获取箱码列表
async function fetchBoxCodeList() {
  if (!currentProduct.value) return
  
  boxCodeLoading.value = true
  try {
    const res = await getProductBoxCodes({
      productId: currentProduct.value.productId,
      page: boxCodePage.value,
      pageSize: boxCodePageSize.value
    })
    boxCodeList.value = res.data.list || []
    boxCodeTotal.value = res.data.total || 0
  } catch (error) {
    console.error('获取箱码列表失败:', error)
  } finally {
    boxCodeLoading.value = false
  }
}

// 箱码分页大小改变
function handleBoxCodeSizeChange(size: number) {
  boxCodePageSize.value = size
  boxCodePage.value = 1
  fetchBoxCodeList()
}

// 箱码页码改变
function handleBoxCodePageChange(page: number) {
  boxCodePage.value = page
  fetchBoxCodeList()
}

// 查看箱码详情
async function handleViewBoxCodeDetail(code: string) {
  try {
    const res = await getBoxCodeDetail(code)
    boxCodeDetail.value = res.data
    detailDialogVisible.value = true
  } catch (error) {
    console.error('获取箱码详情失败:', error)
  }
}

// 处理选择变化
function handleSelectionChange(selection: ProductBoxCodeItem[]) {
  selectedBoxCodes.value = selection
}

// 单个箱码冻结
function handleSingleFreeze(row: ProductBoxCodeItem) {
  freezeForm.boxCodes = [row.code]
  freezeForm.reason = ''
  freezeDialogVisible.value = true
}

// 单个箱码解冻
function handleSingleUnfreeze(row: ProductBoxCodeItem) {
  unfreezeForm.boxCodes = [row.code]
  unfreezeForm.reason = ''
  unfreezeDialogVisible.value = true
}

// 批量冻结
function handleBatchFreeze() {
  const unfrozenCodes = selectedBoxCodes.value
    .filter(item => !item.isFrozen)
    .map(item => item.code)
  
  if (unfrozenCodes.length === 0) {
    ElMessage.warning('请选择未冻结的箱码')
    return
  }
  
  freezeForm.boxCodes = unfrozenCodes
  freezeForm.reason = ''
  freezeDialogVisible.value = true
}

// 批量解冻
function handleBatchUnfreeze() {
  const frozenCodes = selectedBoxCodes.value
    .filter(item => item.isFrozen)
    .map(item => item.code)
  
  if (frozenCodes.length === 0) {
    ElMessage.warning('请选择已冻结的箱码')
    return
  }
  
  unfreezeForm.boxCodes = frozenCodes
  unfreezeForm.reason = ''
  unfreezeDialogVisible.value = true
}

// 确认冻结
async function handleConfirmFreeze() {
  if (!freezeFormRef.value) return
  
  await freezeFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    freezeLoading.value = true
    try {
      await freezeBoxCodes({
        boxCodes: freezeForm.boxCodes,
        reason: freezeForm.reason
      })
      ElMessage.success(`成功冻结 ${freezeForm.boxCodes.length} 个箱码`)
      freezeDialogVisible.value = false
      // 清空选择
      selectedBoxCodes.value = []
      boxCodeTableRef.value?.clearSelection()
      // 刷新箱码列表
      await fetchBoxCodeList()
      // 刷新库存列表
      await fetchStockList()
    } catch (error: any) {
      console.error('冻结失败:', error)
      ElMessage.error(error.response?.data?.message || '冻结失败')
    } finally {
      freezeLoading.value = false
    }
  })
}

// 确认解冻
async function handleConfirmUnfreeze() {
  unfreezeLoading.value = true
  try {
    await unfreezeBoxCodes({
      boxCodes: unfreezeForm.boxCodes,
      reason: unfreezeForm.reason || undefined
    })
    ElMessage.success(`成功解冻 ${unfreezeForm.boxCodes.length} 个箱码`)
    unfreezeDialogVisible.value = false
    // 清空选择
    selectedBoxCodes.value = []
    boxCodeTableRef.value?.clearSelection()
    // 刷新箱码列表
    await fetchBoxCodeList()
    // 刷新库存列表
    await fetchStockList()
  } catch (error: any) {
    console.error('解冻失败:', error)
    ElMessage.error(error.response?.data?.message || '解冻失败')
  } finally {
    unfreezeLoading.value = false
  }
}

// 查看冻结/解冻历史
async function handleViewFreezeHistory(code: string) {
  currentFreezeHistoryCode.value = code
  freezeHistoryDialogVisible.value = true
  freezeHistoryLoading.value = true
  
  try {
    const res = await getFreezeHistory(code)
    freezeHistoryList.value = res.data || []
  } catch (error: any) {
    console.error('获取冻结历史失败:', error)
    freezeHistoryList.value = []
    if (error.response?.status !== 404) {
      ElMessage.error('获取冻结历史失败')
    }
  } finally {
    freezeHistoryLoading.value = false
  }
}

// 单个箱码修改质量状态
function handleSingleQualityStatus(row: ProductBoxCodeItem) {
  qualityStatusForm.boxCodes = [row.code]
  qualityStatusForm.qualityStatus = ''
  qualityStatusForm.reason = ''
  qualityStatusDialogVisible.value = true
}

// 批量修改质量状态
function handleBatchQualityStatus() {
  if (selectedBoxCodes.value.length === 0) {
    ElMessage.warning('请选择要修改的箱码')
    return
  }
  
  qualityStatusForm.boxCodes = selectedBoxCodes.value.map(item => item.code)
  qualityStatusForm.qualityStatus = ''
  qualityStatusForm.reason = ''
  qualityStatusDialogVisible.value = true
}

// 确认修改质量状态
async function handleConfirmQualityStatus() {
  if (!qualityStatusFormRef.value) return
  
  await qualityStatusFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    qualityStatusLoading.value = true
    try {
      await updateQualityStatus({
        boxCodes: qualityStatusForm.boxCodes,
        qualityStatus: qualityStatusForm.qualityStatus,
        reason: qualityStatusForm.reason
      })
      ElMessage.success(`成功修改 ${qualityStatusForm.boxCodes.length} 个箱码的质量状态`)
      qualityStatusDialogVisible.value = false
      // 清空选择
      selectedBoxCodes.value = []
      boxCodeTableRef.value?.clearSelection()
      // 刷新箱码列表
      await fetchBoxCodeList()
      // 刷新库存列表
      await fetchStockList()
    } catch (error: any) {
      console.error('修改质量状态失败:', error)
      ElMessage.error(error.response?.data?.message || '修改质量状态失败')
    } finally {
      qualityStatusLoading.value = false
    }
  })
}

// 查看质量变更历史
async function handleViewQualityHistory(code: string) {
  currentQualityHistoryCode.value = code
  qualityHistoryDialogVisible.value = true
  qualityHistoryLoading.value = true
  
  try {
    const res = await getQualityChangeHistory(code)
    qualityHistoryList.value = res.data || []
  } catch (error: any) {
    console.error('获取质量变更历史失败:', error)
    qualityHistoryList.value = []
    if (error.response?.status !== 404) {
      ElMessage.error('获取质量变更历史失败')
    }
  } finally {
    qualityHistoryLoading.value = false
  }
}

// 处理历史记录下拉菜单命令
function handleHistoryCommand(command: string, code: string) {
  if (command === 'freeze') {
    handleViewFreezeHistory(code)
  } else if (command === 'quality') {
    handleViewQualityHistory(code)
  }
}

// 拆箱操作
function handleSplitBoxCode(row: ProductBoxCodeItem) {
  splitForm.boxCode = row.code
  splitForm.productName = `${row.productCode} - ${row.productName}`
  splitForm.currentQty = row.quantity
  splitForm.splitQty = 1
  splitDialogVisible.value = true
}

// 确认拆箱
async function handleConfirmSplit() {
  if (!splitFormRef.value) return
  
  await splitFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    splitLoading.value = true
    try {
      const res = await splitBoxCode({
        boxCode: splitForm.boxCode,
        splitQty: splitForm.splitQty
      })
      splitResult.value = res.data
      splitDialogVisible.value = false
      splitResultDialogVisible.value = true
      // 刷新箱码列表
      await fetchBoxCodeList()
      // 刷新库存列表
      await fetchStockList()
      ElMessage.success('拆箱成功')
    } catch (error: any) {
      console.error('拆箱失败:', error)
      ElMessage.error(error.response?.data?.message || '拆箱失败')
    } finally {
      splitLoading.value = false
    }
  })
}

// 导出库存
async function handleExport() {
  try {
    const res = await exportStock(queryParams)
    downloadBlob(res as unknown as Blob, `库存数据_${formatDate(new Date())}.xlsx`)
    ElMessage.success('导出成功')
  } catch (error: any) {
    console.error('导出失败:', error)
    if (error.response?.status === 404) {
      ElMessage.warning('导出功能暂未开放')
    } else {
      ElMessage.error('导出失败')
    }
  }
}

// 下载Blob文件
function downloadBlob(blob: Blob, filename: string) {
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.URL.revokeObjectURL(url)
}

// 格式化日期
function formatDate(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  const seconds = String(date.getSeconds()).padStart(2, '0')
  return `${year}${month}${day}${hours}${minutes}${seconds}`
}

// 获取质量状态类型
function getQualityStatusType(status: string): 'success' | 'warning' | 'info' | 'danger' {
  switch (status) {
    case 'good':
      return 'success'
    case 'defective':
      return 'danger'
    case 'pending_check':
      return 'warning'
    default:
      return 'info'
  }
}

// 格式化库位分布显示
function formatLocationDistribution(distribution: LocationStock[]): string {
  if (!distribution || distribution.length === 0) {
    return '-'
  }
  return distribution
    .map(loc => `${loc.locationCode}(${loc.quantity}个)`)
    .join('; ')
}

// 获取质量状态文本
function getQualityStatusText(status: string): string {
  switch (status) {
    case 'good':
      return '良品'
    case 'defective':
      return '次品'
    case 'pending_check':
      return '待检'
    default:
      return status
  }
}

// 获取箱码状态类型
function getStatusType(status: string): 'success' | 'warning' | 'info' | 'danger' {
  switch (status) {
    case 'on_shelf':
      return 'success'
    case 'pending_putaway':
      return 'warning'
    case 'picked':
      return 'info'
    case 'scrapped':
      return 'danger'
    case 'split':
      return 'info'
    default:
      return 'info'
  }
}

// 初始化
onMounted(() => {
  fetchWarehouseOptions()
  fetchStockList()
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

.header-buttons {
  display: flex;
  gap: 10px;
}

.search-form {
  margin-bottom: 16px;
  display: flex;
  flex-wrap: wrap;
}

.search-form .search-buttons {
  margin-left: auto;
}

.summary-container {
  margin-bottom: 16px;
}

.summary-value {
  font-weight: bold;
  font-size: 16px;
}

.summary-value.available {
  color: #67c23a;
}

.summary-value.frozen {
  color: #f56c6c;
}

.summary-value.pre-allocated {
  color: #e6a23c;
}

.qty-available {
  color: #67c23a;
  font-weight: 500;
}

.qty-frozen {
  color: #f56c6c;
  font-weight: 500;
}

.qty-pre-allocated {
  color: #e6a23c;
  font-weight: 500;
}

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.dialog-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.batch-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
}

.selected-count {
  color: #909399;
  font-size: 14px;
  margin-left: 10px;
}

.freeze-box-codes {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  max-height: 100px;
  overflow-y: auto;
}

.freeze-tag {
  margin: 0;
}

.quality-box-codes {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  max-height: 100px;
  overflow-y: auto;
}

.quality-tag {
  margin: 0;
}

.split-hint {
  color: #909399;
  font-size: 12px;
  margin-top: 4px;
}

.split-result-code {
  font-weight: bold;
  color: #409eff;
  font-family: monospace;
}

.split-result-qty {
  font-weight: bold;
  color: #67c23a;
}

.split-result-remaining {
  font-weight: bold;
  color: #e6a23c;
}

.action-buttons {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
}

.no-location {
  color: #909399;
}
</style>

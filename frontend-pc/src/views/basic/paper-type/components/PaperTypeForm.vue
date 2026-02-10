<template>
  <el-dialog
    v-model="dialogVisible"
    :title="paperTypeId ? '编辑纸质' : '新增纸质'"
    width="650px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-width="100px"
      label-position="right"
    >
      <el-form-item v-if="paperTypeId" label="纸质编码">
        <el-input :model-value="formData.code" disabled />
        <div class="form-tip">纸质编码由系统自动生成，不可修改</div>
      </el-form-item>

      <el-form-item label="纸质名称" prop="name">
        <el-input v-model="formData.name" placeholder="请输入纸质名称" maxlength="200" show-word-limit />
      </el-form-item>

      <el-form-item label="所属类别" prop="categoryId">
        <MaterialCategorySelector
          v-model="formData.categoryId"
          :enabled-only="true"
          placeholder="请选择所属类别"
          clearable
        />
      </el-form-item>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="纸张类型" prop="paperKind">
            <el-select v-model="formData.paperKind" placeholder="请选择纸张类型" style="width: 100%">
              <el-option label="铜版纸" value="coated" />
              <el-option label="白卡纸" value="whiteboard" />
              <el-option label="牛皮纸" value="kraft" />
              <el-option label="瓦楞纸" value="corrugated" />
              <el-option label="胶版纸" value="offset" />
              <el-option label="新闻纸" value="newsprint" />
              <el-option label="其他" value="other" />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="克重(g/m²)" prop="grammage">
            <el-input-number v-model="formData.grammage" :min="0.01" :precision="2" style="width: 100%" placeholder="请输入克重" />
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="品牌" prop="brand">
            <el-input v-model="formData.brand" placeholder="请输入品牌" maxlength="100" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="产地" prop="origin">
            <el-input v-model="formData.origin" placeholder="请输入产地" maxlength="100" />
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item label="备注" prop="remark">
        <el-input v-model="formData.remark" type="textarea" :rows="3" placeholder="请输入备注" maxlength="500" show-word-limit />
      </el-form-item>
    </el-form>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ paperTypeId ? '保存' : '创建' }}
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { MaterialCategorySelector } from '@/components'
import {
  getPaperTypeDetail,
  createPaperType,
  updatePaperType,
  type PaperKind
} from '@/api/paperType'

// Props
interface Props {
  visible: boolean
  paperTypeId?: number | null
}

const props = withDefaults(defineProps<Props>(), {
  visible: false,
  paperTypeId: null
})

// Emits
const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

// 对话框可见性
const dialogVisible = ref(false)
watch(
  () => props.visible,
  (val) => {
    dialogVisible.value = val
    if (val && props.paperTypeId) {
      loadDetail(props.paperTypeId)
    } else if (val) {
      resetFormData()
    }
  }
)
watch(dialogVisible, (val) => {
  emit('update:visible', val)
})

// 表单
const formRef = ref<FormInstance>()
const submitLoading = ref(false)

interface FormData {
  code: string
  name: string
  categoryId: number | undefined
  paperKind: PaperKind
  grammage: number | undefined
  brand: string
  origin: string
  remark: string
}

const formData = reactive<FormData>({
  code: '',
  name: '',
  categoryId: undefined,
  paperKind: 'other',
  grammage: undefined,
  brand: '',
  origin: '',
  remark: ''
})

const formRules: FormRules = {
  name: [
    { required: true, message: '请输入纸质名称', trigger: 'blur' },
    { max: 200, message: '纸质名称长度不能超过200字符', trigger: 'blur' }
  ],
  categoryId: [
    { required: true, message: '请选择所属类别', trigger: 'change' }
  ],
  paperKind: [
    { required: true, message: '请选择纸张类型', trigger: 'change' }
  ],
  grammage: [
    { required: true, message: '请输入克重', trigger: 'blur' }
  ]
}

/**
 * 加载纸质详情（编辑模式）
 */
async function loadDetail(id: number) {
  try {
    const res = await getPaperTypeDetail(id)
    const data = res.data
    formData.code = data.code
    formData.name = data.name
    formData.categoryId = data.categoryId
    formData.paperKind = data.paperKind || 'other'
    formData.grammage = data.grammage
    formData.brand = data.brand || ''
    formData.origin = data.origin || ''
    formData.remark = data.remark || ''
  } catch (error) {
    console.error('获取纸质详情失败:', error)
  }
}

/**
 * 重置表单数据
 */
function resetFormData() {
  formData.code = ''
  formData.name = ''
  formData.categoryId = undefined
  formData.paperKind = 'other'
  formData.grammage = undefined
  formData.brand = ''
  formData.origin = ''
  formData.remark = ''
}

/**
 * 关闭对话框
 */
function handleClose() {
  formRef.value?.resetFields()
  resetFormData()
}

/**
 * 提交表单
 */
async function handleSubmit() {
  if (!formRef.value) return

  try {
    const valid = await formRef.value.validate()
    if (!valid) return

    submitLoading.value = true

    const submitData = {
      name: formData.name,
      categoryId: formData.categoryId!,
      paperKind: formData.paperKind,
      grammage: formData.grammage!,
      brand: formData.brand || undefined,
      origin: formData.origin || undefined,
      remark: formData.remark || undefined
    }

    if (props.paperTypeId) {
      await updatePaperType(props.paperTypeId, submitData)
      ElMessage.success('保存成功')
    } else {
      await createPaperType(submitData)
      ElMessage.success('创建成功')
    }

    dialogVisible.value = false
    emit('success')
  } catch (error) {
    console.error('提交失败:', error)
  } finally {
    submitLoading.value = false
  }
}
</script>

<style scoped>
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
</style>

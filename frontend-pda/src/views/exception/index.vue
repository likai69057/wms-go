<template>
  <div class="exception-page">
    <van-nav-bar
      title="异常上报"
      left-arrow
      @click-left="router.back()"
    />
    
    <div class="scan-content">
      <!-- 异常类型 -->
      <van-cell-group inset title="异常类型">
        <van-radio-group v-model="exceptionType" direction="horizontal">
          <van-radio name="box_code">箱码异常</van-radio>
          <van-radio name="location">库位异常</van-radio>
        </van-radio-group>
      </van-cell-group>
      
      <!-- 扫码输入 -->
      <van-cell-group inset title="扫码">
        <van-field
          v-model="scanCode"
          :placeholder="exceptionType === 'box_code' ? '扫描箱码' : '扫描库位'"
          clearable
          @keyup.enter="handleScan"
        >
          <template #button>
            <van-button size="small" type="primary" @click="handleScan">
              确认
            </van-button>
          </template>
        </van-field>
      </van-cell-group>
      
      <!-- 已扫描信息 -->
      <van-cell-group inset title="已扫描" v-if="scannedCode">
        <van-cell :title="exceptionType === 'box_code' ? '箱码' : '库位'" :value="scannedCode" />
      </van-cell-group>
      
      <!-- 异常描述 -->
      <van-cell-group inset title="异常描述">
        <van-field
          v-model="description"
          type="textarea"
          placeholder="请描述异常情况"
          rows="3"
          maxlength="500"
          show-word-limit
        />
      </van-cell-group>
      
      <!-- 图片上传 -->
      <van-cell-group inset title="现场图片">
        <van-uploader
          v-model="fileList"
          :max-count="3"
          :after-read="afterRead"
          accept="image/*"
          capture="environment"
        />
      </van-cell-group>
      
      <!-- 提交按钮 -->
      <div class="submit-button">
        <van-button type="primary" block @click="submitException" :disabled="!canSubmit">
          提交异常
        </van-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, type UploaderFileListItem } from 'vant'
import { reportException } from '@/api/pda'
import { addOfflineOperation } from '@/utils'
import { updateOfflineCount } from '@/utils/sync'
import { scanSuccess, scanError } from '@/utils/feedback'

const router = useRouter()

const exceptionType = ref<'box_code' | 'location'>('box_code')
const scanCode = ref('')
const scannedCode = ref('')
const description = ref('')
const fileList = ref<UploaderFileListItem[]>([])
const uploadedImages = ref<string[]>([])

const canSubmit = computed(() => {
  return scannedCode.value && description.value.trim()
})

function handleScan() {
  if (!scanCode.value.trim()) {
    return
  }
  
  scannedCode.value = scanCode.value.trim()
  scanCode.value = ''
  scanSuccess('扫码成功')
}

function afterRead(file: UploaderFileListItem | UploaderFileListItem[]) {
  // 实际项目中这里应该上传图片到服务器
  // 这里简化处理，直接使用 base64
  const files = Array.isArray(file) ? file : [file]
  files.forEach(f => {
    if (f.content) {
      uploadedImages.value.push(f.content)
    }
  })
}

async function submitException() {
  if (!canSubmit.value) {
    return
  }
  
  const data = {
    type: exceptionType.value,
    boxCode: exceptionType.value === 'box_code' ? scannedCode.value : undefined,
    locationCode: exceptionType.value === 'location' ? scannedCode.value : undefined,
    description: description.value,
    images: uploadedImages.value
  }
  
  try {
    const res = await reportException(data)
    
    scanSuccess('上报成功')
    showToast({
      message: `异常上报成功，单号: ${res.data.exceptionNo}`,
      type: 'success'
    })
    
    // 重置表单
    resetForm()
  } catch (error) {
    if (!navigator.onLine) {
      await addOfflineOperation('exception', data)
      await updateOfflineCount()
      
      scanSuccess('已保存离线数据')
      showToast({
        message: '已保存，网络恢复后自动同步',
        type: 'success'
      })
      
      resetForm()
    } else {
      scanError('上报失败')
    }
  }
}

function resetForm() {
  scannedCode.value = ''
  description.value = ''
  fileList.value = []
  uploadedImages.value = []
}
</script>

<style scoped>
.exception-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.scan-content {
  padding: 12px 0;
}

.van-cell-group {
  margin-bottom: 12px;
}

.van-radio-group {
  padding: 12px 16px;
}

.van-radio {
  margin-right: 24px;
}

.van-uploader {
  padding: 12px 16px;
}

.submit-button {
  margin: 24px 16px;
}
</style>

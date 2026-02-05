<template>
  <div class="inventory-ops-page">
    <van-nav-bar
      title="库存操作"
      left-arrow
      @click-left="router.back()"
    />
    
    <div class="menu-content">
      <van-grid :column-num="3" :border="false" class="menu-grid">
        <van-grid-item
          v-for="item in menuItems"
          :key="item.path"
          :icon="item.icon"
          :text="item.title"
          @click="navigateTo(item.path)"
        />
      </van-grid>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

const menuItems = [
  { path: '/inventory-ops/query', title: '箱码查询', icon: 'search' },
  { path: '/inventory-ops/split', title: '扫码拆箱', icon: 'gift-o' },
  { path: '/inventory-ops/quality', title: '质量状态', icon: 'certificate' },
  { path: '/inventory-ops/freeze', title: '冻结/解冻', icon: 'stop-circle-o' },
  { path: '/inventory-ops/scrap', title: '扫码报损', icon: 'delete-o' },
  { path: '/inventory-ops/transfer', title: '扫码调拨', icon: 'exchange' },
  { path: '/inventory-ops/trace', title: '箱码追溯', icon: 'guide-o' }
]

function navigateTo(path: string) {
  router.push(path)
}
</script>

<style scoped>
.inventory-ops-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.menu-content {
  padding: 16px;
}

.menu-grid {
  background: #fff;
  border-radius: 8px;
}

.menu-grid :deep(.van-grid-item__content) {
  padding: 20px 8px;
}

.menu-grid :deep(.van-grid-item__icon) {
  font-size: 32px;
  color: #1989fa;
}

.menu-grid :deep(.van-grid-item__text) {
  margin-top: 8px;
  font-size: 13px;
}
</style>

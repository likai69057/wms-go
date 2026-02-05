<template>
  <div class="sidebar">
    <div class="logo">
      <img src="/vite.svg" alt="logo" class="logo-img" />
      <span v-show="!collapsed" class="logo-text">WMS 仓储系统</span>
    </div>
    <el-menu
      :default-active="activeMenu"
      :collapse="collapsed"
      :unique-opened="true"
      background-color="#304156"
      text-color="#bfcbd9"
      active-text-color="#409eff"
      router
    >
      <template v-for="route in filteredMenuRoutes" :key="route.path">
        <!-- 单个菜单项 -->
        <el-menu-item
          v-if="!route.children || route.children.length === 1"
          :index="getMenuPath(route)"
        >
          <el-icon v-if="getMenuMeta(route).icon">
            <component :is="getMenuMeta(route).icon" />
          </el-icon>
          <template #title>{{ getMenuMeta(route).title }}</template>
        </el-menu-item>
        
        <!-- 子菜单 -->
        <el-sub-menu v-else :index="route.path">
          <template #title>
            <el-icon v-if="route.meta?.icon">
              <component :is="route.meta.icon" />
            </el-icon>
            <span>{{ route.meta?.title }}</span>
          </template>
          <el-menu-item
            v-for="child in getFilteredChildren(route)"
            :key="child.path"
            :index="`${route.path}/${child.path}`"
          >
            <el-icon v-if="child.meta?.icon">
              <component :is="child.meta.icon" />
            </el-icon>
            <template #title>{{ child.meta?.title }}</template>
          </el-menu-item>
        </el-sub-menu>
      </template>
    </el-menu>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import { authRoutes } from '@/router'
import type { RouteRecordRaw } from 'vue-router'

const route = useRoute()
const appStore = useAppStore()
const userStore = useUserStore()

const collapsed = computed(() => appStore.sidebarCollapsed)
const activeMenu = computed(() => route.path)

// 检查是否有权限访问某个路由
function hasPermission(route: RouteRecordRaw): boolean {
  const permission = route.meta?.permission as string | undefined
  if (!permission) {
    return true
  }
  return userStore.hasPermission(permission)
}

// 过滤有权限的子路由
function getFilteredChildren(route: RouteRecordRaw): RouteRecordRaw[] {
  if (!route.children) {
    return []
  }
  return route.children.filter(child => {
    // 过滤隐藏的路由
    if (child.meta?.hidden) {
      return false
    }
    // 检查权限
    return hasPermission(child)
  })
}

// 过滤有权限的菜单路由
const filteredMenuRoutes = computed(() => {
  return authRoutes.filter(r => {
    // 过滤隐藏的路由
    if (r.meta?.hidden) {
      return false
    }
    // 检查父级权限
    if (!hasPermission(r)) {
      return false
    }
    // 如果有子路由，检查是否有任何子路由有权限
    if (r.children && r.children.length > 0) {
      const filteredChildren = getFilteredChildren(r)
      return filteredChildren.length > 0
    }
    return true
  })
})

function getMenuPath(route: RouteRecordRaw): string {
  if (route.children && route.children.length === 1) {
    return `${route.path}/${route.children[0].path}`
  }
  return route.path
}

function getMenuMeta(route: RouteRecordRaw) {
  if (route.children && route.children.length === 1) {
    return route.children[0].meta || {}
  }
  return route.meta || {}
}
</script>

<style scoped>
.sidebar {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 16px;
  background-color: #263445;
}

.logo-img {
  width: 32px;
  height: 32px;
}

.logo-text {
  margin-left: 12px;
  color: #fff;
  font-size: 16px;
  font-weight: 600;
  white-space: nowrap;
}

.el-menu {
  border-right: none;
  flex: 1;
  overflow-y: auto;
}

.el-menu:not(.el-menu--collapse) {
  width: 220px;
}
</style>

import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAppStore = defineStore('app', () => {
  // 侧边栏折叠状态
  const sidebarCollapsed = ref(false)
  
  // 当前激活的菜单
  const activeMenu = ref('')

  // 方法
  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  function setSidebarCollapsed(collapsed: boolean) {
    sidebarCollapsed.value = collapsed
  }

  function setActiveMenu(menu: string) {
    activeMenu.value = menu
  }

  return {
    sidebarCollapsed,
    activeMenu,
    toggleSidebar,
    setSidebarCollapsed,
    setActiveMenu
  }
})

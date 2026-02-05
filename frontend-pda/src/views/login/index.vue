<template>
  <div class="login-page">
    <div class="login-header">
      <h1>仓储管理系统</h1>
      <p>PDA 移动端</p>
    </div>
    
    <van-form @submit="handleLogin" class="login-form">
      <van-cell-group inset>
        <van-field
          v-model="form.username"
          name="username"
          label="用户名"
          placeholder="请输入用户名"
          :rules="[{ required: true, message: '请输入用户名' }]"
          clearable
        />
        <van-field
          v-model="form.password"
          type="password"
          name="password"
          label="密码"
          placeholder="请输入密码"
          :rules="[{ required: true, message: '请输入密码' }]"
          clearable
        />
      </van-cell-group>
      
      <div class="login-button">
        <van-button round block type="primary" native-type="submit" :loading="loading">
          登录
        </van-button>
      </div>
    </van-form>
    
    <div class="login-footer">
      <p>© 2024 仓储管理系统</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { showToast } from 'vant'
import { useUserStore } from '@/stores/user'
import { login } from '@/api/auth'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

const loading = ref(false)
const form = reactive({
  username: '',
  password: ''
})

async function handleLogin() {
  loading.value = true
  
  try {
    const res = await login(form)
    
    userStore.setToken(res.data.token)
    userStore.setUserInfo(res.data.user)
    
    showToast({
      message: '登录成功',
      type: 'success'
    })
    
    // 跳转到之前的页面或首页
    const redirect = route.query.redirect as string
    router.push(redirect || '/')
  } catch (error: any) {
    // 只显示后端返回的错误信息，不在控制台打印错误
    const message = error.response?.data?.message || '登录失败，请稍后重试'
    showToast({
      message,
      type: 'fail'
    })
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: linear-gradient(135deg, #1989fa 0%, #07c160 100%);
}

.login-header {
  padding: 60px 20px 40px;
  text-align: center;
  color: #fff;
}

.login-header h1 {
  font-size: 28px;
  margin-bottom: 8px;
}

.login-header p {
  font-size: 14px;
  opacity: 0.8;
}

.login-form {
  flex: 1;
  padding: 20px;
}

.login-button {
  margin: 30px 16px;
}

.login-footer {
  padding: 20px;
  text-align: center;
  color: rgba(255, 255, 255, 0.6);
  font-size: 12px;
}
</style>

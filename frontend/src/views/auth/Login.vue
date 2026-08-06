<template>
  <el-container style="min-height: 100vh; justify-content: center; align-items: center;">
    <el-card style="width: 400px">
      <h2 style="text-align: center; margin-bottom: 24px">登入</h2>
      <el-form :model="form" @submit.prevent="handleLogin">
        <el-form-item label="Email">
          <el-input v-model="form.email" type="email" />
        </el-form-item>
        <el-form-item label="密碼">
          <el-input v-model="form.password" type="password" show-password />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" native-type="submit" style="width: 100%" :loading="loading">
            登入
          </el-button>
        </el-form-item>
      </el-form>
      <div v-if="errorMsg" style="text-align: center; color: #f56c6c; margin-bottom: 12px; font-size: 14px; padding: 8px; background: #fef0f0; border-radius: 4px;">
        {{ errorMsg }}
      </div>
      <div style="text-align: center">
        還沒有帳號？<router-link to="/register">立即註冊</router-link>
      </div>
    </el-card>
  </el-container>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '../../stores/auth'

const router = useRouter()
const auth = useAuthStore()
const loading = ref(false)
const errorMsg = ref('')
const form = reactive({ email: '', password: '' })

async function handleLogin() {
  errorMsg.value = ''
  if (!form.email) { errorMsg.value = '請填寫 Email'; return }
  if (!form.password) { errorMsg.value = '請填寫 密碼'; return }

  loading.value = true
  try {
    await auth.login(form.email, form.password)
    ElMessage.success('登入成功')
    router.push('/dashboard')
  } catch (e: any) {
    errorMsg.value = e.message || '登入失敗，請稍後再試'
  } finally {
    loading.value = false
  }
}
</script>
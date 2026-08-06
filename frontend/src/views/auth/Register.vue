<template>
  <el-container style="min-height: 100vh; justify-content: center; align-items: center;">
    <el-card style="width: 400px">
      <h2 style="text-align: center; margin-bottom: 24px">註冊</h2>
      <el-form :model="form" @submit.prevent="handleRegister">
        <el-form-item label="姓名" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="Email" required>
          <el-input v-model="form.email" type="email" />
        </el-form-item>
        <el-form-item label="密碼" required>
          <el-input v-model="form.password" type="password" show-password />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" native-type="submit" style="width: 100%" :loading="loading">
            註冊
          </el-button>
        </el-form-item>
      </el-form>
      <div v-if="errorMsg" style="text-align: center; color: #f56c6c; margin-bottom: 12px; font-size: 14px">
        {{ errorMsg }}
      </div>
      <div style="text-align: center">
        已經有帳號？<router-link to="/login">登入</router-link>
      </div>
      <div style="text-align: center; margin-top: 8px; font-size: 13px; color: #909399">
        註冊後可建立或加入家庭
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
const form = reactive({ name: '', email: '', password: '' })

async function handleRegister() {
  errorMsg.value = ''
  if (!form.name) { errorMsg.value = '請填寫 姓名'; return }
  if (!form.email) { errorMsg.value = '請填寫 Email'; return }
  if (!form.password) { errorMsg.value = '請填寫 密碼'; return }

  loading.value = true
  try {
    await auth.register(form.name, form.email, form.password)
    ElMessage.success('註冊成功！請建立或加入家庭')
    router.push('/dashboard')
  } catch (e: any) {
    errorMsg.value = e.message || '註冊失敗，請稍後再試'
  } finally {
    loading.value = false
  }
}
</script>
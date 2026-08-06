<template>
  <el-container style="min-height: 100vh; background: #e8f4f8">
    <el-header style="display: flex; align-items: center; justify-content: space-between; background: #fff; border-bottom: 1px solid #eee; padding: 0 20px;">
      <router-link to="/" style="text-decoration: none; color: inherit;">
        <h2 style="margin: 0">Ted製作</h2>
      </router-link>
      <div v-if="auth.isLoggedIn">
        <router-link to="/dashboard">
          <el-button size="small" type="primary" style="margin-right: 8px">前往後台</el-button>
        </router-link>
        <span style="margin-right: 12px; font-size: 14px;">{{ auth.user?.name }}</span>
        <el-button size="small" type="danger" plain @click="handleLogout">登出</el-button>
      </div>
      <div v-else>
        <router-link to="/login">
          <el-button type="primary" plain size="small">登入</el-button>
        </router-link>
        <router-link to="/register" style="margin-left: 8px;">
          <el-button type="primary" size="small">註冊</el-button>
        </router-link>
      </div>
    </el-header>
    <el-main style="background: transparent">
      <router-view />
    </el-main>
  </el-container>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()

function handleLogout() {
  auth.logout()
  router.push('/')
}
</script>
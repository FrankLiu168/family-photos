<template>
  <el-container style="min-height: 100vh; background: #f5f0e1">
    <el-aside width="220px" style="background: #304156">
      <div style="padding: 20px; color: #fff; font-size: 18px; font-weight: bold; text-align: center; border-bottom: 1px solid rgba(255,255,255,.1)">
        家庭相簿管理
      </div>
      <el-menu
        :default-active="route.path"
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409EFF"
        style="border-right: none"
        @select="handleMenuSelect"
      >
        <el-menu-item index="/dashboard">
          <el-icon><HomeFilled /></el-icon>
          <span>儀表板</span>
        </el-menu-item>
        <el-menu-item index="/dashboard/albums">
          <el-icon><PictureFilled /></el-icon>
          <span>相簿管理</span>
        </el-menu-item>
        <el-menu-item index="/dashboard/albums/create">
          <el-icon><Plus /></el-icon>
          <span>新增相簿</span>
        </el-menu-item>
        <el-menu-item index="/dashboard/family">
          <el-icon><UserFilled /></el-icon>
          <span>家庭管理</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header style="display: flex; align-items: center; justify-content: space-between; background: #fff; border-bottom: 1px solid #eee; padding: 0 20px;">
        <span style="font-size: 16px; font-weight: 500">{{ auth.user?.name || '使用者' }}</span>
        <div>
          <router-link to="/">
            <el-button size="small" style="margin-right: 8px">回到前台</el-button>
          </router-link>
          <el-button type="danger" size="small" @click="handleLogout">登出</el-button>
        </div>
      </el-header>
      <el-main style="background: transparent">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { HomeFilled, PictureFilled, Plus, UserFilled } from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

function handleMenuSelect(index: string) {
  router.push(index)
}

function handleLogout() {
  auth.logout()
  router.push('/login')
}
</script>
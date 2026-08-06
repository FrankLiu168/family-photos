<template>
  <div>
    <h1>新增相簿</h1>
    <el-card style="max-width: 500px">
      <el-form :model="form" @submit.prevent="handleCreate">
        <el-form-item label="相簿名稱" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" native-type="submit" :loading="loading">建立</el-button>
          <router-link to="/dashboard/albums">
            <el-button style="margin-left: 8px">取消</el-button>
          </router-link>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAlbumStore } from '../../stores/album'

const router = useRouter()
const albumStore = useAlbumStore()
const loading = ref(false)
const form = reactive({ name: '', description: '' })

async function handleCreate() {
  loading.value = true
  try {
    await albumStore.createAlbum(form.name, form.description)
    ElMessage.success('相簿建立成功')
    router.push('/dashboard/albums')
  } catch (e: any) {
    ElMessage.error(e.message || '建立失敗')
  } finally {
    loading.value = false
  }
}
</script>
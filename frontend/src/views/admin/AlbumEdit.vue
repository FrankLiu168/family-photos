<template>
  <div>
    <h1>編輯相簿</h1>
    <el-card style="max-width: 500px">
      <el-form :model="form" @submit.prevent="handleUpdate">
        <el-form-item label="相簿名稱" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" native-type="submit" :loading="loading">儲存</el-button>
          <router-link to="/dashboard/albums">
            <el-button style="margin-left: 8px">取消</el-button>
          </router-link>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAlbumStore } from '../../stores/album'

const route = useRoute()
const router = useRouter()
const albumStore = useAlbumStore()
const loading = ref(false)
const form = reactive({ name: '', description: '' })

onMounted(async () => {
  const id = route.params.id as string
  await albumStore.fetchAlbum(id)
  if (albumStore.currentAlbum) {
    form.name = albumStore.currentAlbum.name
    form.description = albumStore.currentAlbum.description || ''
  }
})

async function handleUpdate() {
  loading.value = true
  try {
    const id = route.params.id as string
    await albumStore.updateAlbum(id, form.name, form.description)
    ElMessage.success('已更新')
    router.push('/dashboard/albums')
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}
</script>

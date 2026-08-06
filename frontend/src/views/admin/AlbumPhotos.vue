<template>
  <div>
    <div style="display: flex; justify-content: space-between; align-items: center">
      <div>
        <h1>照片管理</h1>
        <p v-if="albumStore.currentAlbum" style="color: #909399">{{ albumStore.currentAlbum.name }}</p>
      </div>
      <div>
        <router-link :to="`/dashboard/albums`">
          <el-button size="small">回相簿列表</el-button>
        </router-link>
      </div>
    </div>

    <el-upload
      drag
      multiple
      :auto-upload="false"
      :show-file-list="false"
      :on-change="handleFileChange"
      style="margin-bottom: 20px"
    >
      <el-icon class="el-icon--upload" :size="48"><UploadFilled /></el-icon>
      <div>拖曳照片到這裡，或點擊上傳</div>
    </el-upload>

    <div v-if="uploading" style="margin-bottom: 16px">
      <el-progress :percentage="uploadProgress" />
    </div>

    <el-row :gutter="8">
      <el-col v-for="photo in albumStore.photos" :key="photo.id" :xs="12" :sm="8" :md="4" style="margin-bottom: 8px">
        <el-card :body-style="{ padding: '4px' }" shadow="hover">
          <div style="height: 120px; overflow: hidden; border-radius: 4px">
            <img :src="`/api/photos/${photo.id}/thumb?size=200`" style="width: 100%; height: 100%; object-fit: cover" />
          </div>
          <div style="padding: 4px; font-size: 12px; color: #909399; overflow: hidden; text-overflow: ellipsis; white-space: nowrap">
            {{ photo.original_name }}
          </div>
          <div style="padding: 4px">
            <el-button size="small" type="danger" @click="handleDelete(photo.id)">刪除</el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { UploadFilled } from '@element-plus/icons-vue'
import { useAlbumStore } from '../../stores/album'

const route = useRoute()
const albumStore = useAlbumStore()
const uploading = ref(false)
const uploadProgress = ref(0)

onMounted(async () => {
  const id = route.params.id as string
  await albumStore.fetchAlbum(id)
  await albumStore.fetchPhotos(id)
})

async function handleFileChange(file: any) {
  uploading.value = true
  uploadProgress.value = 0
  try {
    const id = route.params.id as string
    const result = await albumStore.uploadPhotos(id, [file.raw])
    uploadProgress.value = 100
    if (result.errors?.length) {
      ElMessage.warning(result.errors.join(', '))
    } else {
      ElMessage.success('上傳成功')
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    uploading.value = false
  }
}

async function handleDelete(photoId: string) {
  try {
    await albumStore.deletePhoto(photoId)
    ElMessage.success('已刪除')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}
</script>

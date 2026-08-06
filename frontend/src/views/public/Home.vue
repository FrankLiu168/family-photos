<template>
  <div style="max-width: 1200px; margin: 0 auto; padding: 20px">
    <h1>家庭相簿</h1>
    <p style="color: #909399; margin-bottom: 24px">分享家庭的每一刻</p>

    <div v-if="loading" style="text-align: center; padding: 60px">
      <el-icon class="is-loading" :size="32"><Loading /></el-icon>
    </div>

    <div v-else-if="albums.length === 0" style="text-align: center; padding: 60px; color: #909399">
      <el-empty description="目前還沒有相簿" />
    </div>

    <el-row v-else :gutter="16">
      <el-col v-for="album in albums" :key="album.id" :xs="12" :sm="8" :md="6" style="margin-bottom: 20px">
        <el-card :body-style="{ padding: '0px' }" shadow="hover">
          <router-link :to="`/albums/${album.id}`" style="text-decoration: none; color: inherit">
            <div style="height: 160px; background: #f0f2f5; display: flex; align-items: center; justify-content: center; overflow: hidden">
              <img v-if="album.cover_photo_id" :src="`/api/photos/${album.cover_photo_id}/thumb?size=800`" style="width: 100%; height: 100%; object-fit: cover" />
              <el-icon v-else :size="48" color="#c0c4cc"><PictureFilled /></el-icon>
            </div>
            <div style="padding: 12px">
              <h3 style="margin: 0 0 4px">{{ album.name }}</h3>
              <p style="margin: 0; font-size: 12px; color: #909399">{{ album.family_name }}</p>
            </div>
          </router-link>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '../../api'
import { Loading, PictureFilled } from '@element-plus/icons-vue'

const albums = ref<any[]>([])
const loading = ref(true)

onMounted(async () => {
  try {
    albums.value = await api.get<any[]>('/public/albums')
  } catch {
  } finally {
    loading.value = false
  }
})
</script>
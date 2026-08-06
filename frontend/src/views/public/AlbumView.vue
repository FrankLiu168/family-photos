<template>
  <div style="max-width: 1000px; margin: 0 auto; padding: 20px">
    <el-button text @click="$router.push('/')" style="margin-bottom: 16px">&lt; 回首頁</el-button>
    <h1>{{ album?.name }}</h1>
    <p v-if="album?.description" style="color: #909399">{{ album.description }}</p>

    <div v-if="loading" style="text-align: center; padding: 60px">
      <el-icon class="is-loading" :size="32"><Loading /></el-icon>
    </div>

    <el-row v-else :gutter="8">
      <el-col v-for="photo in photos" :key="photo.id" :xs="12" :sm="8" :md="6" style="margin-bottom: 8px">
        <div
          style="height: 180px; background: #f0f2f5; overflow: hidden; cursor: pointer; border-radius: 4px"
          @click="openLightbox(photo)"
        >
          <img :src="`/api/photos/${photo.id}/thumb?size=800`" style="width: 100%; height: 100%; object-fit: cover" />
        </div>
      </el-col>
    </el-row>

    <teleport to="body">
      <div v-if="lightboxVisible" class="lightbox-overlay" @click.self="closeLightbox">
        <div style="position: relative; max-width: 90vw; max-height: 90vh">
          <el-button class="lightbox-close" circle @click="closeLightbox">X</el-button>
          <img :src="lightboxSrc" style="max-width: 100%; max-height: 90vh; object-fit: contain" />
        </div>
      </div>
    </teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import { Loading } from '@element-plus/icons-vue'

const route = useRoute()
const album = ref<any>(null)
const photos = ref<any[]>([])
const loading = ref(true)
const lightboxVisible = ref(false)
const lightboxSrc = ref('')

onMounted(async () => {
  try {
    const id = route.params.id as string
    album.value = await api.get(`/albums/${id}`)
    photos.value = await api.get(`/albums/${id}/photos`)
  } catch {
  } finally {
    loading.value = false
  }
})

function openLightbox(photo: any) {
  lightboxSrc.value = `/api/photos/${photo.id}/thumb?size=800`
  lightboxVisible.value = true
}

function closeLightbox() {
  lightboxVisible.value = false
}
</script>

<style scoped>
.lightbox-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0,0,0,.9);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 9999;
}
.lightbox-close {
  position: absolute;
  top: -40px;
  right: 0;
  color: #fff;
}
</style>

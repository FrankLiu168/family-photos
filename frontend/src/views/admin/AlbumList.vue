<template>
  <div>
    <div style="display: flex; justify-content: space-between; align-items: center">
      <h1>相簿管理</h1>
      <router-link to="/dashboard/albums/create">
        <el-button type="primary">新增相簿</el-button>
      </router-link>
    </div>

    <div v-if="loading" style="text-align: center; padding: 60px">
      <el-icon class="is-loading" :size="32"><Loading /></el-icon>
    </div>

    <div v-else-if="error" style="text-align: center; padding: 40px">
      <el-result status="error" :title="error" />
    </div>

    <div v-else-if="albumStore.albums.length === 0" style="text-align: center; padding: 40px; color: #909399">
      <el-empty description="還沒有相簿" />
    </div>

    <el-table v-else :data="albumStore.albums" style="width: 100%">
      <el-table-column prop="name" label="名稱" />
      <el-table-column label="封面" width="100">
        <template #default="{ row }">
          <img
            v-if="row.cover_photo_id"
            :src="`/api/photos/${row.cover_photo_id}/thumb?size=200`"
            style="width: 60px; height: 60px; object-fit: cover; border-radius: 4px"
          />
          <el-icon v-else :size="32" color="#c0c4cc"><PictureFilled /></el-icon>
        </template>
      </el-table-column>
      <el-table-column prop="description" label="描述" />
      <el-table-column label="更新時間" width="180">
        <template #default="{ row }">{{ formatTime(row.updated_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="280">
        <template #default="{ row }">
          <router-link :to="`/dashboard/albums/${row.id}/photos`">
            <el-button size="small" type="primary">照片</el-button>
          </router-link>
          <router-link :to="`/dashboard/albums/${row.id}/edit`" style="margin-left: 4px">
            <el-button size="small">編輯</el-button>
          </router-link>
          <el-button size="small" type="danger" style="margin-left: 4px" @click="handleDelete(row.id)">
            刪除
          </el-button>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useAlbumStore } from '../../stores/album'
import { PictureFilled, Loading } from '@element-plus/icons-vue'

const albumStore = useAlbumStore()
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  try {
    await albumStore.fetchAlbums()
  } catch (e: any) {
    error.value = e.message || '載入相簿失敗'
  } finally {
    loading.value = false
  }
})

async function handleDelete(id: string) {
  try {
    await ElMessageBox.confirm('確定刪除此相簿？所有照片也將一併刪除', '確認')
    await albumStore.deleteAlbum(id)
    ElMessage.success('已刪除')
  } catch (e: any) {
    if (e.message) ElMessage.error(e.message)
  }
}

function formatTime(t: string) {
  if (!t) return ''
  const d = new Date(t)
  const pad = (n: number) => n.toString().padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}
</script>
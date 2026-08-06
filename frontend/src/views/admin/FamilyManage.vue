<template>
  <div>
    <h1>家庭管理</h1>

    <el-card style="margin-bottom: 20px">
      <template #header>
        <span>家庭資訊</span>
      </template>
      <div v-if="albumStore.family">
        <p><strong>家庭名稱：</strong>{{ albumStore.family.name }}</p>
        <p><strong>邀請碼：</strong>
          <el-tag>{{ albumStore.family.invite_code }}</el-tag>
          <el-button size="small" style="margin-left: 8px" @click="copyInviteCode">複製</el-button>
          <el-button v-if="isCreator" size="small" @click="handleRegenerate">重新產生</el-button>
        </p>
        <el-divider />
        <el-button type="danger" plain @click="handleLeaveFamily">退出家庭</el-button>
        <el-button v-if="albumStore.members.length <= 1" type="danger" @click="handleDeleteFamily" style="margin-left: 8px">刪除家庭</el-button>
      </div>
    </el-card>

    <el-card>
      <template #header>
        <span>成員列表</span>
      </template>
      <el-table :data="albumStore.members">
        <el-table-column prop="name" label="姓名" />
        <el-table-column prop="email" label="Email" />
        <el-table-column label="加入時間" width="160">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column v-if="isCreator" label="操作" width="100">
          <template #default="{ row }">
            <el-button v-if="row.id !== auth.user?.id" size="small" type="danger" @click="handleRemove(row.id)">
              移除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useAuthStore } from '../../stores/auth'
import { useAlbumStore } from '../../stores/album'

const router = useRouter()
const auth = useAuthStore()
const albumStore = useAlbumStore()

const isCreator = computed(() => auth.user?.id === albumStore.family?.created_by)

onMounted(async () => {
  await Promise.all([
    albumStore.fetchFamily(),
    albumStore.fetchMembers(),
  ])
})

function copyInviteCode() {
  if (albumStore.family) {
    navigator.clipboard.writeText(albumStore.family.invite_code)
    ElMessage.success('已複製邀請碼')
  }
}

function formatTime(t: string) {
  if (!t) return ''
  const d = new Date(t)
  const pad = (n: number) => n.toString().padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

async function handleRegenerate() {
  await albumStore.regenerateInviteCode()
  ElMessage.success('邀請碼已更新')
}

async function handleRemove(userId: string) {
  try {
    await albumStore.removeMember(userId)
    ElMessage.success('已移除')
  } catch (e: any) {
    ElMessage.error(e.message || '移除失敗')
  }
}

async function handleLeaveFamily() {
  try {
    await ElMessageBox.confirm(
      '確定要退出此家庭？' + (isCreator.value ? ' 你是建立者，退出後將自動轉移建立者給其他成員。' : ''),
      '退出家庭',
      { confirmButtonText: '退出', cancelButtonText: '取消', type: 'warning' }
    )
    await albumStore.leaveFamily()
    ElMessage.success('已退出家庭')
    router.push('/dashboard')
  } catch (e: any) {
    if (e.message) ElMessage.error(e.message)
  }
}

async function handleDeleteFamily() {
  try {
    await ElMessageBox.confirm(
      '確定要刪除此家庭？所有相簿和照片將永久刪除，且無法復原。',
      '刪除家庭',
      { confirmButtonText: '刪除', cancelButtonText: '取消', type: 'warning' }
    )
    await albumStore.deleteFamily()
    ElMessage.success('已刪除家庭')
    router.push('/dashboard')
  } catch (e: any) {
    if (e.message) ElMessage.error(e.message)
  }
}
</script>
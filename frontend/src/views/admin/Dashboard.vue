<template>
  <div>
    <div v-if="!auth.hasFamily" style="max-width: 500px; margin: 0 auto; text-align: center; padding: 40px 0">
      <h1>歡迎，{{ auth.user?.name }}</h1>
      <p style="color: #909399; margin-bottom: 32px">你還沒有加入任何家庭，請加入現有家庭或建立新家庭</p>

      <el-tabs v-model="activeTab">
        <el-tab-pane label="加入家庭" name="join">
          <el-form @submit.prevent="handleJoin">
            <el-form-item label="邀請碼" required>
              <el-input v-model="joinCode" placeholder="請輸入家庭邀請碼" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" native-type="submit" :loading="joining" style="width: 100%">
                加入家庭
              </el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
        <el-tab-pane label="建立家庭" name="create">
          <el-form :model="createForm" @submit.prevent="handleCreate">
            <el-form-item label="家庭名稱" required>
              <el-input v-model="createForm.name" placeholder="例如：陳家相簿" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" native-type="submit" :loading="creating" style="width: 100%">
                建立家庭
              </el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
    </div>

    <template v-else>
      <h1>儀表板</h1>
      <el-row :gutter="20">
        <el-col :span="8">
          <el-card>
            <h3>相簿數量</h3>
            <p style="font-size: 36px; font-weight: bold; color: #409EFF">{{ albumStore.albums.length }}</p>
          </el-card>
        </el-col>
        <el-col :span="8">
          <el-card>
            <h3>家庭名稱</h3>
            <p style="font-size: 18px">{{ albumStore.family?.name || '-' }}</p>
          </el-card>
        </el-col>
        <el-col :span="8">
          <el-card>
            <h3>成員人數</h3>
            <p style="font-size: 36px; font-weight: bold; color: #67C23A">{{ albumStore.members.length }}</p>
          </el-card>
        </el-col>
      </el-row>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '../../stores/auth'
import { useAlbumStore } from '../../stores/album'

const auth = useAuthStore()
const albumStore = useAlbumStore()

const activeTab = ref('join')
const createForm = ref({ name: '' })
const joinCode = ref('')
const creating = ref(false)
const joining = ref(false)

onMounted(async () => {
  if (auth.hasFamily) {
    await Promise.all([
      albumStore.fetchAlbums(),
      albumStore.fetchFamily(),
      albumStore.fetchMembers(),
    ])
  }
})

async function handleCreate() {
  creating.value = true
  try {
    await auth.createFamily(createForm.value.name)
    ElMessage.success('家庭建立成功！')
    await Promise.all([
      albumStore.fetchAlbums(),
      albumStore.fetchFamily(),
      albumStore.fetchMembers(),
    ])
  } catch (e: any) {
    ElMessage.error(e.message || '建立失敗')
  } finally {
    creating.value = false
  }
}

async function handleJoin() {
  joining.value = true
  try {
    await auth.joinFamily(joinCode.value)
    ElMessage.success('成功加入家庭！')
    await Promise.all([
      albumStore.fetchAlbums(),
      albumStore.fetchFamily(),
      albumStore.fetchMembers(),
    ])
  } catch (e: any) {
    ElMessage.error(e.message || '加入失敗')
  } finally {
    joining.value = false
  }
}
</script>
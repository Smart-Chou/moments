<template>
  <div class="p-4 space-y-4">
    <AdminHeader title="用户" searchable v-model:keyword="state.keyword" @search="loadUsers" />

    <div class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden">
      <div class="px-4 py-2.5 border-b border-black/5 dark:border-white/10 flex items-center justify-between gap-2">
        <div class="inline-flex items-center rounded-full border border-gray-200 dark:border-white/10 p-0.5">
          <button
            v-for="opt in roleOptions"
            :key="opt.value"
            class="px-2.5 py-1 rounded-full text-xs whitespace-nowrap transition-colors"
            :class="state.role === opt.value ? 'bg-[#07C160] text-white font-medium' : 'text-gray-500 dark:text-gray-400 hover:bg-black/5 dark:hover:bg-white/10'"
            @click="state.role = opt.value"
          >
            {{ opt.label }}
          </button>
        </div>
        <span class="text-xs text-gray-400 dark:text-gray-500 shrink-0">共 {{ totalUsers }} 位</span>
      </div>
      <div v-if="!loading && users.length > 0" class="divide-y divide-black/5 dark:divide-white/10">
        <div
          v-for="user in users"
          :key="user.id"
          class="flex items-center gap-3 px-4 py-2.5 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
        >
          <NuxtLink :to="'/user/' + user.id" class="flex items-center gap-3 flex-1 min-w-0">
            <img
              :src="user.avatarUrl"
              :class="['w-10 h-10 object-cover ring-1 ring-black/5 dark:ring-white/10 flex-shrink-0', avatarClass]"
              alt="用户头像"
            />
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="text-sm font-semibold text-gray-900 dark:text-white truncate max-w-[140px]">{{ user.nickname || user.username }}</span>
                <span class="text-xs text-gray-400 dark:text-gray-500 truncate max-w-[120px]">@{{ user.username }}</span>
                <span
                  class="inline-flex items-center px-1.5 py-0.5 rounded-full text-[10px] font-medium shrink-0"
                  :class="user.id === 1 ? 'bg-[#07C160]/10 text-[#07C160]' : 'bg-gray-100 text-gray-500 dark:bg-white/5 dark:text-gray-400'"
                >
                  {{ user.id === 1 ? '管理员' : '普通用户' }}
                </span>
              </div>
              <div class="text-xs text-gray-400 dark:text-gray-500 mt-0.5">{{ $dayjs(user.createdAt).format('YYYY-MM-DD') }} 加入</div>
            </div>
          </NuxtLink>

          <div class="flex items-center gap-0.5 flex-shrink-0">
            <UTooltip text="查看用户">
              <UButton
                color="gray"
                variant="ghost"
                size="xs"
                icon="i-carbon-launch"
                :to="'/user/' + user.id"
                target="_blank"
              />
            </UTooltip>
            <UTooltip text="编辑用户">
              <UButton
                color="primary"
                variant="ghost"
                size="xs"
                icon="i-weui-pencil-outlined"
                @click="openUserSettings(user)"
              />
            </UTooltip>
            <UTooltip v-if="user.id !== 1" text="删除用户">
              <UButton
                color="red"
                variant="ghost"
                size="xs"
                icon="i-weui-delete-outlined"
                @click="confirmDelete(user)"
              />
            </UTooltip>
          </div>
        </div>
      </div>

      <div v-if="loading && users.length === 0" class="p-4 space-y-3">
        <USkeleton v-for="i in 8" :key="i" class="h-12 w-full" />
      </div>

      <div v-if="!loading && users.length === 0" class="py-16 text-center">
        <UIcon name="i-carbon-search" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">未找到匹配的用户</p>
      </div>
    </div>

    <div v-if="hasNext && users.length > 0" class="text-center py-4">
      <UButton
        :loading="loadingMore"
        variant="ghost"
        size="sm"
        @click="loadMore"
      >
        加载更多
      </UButton>
    </div>
    <div v-else-if="users.length > 0" class="text-center py-4 text-xs text-gray-400">
      已经到底啦
    </div>

    <USlideover
      v-model="showUserSettingsModal"
      :ui="{
        width: 'w-screen max-w-md',
        overlay: {
          base: 'fixed inset-0 bg-gray-900/50 backdrop-blur-sm',
        },
        background: 'bg-white dark:bg-[#2A2A2A]',
        ring: '',
        rounded: '',
        shadow: 'shadow-xl',
        padding: 'p-0',
        margin: '',
        height: 'h-screen',
      }"
    >
      <div class="sticky top-0 z-10 flex items-center p-4 border-b border-black/5 dark:border-white/10 bg-white dark:bg-[#2A2A2A]">
        <UIcon
          @click="showUserSettingsModal = false"
          name="i-carbon-chevron-left"
          class="w-5 h-5 cursor-pointer mr-4 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 transition-colors"
        />
        <h2 class="text-base font-medium text-gray-900 dark:text-white">编辑 - {{ settingsTargetUser?.username }}</h2>
      </div>

      <div class="h-[calc(100vh-57px)] overflow-y-auto">
        <UserSettings
          v-if="settingsTargetUser"
          :target-user="settingsTargetUser"
          :is-admin-mode="true"
          :on-save="handleUserSettingsSave"
        />
      </div>
    </USlideover>

    <UModal v-model="showDeleteModal">
      <div class="p-6">
        <div class="flex items-center space-x-4 pb-6 mb-6 border-b border-black/5 dark:border-white/10">
          <div class="w-12 h-12 rounded-full bg-red-50 dark:bg-red-900/20 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-weui-delete-outlined" class="w-6 h-6 text-red-500 dark:text-red-400" />
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">删除用户</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">此操作不可逆</p>
          </div>
        </div>

        <div class="mb-8">
          <p class="text-base text-gray-700 dark:text-gray-300 leading-relaxed">
            确定要删除用户 "{{ deleteTarget?.username }}" 吗？
          </p>
        </div>

        <div class="flex justify-end space-x-3">
          <UButton
            color="gray"
            variant="ghost"
            size="md"
            @click="showDeleteModal = false"
            :disabled="deleting"
            class="px-5"
          >
            取消
          </UButton>
          <UButton
            :loading="deleting"
            color="red"
            variant="solid"
            size="md"
            @click="doDelete"
            class="px-6 bg-red-600 hover:bg-red-700 text-white font-medium shadow-sm"
          >
            {{ deleting ? '删除中...' : '确认' }}
          </UButton>
        </div>
      </div>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import type { UserVO, SysConfigVO } from '~/types'
import { useMyFetch } from '~/utils'
import UserSettings from '~/pages/user/settings.vue'
import { toast } from 'vue-sonner'

const sysConfig = useState<SysConfigVO>('sysConfig')
const avatarClass = computed(() => {
  return sysConfig.value?.useCircleAvatar ? 'rounded-full' : 'rounded-lg'
})

interface UserListResponse {
  list: UserVO[]
  hasNext: boolean
  total?: number
}

const users = ref<UserVO[]>([])
const totalUsers = ref(0)
const loading = ref(false)
const loadingMore = ref(false)
const hasNext = ref(false)

const showUserSettingsModal = ref(false)
const settingsTargetUser = ref<UserVO | null>(null)
const showDeleteModal = ref(false)
const deleteTarget = ref<UserVO | null>(null)
const deleting = ref(false)

const state = reactive({
  page: 1,
  size: 12,
  keyword: '',
  role: 0,
})

const roleOptions = [
  { label: '全部', value: 0 },
  { label: '管理员', value: 1 },
  { label: '普通用户', value: 2 },
]

watch(() => state.role, () => {
  loadUsers()
})

const loadUsers = async () => {
  state.page = 1
  loading.value = true
  try {
    const res = await useMyFetch<UserListResponse>('/user/list', state)
    if (res) {
      users.value = res.list || []
      hasNext.value = res.hasNext || false
      totalUsers.value = res.total || users.value.length
    }
  } finally {
    loading.value = false
  }
}

const loadMore = async () => {
  if (loadingMore.value) return
  loadingMore.value = true
  try {
    state.page++
    const res = await useMyFetch<UserListResponse>('/user/list', state)
    if (res) {
      users.value = [...users.value, ...res.list]
      hasNext.value = res.hasNext || false
    }
  } finally {
    loadingMore.value = false
  }
}

const openUserSettings = (user: UserVO) => {
  settingsTargetUser.value = user
  showUserSettingsModal.value = true
}

const handleUserSettingsSave = () => {
  showUserSettingsModal.value = false
  loadUsers()
}

const confirmDelete = (user: UserVO) => {
  deleteTarget.value = user
  showDeleteModal.value = true
}

const doDelete = async () => {
  if (!deleteTarget.value || deleteTarget.value.id === 1) return

  deleting.value = true
  try {
    await useMyFetch(`/user/${deleteTarget.value.id}`, null, 'POST')
    toast.success('删除成功')
    showDeleteModal.value = false
    await loadUsers()
  } catch (error) {
    toast.error('删除失败')
  } finally {
    deleting.value = false
  }
}

onMounted(() => {
  loadUsers()
})
</script>

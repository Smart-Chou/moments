<template>
  <div class="space-y-4">
    <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700">
      <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3">
        <UInput
          v-model="state.keyword"
          placeholder="搜索用户名或昵称..."
          icon="i-weui-search-outlined"
          size="sm"
          @input="debouncedSearch"
          :ui="{ icon: { trailing: { pointer: '' } } }"
          class="w-full sm:w-64"
        >
          <template #trailing>
            <UButton
              v-show="state.keyword"
              icon="i-heroicons-x-mark-20-solid"
              size="2xs"
              color="gray"
              variant="link"
              :padded="false"
              @click="clearSearch"
            />
          </template>
        </UInput>
        <div class="flex items-center space-x-2 text-sm text-gray-600 dark:text-gray-400">
          <span>共</span>
          <span class="font-semibold text-gray-900 dark:text-white">{{ totalUsers }}</span>
          <span>位用户</span>
        </div>
      </div>
    </div>

    <div v-if="viewMode === 'card'" class="space-y-2">
      <div
        v-for="user in users"
        :key="user.id"
        class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700 hover:shadow-md transition-all duration-200 group"
      >
        <div class="flex items-center justify-between gap-4">
          <NuxtLink :to="'/user/' + user.id" class="flex items-center space-x-3 flex-1 min-w-0">
            <img
              :src="user.avatarUrl"
              :class="['w-10 h-10 object-cover ring-2 ring-gray-200 dark:ring-gray-700 flex-shrink-0', avatarClass]"
              alt="用户头像"
            />
            <div class="min-w-0 flex-1">
              <h3 class="font-semibold text-sm text-gray-900 dark:text-white truncate">{{ user.nickname || user.username }}</h3>
              <p class="text-xs text-gray-500 mt-0.5">@{{ user.username }}</p>
              <p class="text-xs text-gray-400 mt-1">{{ $dayjs(user.createdAt).format('YYYY-MM-DD') }} 加入</p>
            </div>
          </NuxtLink>

          <div class="flex items-center space-x-2 flex-shrink-0">
            <span
              class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
              :class="user.id === 1 ? 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-400' : 'bg-blue-50 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400'"
            >
              {{ user.id === 1 ? '管理员' : '普通用户' }}
            </span>

            <div class="flex items-center space-x-1 opacity-0 group-hover:opacity-100 transition-opacity">
              <UTooltip text="查看用户">
                <UButton
                  color="gray"
                  variant="ghost"
                  size="xs"
                  icon="i-heroicons:arrow-top-right-on-square"
                  :to="'/user/' + user.id"
                  target="_blank"
                  @click.stop
                />
              </UTooltip>
              <UTooltip text="编辑用户">
                <UButton
                  color="primary"
                  variant="ghost"
                  size="xs"
                  icon="i-weui-pencil-outlined"
                  @click.stop="openUserSettings(user)"
                />
              </UTooltip>
              <UTooltip v-if="user.id !== 1" text="删除用户">
                <UButton
                  color="red"
                  variant="ghost"
                  size="xs"
                  icon="i-weui-delete-outlined"
                  @click.stop="confirmDelete(user)"
                />
              </UTooltip>
            </div>
          </div>
        </div>
      </div>

      <!-- 空状态 -->
      <div v-if="!loading && users.length === 0" class="py-16 text-center">
        <UIcon name="i-weui-search-outlined" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">未找到匹配的用户</p>
      </div>
    </div>

    <div v-if="viewMode === 'table'" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
      <UTable
        v-if="!loading && users.length > 0"
        :columns="columns"
        :rows="users"
        :loading="loading"
        class="w-full"
        :ui="tableUi"
      >
        <template #id-data="{ row }">
          <span class="text-sm font-mono font-medium text-gray-900 dark:text-gray-100">#{{ row.id }}</span>
        </template>

        <template #username-data="{ row }">
          <div class="flex items-center">
            <NuxtLink :to="'/user/' + row.id">
              <img
                :src="row.avatarUrl"
                :class="['w-8 h-8 object-cover ring-2 ring-gray-200 dark:ring-gray-700', avatarClass]"
                alt="用户头像"
              />
            </NuxtLink>
            <div class="ml-3">
              <div class="text-sm font-medium text-gray-900 dark:text-gray-100">{{ row.nickname || row.username }}</div>
              <div class="text-xs text-gray-500">@{{ row.username }}</div>
            </div>
          </div>
        </template>

        <template #role-data="{ row }">
          <span
            class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
            :class="row.id === 1 ? 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400' : 'bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-400'"
          >
            {{ row.id === 1 ? '管理员' : '普通用户' }}
          </span>
        </template>

        <template #createdAt-data="{ row }">
          <span class="text-sm text-gray-600 dark:text-gray-400">{{ $dayjs(row.createdAt).format('YYYY-MM-DD') }}</span>
        </template>

        <template #actions-data="{ row }">
          <div class="flex items-center justify-end space-x-1">
            <UTooltip text="查看用户">
              <UButton color="gray" variant="ghost" size="xs" icon="i-heroicons:arrow-top-right-on-square" :to="'/user/' + row.id" target="_blank" />
            </UTooltip>
            <UTooltip text="编辑用户">
              <UButton color="primary" variant="ghost" size="xs" icon="i-weui-pencil-outlined" @click="openUserSettings(row)" />
            </UTooltip>
            <UTooltip v-if="row.id !== 1" text="删除用户">
              <UButton color="red" variant="ghost" size="xs" icon="i-weui-delete-outlined" @click="confirmDelete(row)" />
            </UTooltip>
          </div>
        </template>
      </UTable>

      <!-- 空状态 -->
      <div v-if="!loading && users.length === 0" class="py-16 text-center">
        <UIcon name="i-weui-search-outlined" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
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

    <!-- 编辑用户弹窗 -->
    <USlideover
      v-model="showUserSettingsModal"
      :ui="{
        width: 'sm:max-w-md md:max-w-lg lg:max-w-xl w-screen',
        overlay: {
          base: 'fixed inset-0 bg-gray-900/50 backdrop-blur-sm',
        },
        background: 'bg-white dark:bg-gray-900',
        ring: '',
        rounded: '',
        shadow: 'shadow-xl',
        padding: 'p-0',
        margin: '',
        height: 'h-screen',
      }"
    >
      <div class="sticky top-0 z-10 flex items-center p-4 border-b border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900">
        <UIcon
          @click="showUserSettingsModal = false"
          name="i-carbon-chevron-left"
          class="w-5 h-5 cursor-pointer mr-4 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 transition-colors"
        />
        <h2 class="text-lg font-medium text-gray-900 dark:text-white">编辑 - {{ settingsTargetUser?.username }}</h2>
      </div>

      <div class="h-[calc(100vh-12px)] overflow-y-auto">
        <UserSettings
          v-if="settingsTargetUser"
          :target-user="settingsTargetUser"
          :is-admin-mode="true"
          :on-save="handleUserSettingsSave"
        />
      </div>
    </USlideover>

    <UModal v-model="showDeleteModal">
      <div class="p-6 sm:p-8">
        <div class="flex items-center space-x-4 pb-6 mb-6 border-b border-gray-100 dark:border-gray-800">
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

definePageMeta({
  layout: 'admin',
})

const sysConfig = useState<SysConfigVO>('sysConfig')
const avatarClass = computed(() => {
  return sysConfig.value?.useCircleAvatar ? 'rounded-full' : 'rounded-lg'
})

interface UserListResponse {
  list: UserVO[]
  hasNext: boolean
  total?: number
}

const columns = [
  { key: 'id', label: 'ID', class: 'w-16' },
  { key: 'username', label: '用户信息', class: 'min-w-[200px]' },
  { key: 'role', label: '角色', class: 'w-24' },
  { key: 'createdAt', label: '注册时间', class: 'w-32' },
  { key: 'actions', label: '操作', class: 'w-24 text-right' },
]

const tableUi = {
  base: 'divide-y divide-gray-200 dark:divide-gray-700',
  thead: 'bg-gray-50 dark:bg-gray-800/50',
  tbody: 'divide-y divide-gray-200 dark:divide-gray-700',
  tr: { base: 'hover:bg-gray-50 dark:hover:bg-gray-800/50 transition-colors' },
  th: { base: 'px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider' },
  td: { base: 'px-4 py-3' },
}

const users = ref<UserVO[]>([])
const totalUsers = ref(0)
const loading = ref(false)
const loadingMore = ref(false)
const hasNext = ref(false)
const isMobile = ref(false)
const viewMode = computed(() => isMobile.value ? 'card' : 'table')

const checkMobile = () => {
  isMobile.value = window.innerWidth < 768
}

const showUserSettingsModal = ref(false)
const settingsTargetUser = ref<UserVO | null>(null)
const showDeleteModal = ref(false)
const deleteTarget = ref<UserVO | null>(null)
const deleting = ref(false)

const state = reactive({
  page: 1,
  size: 12,
  keyword: '',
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

const handleSearch = () => loadUsers()

const debouncedSearch = useDebounceFn(handleSearch, 300)

const clearSearch = () => {
  state.keyword = ''
  loadUsers()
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
  checkMobile()
  window.addEventListener('resize', checkMobile)
  loadUsers()
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>

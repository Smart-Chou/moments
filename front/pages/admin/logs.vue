<template>
  <div class="space-y-4">
    <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700">
      <div class="flex items-center justify-between gap-3">
        <div class="flex items-center space-x-2 text-sm text-gray-600 dark:text-gray-400">
          <UIcon name="i-solar-document-text-bold-duotone" class="w-5 h-5" />
          <span>共</span>
          <span class="font-semibold text-gray-900 dark:text-white">{{ totalLogs }}</span>
          <span>条记录</span>
        </div>
        <div class="flex items-center justify-end space-x-2">
          <UButton
            color="primary"
            variant="soft"
            size="sm"
            icon="i-heroicons-arrow-path"
            :loading="loading"
            @click="loadLogs"
          >
            刷新
          </UButton>
          <UButton
            color="red"
            variant="soft"
            size="sm"
            icon="i-solar-trash-bin-trash-bold-duotone"
            :loading="clearing"
            @click="confirmClear"
          >
            清空
          </UButton>
        </div>
      </div>
    </div>

    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm">
      <UTable
        v-if="!loading && logs.length > 0"
        :columns="columns"
        :rows="logs"
        :loading="loading"
        class="w-full"
        :ui="tableUi"
      >
        <template #id-data="{ row }">
          <span class="text-sm font-mono font-medium text-gray-900 dark:text-gray-100">#{{ row.id }}</span>
        </template>

        <template #user-data="{ row }">
          <div class="flex items-center space-x-2">
            <UAvatar :src="getUserAvatar(row)" size="xs" />
            <div class="flex flex-col">
              <span class="text-sm font-medium text-gray-900 dark:text-white">{{ row.username }}</span>
              <span v-if="row.userId" class="text-xs text-gray-500">ID: {{ row.userId }}</span>
            </div>
          </div>
        </template>

        <template #ip-data="{ row }">
          <code class="text-xs px-2 py-1 bg-gray-100 dark:bg-gray-700 rounded font-mono text-gray-700 dark:text-gray-300">
            {{ row.ip || '未知' }}
          </code>
        </template>

        <template #module-data="{ row }">
			<span class="text-sm text-gray-600 dark:text-gray-400">
				{{ row.module || '-' }}
			</span>
		</template>
		
		<template #action-data="{ row }">
			<span class="text-sm text-gray-600 dark:text-gray-400">
				{{ row.action || '-' }}
			</span>
		</template>
		
		<template #description-data="{ row }">
			<span class="text-sm text-gray-600 dark:text-gray-400">
				{{ row.description || '-' }}
			</span>
		</template>
		
		<template #device-data="{ row }">
			<span class="text-xs text-gray-600 dark:text-gray-400 truncate max-w-[150px]" :title="row.userAgent">
				{{ parseDevice(row.userAgent) }}
			</span>
		</template>

        <template #status-data="{ row }">
          <UBadge
            :color="row.status === 'success' ? 'green' : 'red'"
            variant="subtle"
            size="sm"
          >
            {{ row.status === 'success' ? '成功' : '失败' }}
          </UBadge>
        </template>

        <template #createdAt-data="{ row }">
          <span class="text-sm text-gray-500 dark:text-gray-400">
            {{ formatTime(row.createdAt) }}
          </span>
        </template>
      </UTable>
    </div>

    <div v-if="hasNext || page > 1" class="flex justify-center">
      <UButton
        v-if="hasNext"
        color="primary"
        variant="soft"
        :loading="loadingMore"
        @click="loadMore"
      >
        加载更多
      </UButton>
      <span v-else class="text-sm text-gray-500 dark:text-gray-400">
        已经到底了
      </span>
    </div>

    <div v-if="!loading && logs.length === 0" class="bg-white dark:bg-gray-800 rounded-xl p-8 shadow-sm border border-gray-100 dark:border-gray-700 text-center">
      <UIcon name="i-solar-document-text-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
      <p class="text-gray-500 dark:text-gray-400">暂无登录记录</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { LoginLogVO } from '~/types'
import { useMyFetch } from '~/utils'
import { toast } from 'vue-sonner'

definePageMeta({
  layout: 'admin',
})

interface LoginLogListResponse {
  list: LoginLogVO[]
  hasNext: boolean
  total: number
}

const columns = [
	{ key: 'id', label: 'ID', class: 'w-16' },
	{ key: 'user', label: '用户', class: 'min-w-[150px]' },
	{ key: 'module', label: '模块', class: 'min-w-[100px]' },
	{ key: 'action', label: '操作', class: 'min-w-[120px]' },
	{ key: 'description', label: '描述', class: 'min-w-[200px]' },
	{ key: 'ip', label: 'IP地址', class: 'min-w-[120px]' },
	{ key: 'status', label: '状态', class: 'w-20 text-center' },
	{ key: 'createdAt', label: '时间', class: 'min-w-[160px]' },
]

const tableUi = {
  base: 'divide-y divide-gray-200 dark:divide-gray-700',
  thead: 'bg-gray-50 dark:bg-gray-800/50',
  tbody: 'divide-y divide-gray-200 dark:divide-gray-700',
  tr: { base: 'hover:bg-gray-50 dark:hover:bg-gray-800/50 transition-colors' },
  th: { base: 'px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider' },
  td: { base: 'px-4 py-3' },
}

const logs = ref<LoginLogVO[]>([])
const totalLogs = ref(0)
const loading = ref(false)
const loadingMore = ref(false)
const clearing = ref(false)
const hasNext = ref(false)
const page = ref(1)
const size = 20

const loadLogs = async () => {
  loading.value = true
  page.value = 1
  try {
    const res = await useMyFetch<LoginLogListResponse>('/user/loginLog/list', { page: 1, size })
    if (res) {
      logs.value = res.list || []
      totalLogs.value = res.total || 0
      hasNext.value = res.hasNext || false
    }
  } catch (error) {
    console.error('加载登录日志失败:', error)
  } finally {
    loading.value = false
  }
}

const loadMore = async () => {
  if (loadingMore.value || !hasNext.value) return
  loadingMore.value = true
  page.value++
  try {
    const res = await useMyFetch<LoginLogListResponse>('/user/loginLog/list', { page: page.value, size })
    if (res) {
      logs.value = [...logs.value, ...(res.list || [])]
      hasNext.value = res.hasNext || false
    }
  } catch (error) {
    console.error('加载更多登录日志失败:', error)
    page.value--
  } finally {
    loadingMore.value = false
  }
}

const confirmClear = () => {
  if (confirm('确定要清空所有登录日志吗？此操作不可恢复。')) {
    clearLogs()
  }
}

const clearLogs = async () => {
  clearing.value = true
  try {
    await useMyFetch('/user/loginLog/clear', null, 'POST')
    logs.value = []
    totalLogs.value = 0
    hasNext.value = false
    toast.success('登录日志已清空')
  } catch (error) {
    console.error('清空登录日志失败:', error)
    toast.error('清空登录日志失败')
  } finally {
    clearing.value = false
  }
}

const formatTime = (time: string) => {
  if (!time) return '未知'
  const d = useDayjs()(time)
  return d.format('YYYY-MM-DD HH:mm:ss')
}

const getUserAvatar = (log: LoginLogVO) => {
  return log.avatarUrl || ''
}

const parseDevice = (userAgent: string | undefined) => {
  if (!userAgent) return '未知设备'

  if (userAgent.includes('Chrome') && !userAgent.includes('Edg')) {
    return 'Chrome'
  } else if (userAgent.includes('Firefox')) {
    return 'Firefox'
  } else if (userAgent.includes('Safari') && !userAgent.includes('Chrome')) {
    return 'Safari'
  } else if (userAgent.includes('Edg')) {
    return 'Edge'
  } else if (userAgent.includes('Mobile')) {
    return '移动浏览器'
  }
  return '其他浏览器'
}

onMounted(() => {
  loadLogs()
})
</script>
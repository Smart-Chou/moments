<template>
  <div class="p-4 space-y-4">
    <AdminHeader title="日志" />

    <div class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden">
      <div class="px-4 py-2.5 border-b border-black/5 dark:border-white/10 flex items-center justify-between">
        <div class="inline-flex items-center rounded-full border border-gray-200 dark:border-white/10 overflow-hidden">
          <button
            class="flex items-center gap-1.5 pl-3 pr-2.5 py-1.5 text-xs text-gray-600 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-white/5 transition-colors"
            :disabled="loading"
            @click="loadLogs"
          >
            <UIcon name="i-carbon-renew" :class="['w-3.5 h-3.5', loading && 'animate-spin']" />
            刷新
          </button>
          <div class="w-px self-stretch bg-gray-200 dark:bg-white/10"></div>
          <button
            class="flex items-center gap-1.5 px-2.5 py-1.5 text-xs text-red-500 hover:bg-red-50 dark:hover:bg-red-500/10 transition-colors"
            @click="showClearConfirm = true"
          >
            <UIcon name="i-weui-delete-outlined" class="w-3.5 h-3.5" />
            清空
          </button>
        </div>
        <span class="text-xs text-gray-400 dark:text-gray-500">共 {{ totalLogs }} 条</span>
      </div>

      <div v-if="loading && logs.length === 0" class="p-4 space-y-3">
        <USkeleton v-for="i in 6" :key="i" class="h-12 w-full" />
      </div>

      <div v-else-if="logs.length === 0" class="py-16 text-center">
        <UIcon name="i-solar-document-text-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">暂无登录记录</p>
      </div>

      <div v-else class="divide-y divide-black/5 dark:divide-white/10">
        <div
          v-for="log in logs"
          :key="log.id"
          class="flex items-start gap-3 px-4 py-3 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
        >
          <UAvatar :src="getUserAvatar(log)" size="sm" class="flex-shrink-0 mt-0.5" />
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2 flex-wrap">
              <span class="text-sm font-semibold text-gray-900 dark:text-white truncate max-w-[140px]" :title="log.username">
                {{ log.username }}
              </span>
              <span
                class="inline-flex items-center px-1.5 py-0.5 rounded-full text-[10px] font-medium"
                :class="log.status === 'success' ? 'bg-[#07C160]/10 text-[#07C160]' : 'bg-[#DE514C]/10 text-[#DE514C]'"
              >
                {{ log.status === 'success' ? '成功' : '失败' }}
              </span>
              <span class="text-xs text-gray-400 dark:text-gray-500">{{ formatTime(log.createdAt) }}</span>
            </div>
            <div class="mt-0.5 flex items-center gap-2 flex-wrap text-xs text-gray-400 dark:text-gray-500 min-w-0">
              <code class="px-1.5 py-0.5 rounded bg-gray-100 dark:bg-white/5 font-mono text-gray-500 dark:text-gray-400">
                {{ log.ip || '未知' }}
              </code>
              <span class="truncate max-w-[140px]" :title="log.userAgent">{{ parseDevice(log.userAgent) }}</span>
              <span v-if="log.module || log.action" class="truncate">{{ [log.module, log.action].filter(Boolean).join(' · ') }}</span>
              <span v-if="log.description" class="truncate max-w-[200px]" :title="log.description">{{ log.description }}</span>
            </div>
          </div>
          <span class="text-xs font-mono text-gray-300 dark:text-gray-600 flex-shrink-0 mt-0.5">#{{ log.id }}</span>
        </div>
      </div>
    </div>

    <div v-if="hasNext || page > 1" class="text-center py-2">
      <UButton
        v-if="hasNext"
        :loading="loadingMore"
        variant="ghost"
        size="sm"
        @click="loadMore"
      >
        加载更多
      </UButton>
      <span v-else class="text-xs text-gray-400">
        已经到底了
      </span>
    </div>

    <Confirm
      v-model="showClearConfirm"
      title="清空日志"
      message="确定要清空所有登录日志吗？该操作不可恢复。"
      confirm-text="清空"
      @confirm="clearLogs"
    />
  </div>
</template>

<script setup lang="ts">
import type { LoginLogVO } from '~/types'
import { useMyFetch } from '~/utils'
import { toast } from 'vue-sonner'

interface LoginLogListResponse {
  list: LoginLogVO[]
  hasNext: boolean
  total: number
}

const logs = ref<LoginLogVO[]>([])
const totalLogs = ref(0)
const loading = ref(false)
const loadingMore = ref(false)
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

const showClearConfirm = ref(false)

const clearLogs = async () => {
  try {
    await useMyFetch('/user/loginLog/clear', null, 'POST')
    showClearConfirm.value = false
    logs.value = []
    totalLogs.value = 0
    hasNext.value = false
    page.value = 1
    toast.success('登录日志已清空')
  } catch (error) {
    console.error('清空登录日志失败:', error)
    toast.error('清空登录日志失败')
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

<template>
  <div class="space-y-4">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
      <div class="lg:col-span-4 bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 p-5 lg:min-h-[340px] flex flex-col justify-between">
        <h2 class="text-sm font-bold text-gray-900 dark:text-white mb-3">您好，欢迎回来~</h2>
        <div class="mt-3 relative rounded-2xl overflow-hidden bg-gradient-to-br from-gray-50 to-gray-100 dark:from-gray-800 dark:to-gray-900 p-4 lg:p-6 shadow-md border border-gray-200 dark:border-gray-700">
          <div class="absolute -top-10 -right-10 w-32 h-32 rounded-full bg-blue-400/5 dark:bg-blue-400/10" />
          <div class="absolute -bottom-14 -left-10 w-28 h-28 rounded-full bg-blue-400/5 dark:bg-blue-400/10" />

          <div class="relative">
            <div class="flex items-start gap-6">
              <div class="flex-1 min-w-0 space-y-2.5">
                <div class="flex items-baseline gap-3">
                  <span class="text-sm text-blue-700 dark:text-blue-400 shrink-0">昵　称</span>
                  <span class="text-lg font-bold tracking-tight text-gray-900 dark:text-white truncate">{{ adminProfile?.nickname || sysConfig?.adminUserName || '管理员' }}</span>
                </div>
                <div class="flex items-baseline gap-3">
                  <span class="text-sm text-blue-700 dark:text-blue-400 shrink-0">用户名</span>
                  <span class="text-base font-medium text-gray-800 dark:text-gray-100 truncate">{{ adminProfile?.username || '-' }}</span>
                </div>
              </div>

              <div class="shrink-0">
                <div class="w-16 h-16 rounded-2xl overflow-hidden shadow-md bg-gray-200 dark:bg-gray-700">
                  <img
                    v-if="adminProfile?.avatarUrl"
                    :src="adminProfile.avatarUrl"
                    alt="管理员头像"
                    class="w-full h-full object-cover"
                  />
                  <div v-else class="w-full h-full flex items-center justify-center bg-gradient-to-br from-blue-100 to-blue-200 dark:from-blue-900 dark:to-blue-800">
                    <UIcon name="i-heroicons-user-circle-solid" class="w-14 h-14 text-blue-500 dark:text-blue-300" />
                  </div>
                </div>
              </div>
            </div>

            <div class="mt-3 flex items-baseline justify-between gap-3">
              <span class="text-sm text-blue-700 dark:text-blue-400 shrink-0">座右铭</span>
              <span class="text-base font-medium text-gray-800 dark:text-gray-100 break-words flex-1 leading-relaxed">{{ adminProfile?.slogan || '-' }}</span>
            </div>

            <div class="mt-5 pt-3 border-t border-gray-200 dark:border-gray-600 flex items-baseline justify-between gap-3">
              <span class="text-sm text-blue-700 dark:text-blue-400 shrink-0">账户ID</span>
              <span class="font-mono text-base tracking-[0.25em] text-gray-900 dark:text-gray-100">{{ adminCardNumber }}</span>
            </div>
          </div>
        </div>

        <div class="mt-6">
          <NuxtLink
            to="/new"
            class="group flex items-center justify-center space-x-2 w-full py-3 rounded-xl text-sm font-medium text-gray-700 dark:text-gray-200 bg-gray-100 dark:bg-gray-700/50 hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors"
          >
            <UIcon name="i-heroicons-plus" class="w-4 h-4" />
            <span>新建动态</span>
          </NuxtLink>
        </div>
      </div>

      <div class="lg:col-span-8 bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 p-3 overflow-hidden">
        <div class="h-full grid grid-cols-1 md:grid-cols-12 gap-2.5">
          <div class="md:col-span-4 flex flex-col gap-2.5">
            <NuxtLink
              to="/new"
              class="group relative overflow-hidden rounded-2xl p-2.5 cursor-pointer transition-all duration-300 hover:scale-[1.02] hover:shadow-lg bg-white dark:bg-gray-800/60 border border-gray-100 dark:border-gray-700/50 shadow-sm flex-1"
            >
              <div class="absolute top-0 right-0 w-16 h-16 -translate-y-1/3 translate-x-1/3 rounded-2xl opacity-20 group-hover:opacity-30 transition-opacity duration-500 bg-blue-500" />
              <div class="absolute bottom-0 left-0 w-12 h-12 translate-y-1/3 -translate-x-1/3 rounded-2xl opacity-10 group-hover:opacity-20 transition-opacity duration-500 bg-blue-500" />
              <div class="relative z-10">
                <div class="flex items-center justify-between mb-1.5">
                  <span class="text-sm">全部动态</span>
                  <div class="w-6 h-6 rounded-lg flex items-center justify-center shadow-sm group-hover:scale-110 transition-transform duration-300 bg-blue-50 dark:bg-blue-900/30">
                    <UIcon name="i-solar-document-text-bold-duotone" class="w-6 h-6 text-blue-500" />
                  </div>
                </div>
                <div class="text-lg font-extrabold tracking-tight text-gray-900 dark:text-white">
                  {{ formatNumber(stats.memos) }}
                </div>
                <div class="flex items-center space-x-1 mt-1">
                  <span class="text-sm font-medium text-blue-500">篇</span>
                </div>
              </div>
            </NuxtLink>

            <NuxtLink
              to="/admin/users"
              class="group relative overflow-hidden rounded-2xl p-2.5 cursor-pointer transition-all duration-300 hover:scale-[1.02] hover:shadow-lg bg-white dark:bg-gray-800/60 border border-gray-100 dark:border-gray-700/50 shadow-sm flex-1"
            >
              <div class="absolute top-0 right-0 w-16 h-16 -translate-y-1/3 translate-x-1/3 rounded-2xl opacity-20 group-hover:opacity-30 transition-opacity duration-500 bg-purple-500" />
              <div class="absolute bottom-0 left-0 w-12 h-12 translate-y-1/3 -translate-x-1/3 rounded-2xl opacity-10 group-hover:opacity-20 transition-opacity duration-500 bg-purple-500" />
              <div class="relative z-10">
                <div class="flex items-center justify-between mb-1.5">
                  <span class="text-sm">注册用户</span>
                  <div class="w-6 h-6 rounded-lg flex items-center justify-center shadow-sm group-hover:scale-110 transition-transform duration-300 bg-purple-50 dark:bg-purple-900/30">
                    <UIcon name="i-solar-users-group-rounded-bold-duotone" class="w-6 h-6 text-purple-500" />
                  </div>
                </div>
                <div class="text-lg font-extrabold tracking-tight text-gray-900 dark:text-white">
                  {{ formatNumber(stats.users) }}
                </div>
                <div class="flex items-center space-x-1 mt-1">
                  <span class="text-sm font-medium text-purple-500">个</span>
                </div>
              </div>
            </NuxtLink>

            <NuxtLink
              to="/admin/comments"
              class="group relative overflow-hidden rounded-2xl p-2.5 cursor-pointer transition-all duration-300 hover:scale-[1.02] hover:shadow-lg bg-white dark:bg-gray-800/60 border border-gray-100 dark:border-gray-700/50 shadow-sm flex-1"
            >
              <div class="absolute top-0 right-0 w-16 h-16 -translate-y-1/3 translate-x-1/3 rounded-2xl opacity-20 group-hover:opacity-30 transition-opacity duration-500 bg-emerald-500" />
              <div class="absolute bottom-0 left-0 w-12 h-12 translate-y-1/3 -translate-x-1/3 rounded-2xl opacity-10 group-hover:opacity-20 transition-opacity duration-500 bg-emerald-500" />
              <div class="relative z-10">
                <div class="flex items-center justify-between mb-1.5">
                  <span class="text-sm">全部评论</span>
                  <div class="w-6 h-6 rounded-lg flex items-center justify-center shadow-sm group-hover:scale-110 transition-transform duration-300 bg-emerald-50 dark:bg-emerald-900/30">
                    <UIcon name="i-solar-chat-round-dots-bold-duotone" class="w-6 h-6 text-emerald-500" />
                  </div>
                </div>
                <div class="text-lg font-extrabold tracking-tight text-gray-900 dark:text-white">
                  {{ formatNumber(stats.comments) }}
                </div>
                <div class="flex items-center space-x-1 mt-1">
                  <span class="text-sm font-medium text-emerald-500">条</span>
                </div>
              </div>
            </NuxtLink>
          </div>

          <!-- 右侧：访问趋势 -->
          <div class="md:col-span-8 flex flex-col min-h-0">
            <div class="group relative flex-1 flex flex-col rounded-2xl p-4 bg-white dark:bg-gray-800/60 border border-gray-100 dark:border-gray-700/50 shadow-sm overflow-hidden">
              <div class="flex items-center justify-between mb-3">
                <div class="flex items-center space-x-3">
                  <div class="w-8 h-8 rounded-xl bg-gradient-to-br from-orange-400 to-red-500 flex items-center justify-center shadow-sm">
                    <UIcon name="i-solar-graph-bold-duotone" class="w-4 h-4 text-white" />
                  </div>
                  <div>
                    <h3 class="text-sm font-semibold text-gray-900 dark:text-white">访问趋势</h3>
                    <p class="text-[11px] text-gray-400 dark:text-gray-500 mt-0.5">最近 7 天</p>
                  </div>
                </div>
                <div class="text-right">
                  <span class="text-gray-500 text-xs">总访问量：</span>
                  <span class="text-base font-bold text-blue-500">{{ formatNumber(siteTotalViews) }}</span>
                </div>
              </div>
              <div class="flex-1 min-h-0">
                <ClientOnly>
                  <AdminViewsChart
                    v-if="trendLabels.length > 0"
                    :labels="trendLabels"
                    :data="trendData"
                    class="h-full"
                  />
                  <div v-else class="h-full flex flex-col items-center justify-center text-gray-400">
                    <UIcon name="i-solar-graph-new-bold-duotone" class="w-6 h-6 mb-1 text-gray-300 dark:text-gray-600" />
                    <span class="text-[10px]">暂无访问数据</span>
                  </div>
                </ClientOnly>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
      <div class="lg:col-span-4 self-start bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
        <div class="px-5 py-2 border-b border-gray-100 dark:border-gray-700 flex items-center justify-between">
          <div class="flex items-center space-x-2.5">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">系统信息</h3>
          </div>
          <NuxtLink
            to="/admin/settings"
            class="p-1.5 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors group"
          >
            <UIcon name="i-heroicons-arrow-right" class="w-4 h-4 text-gray-400 group-hover:text-gray-600 dark:group-hover:text-gray-200 transition-colors" />
          </NuxtLink>
        </div>
        <div class="px-5 py-6 space-y-4 flex-1">
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-500 dark:text-gray-400">项目名称</span>
            <span class="text-sm font-medium text-gray-900 dark:text-white truncate ml-2 max-w-[200px] text-right">Moments</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-500 dark:text-gray-400">版本号</span>
            <span class="text-sm font-semibold text-gray-900 dark:text-white">{{ sysConfig?.version || '-' }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-500 dark:text-gray-400">Commit ID</span>
            <code class="text-xs font-mono text-gray-600 dark:text-gray-400 bg-gray-100 dark:bg-gray-700/50 px-2 py-0.5 rounded">{{ sysConfig?.commitId?.slice(0, 7) || '-' }}</code>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-500 dark:text-gray-400">评论功能</span>
            <span
              class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
              :class="sysConfig?.enableComment ? 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-400' : 'bg-gray-100 text-gray-500 dark:bg-gray-700 dark:text-gray-400'"
            >
              {{ sysConfig?.enableComment ? '已开启' : '已关闭' }}
            </span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-500 dark:text-gray-400">注册功能</span>
            <span
              class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
              :class="sysConfig?.enableRegister ? 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-400' : 'bg-gray-100 text-gray-500 dark:bg-gray-700 dark:text-gray-400'"
            >
              {{ sysConfig?.enableRegister ? '已开启' : '已关闭' }}
            </span>
          </div>
        </div>
      </div>
      <div class="lg:col-span-8 bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden flex flex-col">
        <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700 flex items-center space-x-2.5">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">最近更新</h3>
        </div>
        <div class="px-5 py-3 flex-1 flex flex-col">
          <div
            v-if="behindCount > 0"
            class="mb-3 flex items-center gap-3 px-4 py-2.5 rounded-xl border text-sm"
            :class="behindCount >= 5
              ? 'bg-red-50 dark:bg-red-900/20 border-red-200 dark:border-red-800 text-red-700 dark:text-red-400'
              : 'bg-amber-50 dark:bg-amber-900/20 border-amber-200 dark:border-amber-800 text-amber-700 dark:text-amber-400'"
          >
            <UIcon name="i-heroicons-exclamation-triangle" class="w-4 h-4 flex-shrink-0" />
            <div class="flex-1 min-w-0">
              <p class="text-xs font-medium leading-tight">当前运行版本落后于最新提交 <strong>{{ behindCount }}</strong> 次</p>
            </div>
          </div>

          <!-- 加载中 -->
          <div v-if="commitsLoading && !commits.length" class="flex items-center justify-center py-10 flex-1">
            <UIcon name="i-svg-spinners-90-ring" class="w-6 h-6 text-green-500" />
            <span class="ml-2 text-sm text-gray-400">加载中...</span>
          </div>

          <!-- 加载失败 -->
          <div v-else-if="commitsError" class="flex flex-col items-center justify-center py-10 text-gray-400 flex-1">
            <UIcon name="i-heroicons-exclamation-triangle" class="w-8 h-8 mb-2 text-gray-300 dark:text-gray-600" />
            <p class="text-sm">{{ commitsError }}</p>
            <button
              @click="loadCommits"
              class="mt-3 px-4 py-1.5 text-xs rounded-lg bg-gray-100 dark:bg-gray-700 hover:bg-gray-200 dark:hover:bg-gray-600 text-gray-600 dark:text-gray-300 transition-colors"
            >
              重试
            </button>
          </div>

          <div v-else-if="recentCommits.length" class="flex-1 min-h-0">
            <div class="pl-6 max-h-[180px] overflow-y-auto commits-scrollbar h-full">
              <div class="relative">
                <div class="absolute left-[-11px] top-2 bottom-2 w-0.5 bg-gradient-to-b from-green-400 via-blue-400 to-purple-400 rounded-full" />

                <div
                  v-for="(commit, index) in recentCommits"
                  :key="commit.hash"
                  class="relative pb-4 last:pb-0"
                >
                  <div
                    class="absolute left-[-18px] top-1 w-3.5 h-3.5 rounded-full border-2 bg-white dark:bg-gray-800 z-10"
                    :class="[
                      index === 0
                        ? 'border-green-400 shadow-sm shadow-green-400/30'
                        : 'border-gray-300 dark:border-gray-600'
                    ]"
                  />

                <div class="group">
                  <div class="flex items-start justify-between gap-3">
                    <div class="flex-1 min-w-0">
                      <p class="text-sm font-medium text-gray-900 dark:text-white leading-snug break-words">
                        {{ commit.message }}
                      </p>
                      <div class="flex items-center flex-wrap gap-x-3 gap-y-1 mt-1.5 text-xs text-gray-400 dark:text-gray-500">
                        <code class="font-mono text-[11px] px-1.5 py-0.5 rounded bg-gray-100 dark:bg-gray-700/60 text-gray-500 dark:text-gray-400">
                          {{ commit.shortHash }}
                        </code>
                        <span class="flex items-center space-x-1">
                          <UIcon name="i-heroicons-user" class="w-3 h-3" />
                          <span>{{ commit.author }}</span>
                        </span>
                        <span class="flex items-center space-x-1">
                          <UIcon name="i-heroicons-calendar-days" class="w-3 h-3" />
                          <span>{{ commit.date }}</span>
                        </span>
                      </div>
                    </div>
                    <span
                      v-if="index === 0"
                      class="flex-shrink-0 inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-medium bg-green-50 text-green-600 dark:bg-green-900/30 dark:text-green-400"
                    >
                      LATEST
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

          <div v-else class="flex flex-col items-center justify-center py-10 text-gray-400 flex-1">
            <UIcon name="i-heroicons-inbox" class="w-8 h-8 mb-2 text-gray-300 dark:text-gray-600" />
            <p class="text-sm">暂无提交记录</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { SysConfigVO, CommitListVO } from '~/types'
import { useMyFetch } from '~/utils'
import { toast } from 'vue-sonner'

definePageMeta({
  layout: 'admin',
})

const sysConfig = useState<SysConfigVO>('sysConfig')

const stats = ref({
  memos: 0,
  users: 0,
  comments: 0,
})

const trendLabels = ref<string[]>([])
const trendData = ref<number[]>([])
const siteTotalViews = ref<number>(0)

const commits = ref<CommitListVO['commits']>([])
const behindCount = ref(0)
const commitsLoading = ref(false)
const commitsError = ref('')

const recentCommits = computed(() => {
  const now = new Date()
  const monthAgo = new Date(now.getFullYear(), now.getMonth() - 1, now.getDate()).getTime()
  return commits.value.filter((c) => {
    const t = new Date(c.date).getTime()
    return !Number.isNaN(t) && t >= monthAgo
  })
})

// 词义化数字
const formatNumber = (num: number): string => {
  if (num >= 100000000) {
    return (num / 100000000).toFixed(1) + '亿'
  } else if (num >= 10000) {
    return (num / 10000).toFixed(1) + 'w'
  } else if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'k'
  }
  return num.toString()
}

type AdminProfile = {
  id?: number
  username?: string
  nickname?: string
  avatarUrl?: string
  slogan?: string
  createdAt?: string
}
const adminProfile = ref<AdminProfile | null>(null)

const adminCardNumber = computed(() => {
  const raw = adminProfile.value?.createdAt
  const d = raw ? new Date(raw) : null
  const valid = d && !isNaN(d.getTime())
  const yyyymmdd = valid
    ? String(d.getFullYear()).padStart(4, '0') + String(d.getMonth() + 1).padStart(2, '0') + String(d.getDate()).padStart(2, '0')
    : '00000000'
  const idPart = String(adminProfile.value?.id ?? 0).padStart(2, '0').slice(-2)
  return yyyymmdd + idPart
})

const loadCommits = async () => {
  commitsLoading.value = true
  commitsError.value = ''
  try {
    const result = await useMyFetch<CommitListVO>('/commit/list')
    if (result) {
      commits.value = result.commits || []
      behindCount.value = result.behindCount || 0
    }
  } catch (e: any) {
    commitsError.value = e.message || '获取提交记录失败'
  } finally {
    commitsLoading.value = false
  }
}

onMounted(async () => {
  try {
    if (!sysConfig.value) {
      const config = await useMyFetch<SysConfigVO>('/sysConfig/getFull')
      if (config) {
        sysConfig.value = config
      }
    }

    const [memosRes, commentsRes, trendRes, siteTotalViewsRes, profileRes, userRes] = await Promise.all([
      useMyFetch<{ total: number }>('/memo/list', { page: 1, size: 1 }),
      useMyFetch<{ total: number }>('/comment/list', { page: 1, size: 1 }),
      useMyFetch<{ labels: string[]; data: number[] }>('/memo/viewsTrend', null, 'GET'),
      useMyFetch<{ totalViews: number }>('/memo/totalViews', null, 'GET'),
      useMyFetch<AdminProfile>('/user/profile'),
      useMyFetch<{ total: number }>('/user/list', { page: 1, size: 1 }).catch(() => null),
    ])

    if (profileRes) {
      adminProfile.value = profileRes
    }

    if (memosRes) {
      stats.value.memos = memosRes.total || 0
    }

    if (trendRes) {
      trendLabels.value = trendRes.labels || []
      trendData.value = trendRes.data || []
    }

    if (siteTotalViewsRes) {
      siteTotalViews.value = siteTotalViewsRes.totalViews || 0
    }

    if (commentsRes) {
      stats.value.comments = commentsRes.total || 0
    }

    if (userRes) {
      stats.value.users = userRes.total || 0
    }

    loadCommits()
  } catch (error) {
    console.error('加载仪表盘数据失败:', error)
    toast.error('加载数据失败')
  }
})
</script>

<style scoped>
.commits-scrollbar::-webkit-scrollbar {
  width: 5px;
}
.commits-scrollbar::-webkit-scrollbar-track {
  background: transparent;
  border-radius: 10px;
}
.commits-scrollbar::-webkit-scrollbar-thumb {
  background: linear-gradient(to bottom, #86efac, #60a5fa, #c084fc);
  border-radius: 10px;
}
.commits-scrollbar::-webkit-scrollbar-thumb:hover {
  background: linear-gradient(to bottom, #4ade80, #3b82f6, #a855f7);
}

/* Firefox 滚动条 */
.commits-scrollbar {
  scrollbar-width: thin;
  scrollbar-color: #60a5fa transparent;
}
</style>

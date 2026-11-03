<template>
  <div class="p-4 space-y-4">
    <AdminHeader title="概览" />

    <div class="flex flex-col md:flex-row gap-3">
      <div class="flex-1 min-w-0 bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm p-4 flex flex-col">
        <h2 class="text-base text-gray-900 dark:text-white">您好，欢迎回来~</h2>
        <div class="mt-3 flex-1 rounded-xl bg-gradient-to-br from-gray-50 to-gray-100 dark:from-white/5 dark:to-white/10 p-4">
          <div class="flex items-start justify-between gap-3">
            <div class="space-y-2 min-w-0">
              <div class="flex items-baseline gap-2 min-w-0">
                <span class="text-sm text-blue-500 shrink-0">昵　称</span>
                <span class="text-base text-gray-900 dark:text-white truncate">{{ adminProfile?.nickname || adminProfile?.username || '-' }}</span>
              </div>
              <div class="flex items-baseline gap-2 min-w-0">
                <span class="text-sm text-blue-500 shrink-0">用户名</span>
                <span class="text-base text-gray-900 dark:text-white truncate">{{ adminProfile?.username || '-' }}</span>
              </div>
              <div class="flex items-baseline gap-2 min-w-0">
                <span class="text-sm text-blue-500 shrink-0">座右铭</span>
                <span class="text-base text-gray-900 dark:text-white truncate">{{ adminProfile?.slogan || '这个人很懒，什么都没留下' }}</span>
              </div>
            </div>
            <img
              :src="adminProfile?.avatarUrl || '/avatar.webp'"
              class="w-14 h-14 rounded-2xl object-cover ring-4 ring-white dark:ring-white/10 shadow-md shrink-0 bg-gray-100 dark:bg-white/5"
              alt="头像"
            />
          </div>
          <div class="mt-3 pt-3 border-t border-black/5 dark:border-white/10 flex items-center justify-between">
            <span class="text-sm text-blue-500">账户ID</span>
            <span class="font-mono text-base tracking-[0.15em] text-gray-900 dark:text-white">{{ adminCardNumber }}</span>
          </div>
        </div>
        <button
          @click="navigateTo('/new')"
          class="mt-3 w-full flex items-center justify-center gap-1.5 py-2.5 rounded-lg bg-gray-50 dark:bg-white/5 text-sm text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-white/10 transition-colors"
        >
          <UIcon name="i-weui-add-outlined" class="w-4 h-4" />
          <span>新建动态</span>
        </button>
      </div>

      <div class="grid grid-cols-1 gap-3 md:w-[200px] shrink-0">
        <NuxtLink
          to="/new"
          class="relative bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm p-3.5 overflow-hidden hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
        >
          <div class="absolute top-2.5 right-2.5 w-9 h-9 rounded-lg bg-blue-100 dark:bg-blue-500/20 flex items-center justify-center">
            <UIcon name="i-solar-document-text-bold-duotone" class="w-5 h-5 text-blue-500" />
          </div>
          <div class="text-sm text-gray-700 dark:text-gray-300">全部动态</div>
          <div class="text-xl font-bold text-gray-900 dark:text-white mt-1.5 leading-tight">{{ formatNumber(stats.memos) }}</div>
          <div class="text-xs text-blue-400 mt-0.5">篇</div>
        </NuxtLink>

        <NuxtLink
          to="/admin/users"
          class="relative bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm p-3.5 overflow-hidden hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
        >
          <div class="absolute top-2.5 right-2.5 w-9 h-9 rounded-lg bg-purple-100 dark:bg-purple-500/20 flex items-center justify-center">
            <UIcon name="i-solar-users-group-rounded-bold-duotone" class="w-5 h-5 text-purple-500" />
          </div>
          <div class="text-sm text-gray-700 dark:text-gray-300">注册用户</div>
          <div class="text-xl font-bold text-gray-900 dark:text-white mt-1.5 leading-tight">{{ formatNumber(stats.users) }}</div>
          <div class="text-xs text-purple-400 mt-0.5">个</div>
        </NuxtLink>

        <NuxtLink
          to="/admin/comments"
          class="relative bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm p-3.5 overflow-hidden hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
        >
          <div class="absolute top-2.5 right-2.5 w-9 h-9 rounded-lg bg-[#07C160]/10 dark:bg-[#07C160]/20 flex items-center justify-center">
            <UIcon name="i-solar-chat-round-dots-bold-duotone" class="w-5 h-5 text-[#07C160]" />
          </div>
          <div class="text-sm text-gray-700 dark:text-gray-300">全部评论</div>
          <div class="text-xl font-bold text-gray-900 dark:text-white mt-1.5 leading-tight">{{ formatNumber(stats.comments) }}</div>
          <div class="text-xs text-[#07C160] mt-0.5">条</div>
        </NuxtLink>
      </div>
    </div>

    <div class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm p-4">
      <div class="flex items-center justify-between mb-3">
        <div class="flex items-center gap-2.5">
          <div class="w-8 h-8 rounded-full bg-[#07C160]/10 flex items-center justify-center">
            <UIcon name="i-solar-graph-bold-duotone" class="w-4 h-4 text-[#07C160]" />
          </div>
          <div>
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">访问趋势</h3>
            <p class="text-[11px] text-gray-400 dark:text-gray-500 mt-0.5">最近 7 天</p>
          </div>
        </div>
        <div class="text-right">
          <span class="text-gray-400 text-xs">总访问量 </span>
          <span class="text-sm font-bold text-[#07C160]">{{ formatNumber(siteTotalViews) }}</span>
        </div>
      </div>
      <div class="h-60">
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

    <div class="space-y-4">
      <div class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden">
        <div class="px-4 py-3 border-b border-black/5 dark:border-white/10 flex items-center justify-between">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">系统信息</h3>
          <NuxtLink
            to="/admin/settings"
            class="p-1.5 rounded-lg hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors group"
          >
            <UIcon name="i-heroicons-arrow-right" class="w-4 h-4 text-gray-400 group-hover:text-[#07C160] transition-colors" />
          </NuxtLink>
        </div>
        <div class="px-4 py-4 space-y-3">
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
            <code class="text-xs font-mono text-gray-600 dark:text-gray-400 bg-gray-100 dark:bg-white/5 px-2 py-0.5 rounded">{{ sysConfig?.commitId?.slice(0, 7) || '-' }}</code>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-500 dark:text-gray-400">评论功能</span>
            <span
              class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
              :class="sysConfig?.enableComment ? 'bg-[#07C160]/10 text-[#07C160]' : 'bg-gray-100 text-gray-500 dark:bg-white/5 dark:text-gray-400'"
            >
              {{ sysConfig?.enableComment ? '已开启' : '已关闭' }}
            </span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-500 dark:text-gray-400">注册功能</span>
            <span
              class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
              :class="sysConfig?.enableRegister ? 'bg-[#07C160]/10 text-[#07C160]' : 'bg-gray-100 text-gray-500 dark:bg-white/5 dark:text-gray-400'"
            >
              {{ sysConfig?.enableRegister ? '已开启' : '已关闭' }}
            </span>
          </div>
        </div>
      </div>
      <div class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden flex flex-col">
        <div class="px-4 py-3 border-b border-black/5 dark:border-white/10">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">最近更新</h3>
        </div>
        <div class="px-4 py-3 flex-1 flex flex-col">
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

          <div v-if="commitsLoading && !commits.length" class="flex items-center justify-center py-10 flex-1">
            <UIcon name="i-carbon-circle-dash" class="w-6 h-6 animate-spin text-[#07C160]" />
            <span class="ml-2 text-sm text-gray-400">加载中...</span>
          </div>

          <div v-else-if="commitsError" class="flex flex-col items-center justify-center py-10 text-gray-400 flex-1">
            <UIcon name="i-heroicons-exclamation-triangle" class="w-8 h-8 mb-2 text-gray-300 dark:text-gray-600" />
            <p class="text-sm">{{ commitsError }}</p>
            <button
              @click="loadCommits"
              class="mt-3 px-4 py-1.5 text-xs rounded-full border border-[#07C160] text-[#07C160] hover:bg-[#07C160]/10 transition-colors"
            >
              重试
            </button>
          </div>

          <div v-else-if="recentCommits.length" class="flex-1 min-h-0">
            <div class="pl-6 max-h-[180px] overflow-y-auto commits-scrollbar h-full">
              <div class="relative">
                <div class="absolute left-[-11px] top-2 bottom-2 w-0.5 bg-[#07C160]/40 rounded-full" />

                <div
                  v-for="(commit, index) in recentCommits"
                  :key="commit.hash"
                  class="relative pb-4 last:pb-0"
                >
                  <div
                    class="absolute left-[-18px] top-1 w-3.5 h-3.5 rounded-full border-2 bg-white dark:bg-[#2A2A2A] z-10"
                    :class="[
                      index === 0
                        ? 'border-[#07C160]'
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
                        <code class="font-mono text-[11px] px-1.5 py-0.5 rounded bg-gray-100 dark:bg-white/5 text-gray-500 dark:text-gray-400">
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
                      class="flex-shrink-0 inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-medium bg-[#07C160]/10 text-[#07C160]"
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
  background: rgba(7, 193, 96, 0.4);
  border-radius: 10px;
}
.commits-scrollbar::-webkit-scrollbar-thumb:hover {
  background: rgba(7, 193, 96, 0.7);
}

/* Firefox 滚动条 */
.commits-scrollbar {
  scrollbar-width: thin;
  scrollbar-color: rgba(7, 193, 96, 0.4) transparent;
}
</style>

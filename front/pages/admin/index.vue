<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
      <p class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">欢迎回来，这是你的站点数据总览</p>
    </div>

    <div class="grid grid-cols-2 sm:grid-cols-3 gap-4 lg:gap-5">
      <NuxtLink
        :to="statCards[0].to"
        class="group relative overflow-hidden rounded-2xl p-5 cursor-pointer transition-all duration-300 hover:scale-[1.02] hover:shadow-lg col-span-2 sm:col-span-1"
        :class="statCards[0].bgClass"
      >
        <div class="absolute top-0 right-0 w-32 h-32 -translate-y-1/2 translate-x-1/2 rounded-full opacity-10 group-hover:opacity-20 transition-opacity duration-500"
          :class="statCards[0].dotClass" />
        <div class="absolute bottom-0 left-0 w-24 h-24 translate-y-1/2 -translate-x-1/2 rounded-full opacity-10 group-hover:opacity-20 transition-opacity duration-500"
          :class="statCards[0].dotClass" />

        <div class="relative z-10">
          <div class="flex items-center justify-between mb-4">
            <span class="text-sm font-medium opacity-80" :class="statCards[0].textClass">{{ statCards[0].label }}</span>
            <div class="w-10 h-10 rounded-xl flex items-center justify-center shadow-sm group-hover:scale-110 transition-transform duration-300"
              :class="statCards[0].iconBgClass">
              <UIcon :name="statCards[0].icon" class="w-5 h-5" :class="statCards[0].iconColorClass" />
            </div>
          </div>
          <div class="text-3xl font-extrabold tracking-tight mb-1" :class="statCards[0].valueClass">
            {{ statCards[0].formattedValue }}
          </div>
          <div class="flex items-center space-x-1.5">
            <UIcon :name="statCards[0].trendIcon" class="w-3.5 h-3.5" :class="statCards[0].trendColorClass" />
            <span class="text-xs font-medium" :class="statCards[0].trendColorClass">{{ statCards[0].trendLabel }}</span>
          </div>
        </div>
      </NuxtLink>

      <NuxtLink
        v-for="card in statCards.slice(1)"
        :key="card.label"
        :to="card.to"
        class="group relative overflow-hidden rounded-2xl p-5 cursor-pointer transition-all duration-300 hover:scale-[1.02] hover:shadow-lg"
        :class="card.bgClass"
      >
        <div class="absolute top-0 right-0 w-32 h-32 -translate-y-1/2 translate-x-1/2 rounded-full opacity-10 group-hover:opacity-20 transition-opacity duration-500"
          :class="card.dotClass" />
        <div class="absolute bottom-0 left-0 w-24 h-24 translate-y-1/2 -translate-x-1/2 rounded-full opacity-10 group-hover:opacity-20 transition-opacity duration-500"
          :class="card.dotClass" />

        <div class="relative z-10">
          <div class="flex items-center justify-between mb-4">
            <span class="text-sm font-medium opacity-80" :class="card.textClass">{{ card.label }}</span>
            <div class="w-10 h-10 rounded-xl flex items-center justify-center shadow-sm group-hover:scale-110 transition-transform duration-300"
              :class="card.iconBgClass">
              <UIcon :name="card.icon" class="w-5 h-5" :class="card.iconColorClass" />
            </div>
          </div>
          <div class="text-3xl font-extrabold tracking-tight mb-1" :class="card.valueClass">
            {{ card.formattedValue }}
          </div>
          <div class="flex items-center space-x-1.5">
            <UIcon :name="card.trendIcon" class="w-3.5 h-3.5" :class="card.trendColorClass" />
            <span class="text-xs font-medium" :class="card.trendColorClass">{{ card.trendLabel }}</span>
          </div>
        </div>
      </NuxtLink>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 lg:gap-5">
      <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
          <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-2.5">
                <UIcon name="i-solar-graph-bold-duotone" class="w-4 h-4" />
                <h3 class="text-sm text-gray-900 dark:text-white">访问趋势</h3>
              </div>
              <div class="text-right">
                <span class="text-gray-500 text-xs ml-1">总访问量：</span>
                <span class="text-xl font-bold text-blue-500">{{ formatNumber(siteTotalViews) }}</span>
              </div>
            </div>
          </div>
          <div class="px-5 py-4">
            <div class="h-48">
              <ClientOnly>
                <AdminViewsChart
                  v-if="trendLabels.length > 0"
                  :labels="trendLabels"
                  :data="trendData"
                />
              </ClientOnly>
            </div>
          </div>
      </div>
      <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
        <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700 flex items-center justify-between">
          <div class="flex items-center space-x-2.5">
            <UIcon name="i-solar-server-bold-duotone" class="w-4 h-4" />
            <h3 class="text-sm text-gray-900 dark:text-white">系统信息</h3>
          </div>
          <NuxtLink
            to="/admin/settings"
            class="p-1.5 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors group"
          >
            <UIcon name="i-heroicons-arrow-right" class="w-4 h-4 text-gray-400 group-hover:text-gray-600 dark:group-hover:text-gray-200 transition-colors" />
          </NuxtLink>
        </div>
        <div class="px-5 py-4 space-y-4">
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-500 dark:text-gray-400">项目名称</span>
            <span class="text-sm font-medium text-gray-900 dark:text-white truncate ml-2 max-w-[130px] text-right">Moments</span>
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
    </div>

    <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
      <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700 flex items-center justify-between">
        <div class="flex items-center space-x-2.5">
          <div class="w-7 h-7 rounded-lg bg-gradient-to-br from-orange-400 to-red-500 flex items-center justify-center">
            <UIcon name="i-lucide-git-commit" class="w-4 h-4 text-white" />
          </div>
          <div>
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">提交记录</h3>
            <p class="text-xs text-gray-400 dark:text-gray-500 mt-0.5">Git Commit History</p>
          </div>
        </div>
        <div v-if="commits.length" class="flex items-center space-x-1.5">
          <UBadge color="neutral" variant="soft" size="xs">
            共 {{ commits.length }} 条
          </UBadge>
          <button
            @click="loadCommits"
            class="p-1.5 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors group"
            :class="{ 'animate-spin': commitsLoading }"
          >
            <UIcon name="i-heroicons-arrow-path" class="w-4 h-4 text-gray-400 group-hover:text-gray-600 dark:group-hover:text-gray-200 transition-colors" />
          </button>
        </div>
      </div>
      <div class="px-5 py-3">
        <!-- 更新提示 -->
        <div
          v-if="behindCount > 0"
          class="mb-4 flex items-center gap-3 px-4 py-3 rounded-xl border text-sm"
          :class="behindCount >= 5
            ? 'bg-red-50 dark:bg-red-900/20 border-red-200 dark:border-red-800 text-red-700 dark:text-red-400'
            : 'bg-amber-50 dark:bg-amber-900/20 border-amber-200 dark:border-amber-800 text-amber-700 dark:text-amber-400'"
        >
          <UIcon name="i-heroicons-exclamation-triangle" class="w-5 h-5 flex-shrink-0" />
          <div class="flex-1 min-w-0">
            <p class="font-medium leading-tight">当前运行版本落后于最新提交</p>
            <p class="text-xs mt-0.5 opacity-80 leading-tight">
              当前运行的 <code class="px-1 py-0.5 rounded font-mono text-[11px]" :class="behindCount >= 5 ? 'bg-red-100 dark:bg-red-800/40' : 'bg-amber-100 dark:bg-amber-800/40'">{{ sysConfig?.commitId?.slice(0, 7) || '-' }}</code>
              落后于最新 <code class="px-1 py-0.5 rounded font-mono text-[11px]" :class="behindCount >= 5 ? 'bg-red-100 dark:bg-red-800/40' : 'bg-amber-100 dark:bg-amber-800/40'">{{ commits[0]?.shortHash }}</code>
              ，相差 <strong>{{ behindCount }}</strong> 次提交
            </p>
          </div>
        </div>

        <!-- 加载中 -->
        <div v-if="commitsLoading && !commits.length" class="flex items-center justify-center py-12">
          <UIcon name="i-svg-spinners-90-ring" class="w-6 h-6 text-green-500" />
          <span class="ml-2 text-sm text-gray-400">加载提交记录中...</span>
        </div>

        <!-- 加载失败 -->
        <div v-else-if="commitsError" class="flex flex-col items-center justify-center py-12 text-gray-400">
          <UIcon name="i-heroicons-exclamation-triangle" class="w-10 h-10 mb-2 text-gray-300 dark:text-gray-600" />
          <p class="text-sm">{{ commitsError }}</p>
          <button
            @click="loadCommits"
            class="mt-3 px-4 py-1.5 text-xs rounded-lg bg-gray-100 dark:bg-gray-700 hover:bg-gray-200 dark:hover:bg-gray-600 text-gray-600 dark:text-gray-300 transition-colors"
          >
            重试
          </button>
        </div>

        <!-- 提交列表 -->
        <div v-else-if="commits.length" class="relative pl-6 max-h-[480px] overflow-y-auto commits-scrollbar">
          <!-- 时间线竖线 -->
          <div class="absolute left-[11px] top-2 bottom-2 w-0.5 bg-gradient-to-b from-green-400 via-blue-400 to-purple-400 rounded-full" />

          <div
            v-for="(commit, index) in commits"
            :key="commit.hash"
            class="relative pb-5 last:pb-0"
          >
            <!-- 时间线圆点 -->
            <div class="absolute left-[-18px] top-1 w-3.5 h-3.5 rounded-full border-2 bg-white dark:bg-gray-800 z-10"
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

        <!-- 暂无数据 -->
        <div v-else class="flex flex-col items-center justify-center py-12 text-gray-400">
          <UIcon name="i-heroicons-inbox" class="w-10 h-10 mb-2 text-gray-300 dark:text-gray-600" />
          <p class="text-sm">暂无提交记录</p>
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

const statCards = computed(() => [
  {
    label: '动态总数',
    value: stats.value.memos,
    formattedValue: formatNumber(stats.value.memos),
    icon: 'i-solar-document-text-bold-duotone',
    to: '/new',
    bgClass: 'bg-white dark:bg-gray-800 border border-gray-100 dark:border-gray-700 shadow-sm',
    dotClass: 'bg-blue-500',
    textClass: 'text-gray-500 dark:text-gray-400',
    iconBgClass: 'bg-blue-50 dark:bg-blue-900/30',
    iconColorClass: 'text-blue-500',
    valueClass: 'text-gray-900 dark:text-white',
    trendIcon: 'i-solar-document-text-bold-duotone',
    trendColorClass: 'text-blue-500',
    trendLabel: '全部动态',
  },
  {
    label: '用户总数',
    value: stats.value.users,
    formattedValue: formatNumber(stats.value.users),
    icon: 'i-solar-users-group-rounded-bold-duotone',
    to: '/admin/users',
    bgClass: 'bg-white dark:bg-gray-800 border border-gray-100 dark:border-gray-700 shadow-sm',
    dotClass: 'bg-purple-500',
    textClass: 'text-gray-500 dark:text-gray-400',
    iconBgClass: 'bg-purple-50 dark:bg-purple-900/30',
    iconColorClass: 'text-purple-500',
    trendIcon: 'i-solar-user-plus-bold-duotone',
    trendColorClass: 'text-purple-500',
    trendLabel: '注册用户',
  },
  {
    label: '评论总数',
    value: stats.value.comments,
    formattedValue: formatNumber(stats.value.comments),
    icon: 'i-solar-chat-round-dots-bold-duotone',
    to: '/admin/comments',
    bgClass: 'bg-white dark:bg-gray-800 border border-gray-100 dark:border-gray-700 shadow-sm',
    dotClass: 'bg-emerald-500',
    textClass: 'text-gray-500 dark:text-gray-400',
    iconBgClass: 'bg-emerald-50 dark:bg-emerald-900/30',
    iconColorClass: 'text-emerald-500',
    trendIcon: 'i-solar-chat-round-dots-bold-duotone',
    trendColorClass: 'text-emerald-500',
    trendLabel: '全部评论',
  },
])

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

    const [memosRes, commentsRes, trendRes, siteTotalViewsRes] = await Promise.all([
      useMyFetch<{ total: number }>('/memo/list', { page: 1, size: 1 }),
      useMyFetch<{ total: number }>('/comment/list', { page: 1, size: 1 }),
      useMyFetch<{ labels: string[]; data: number[] }>('/memo/viewsTrend', null, 'GET'),
      useMyFetch<{ totalViews: number }>('/memo/totalViews', null, 'GET'),
    ])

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

    try {
      const userRes = await useMyFetch<{ total: number }>('/user/list', { page: 1, size: 1 })
      if (userRes) {
        stats.value.users = userRes.total || 0
      }
    } catch (e) {
      console.error('获取用户统计失败', e)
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
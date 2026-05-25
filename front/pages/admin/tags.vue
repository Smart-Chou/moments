<template>
  <div class="space-y-4">
    <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700">
      <UInput
        v-model="searchKeyword"
        placeholder="搜索标签..."
        icon="i-weui-search-outlined"
        size="sm"
        :ui="{ icon: { trailing: { pointer: '' } } }"
        class="w-full sm:w-64"
      >
        <template #trailing>
          <UButton
            v-show="searchKeyword"
            icon="i-heroicons-x-mark-20-solid"
            size="2xs"
            color="gray"
            variant="link"
            :padded="false"
            @click="clearSearch"
          />
        </template>
      </UInput>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <div class="bg-white dark:bg-gray-800 rounded-xl p-5 shadow-sm border border-gray-100 dark:border-gray-700">
        <div class="flex items-center justify-between mb-2">
          <span class="text-sm text-gray-500 dark:text-gray-400">标签总数</span>
          <div class="w-8 h-8 rounded-lg bg-blue-50 dark:bg-blue-900/30 flex items-center justify-center">
            <UIcon name="i-solar-tag-horizontal-bold-duotone" class="w-4 h-4 text-blue-500" />
          </div>
        </div>
        <div class="text-2xl font-bold text-gray-900 dark:text-white">{{ tags.length }}</div>
      </div>

      <div class="bg-white dark:bg-gray-800 rounded-xl p-5 shadow-sm border border-gray-100 dark:border-gray-700">
        <div class="flex items-center justify-between mb-2">
          <span class="text-sm text-gray-500 dark:text-gray-400">使用最多</span>
          <div class="w-8 h-8 rounded-lg bg-green-50 dark:bg-green-900/30 flex items-center justify-center">
            <UIcon name="i-solar-graph-up-bold-duotone" class="w-4 h-4 text-green-500" />
          </div>
        </div>
        <div class="text-base font-semibold text-gray-900 dark:text-white truncate">{{ mostUsedTag || '-' }}</div>
        <div class="text-xs text-gray-400 mt-1">{{ mostUsedCount || 0 }} 次使用</div>
      </div>

      <div class="bg-white dark:bg-gray-800 rounded-xl p-5 shadow-sm border border-gray-100 dark:border-gray-700">
        <div class="flex items-center justify-between mb-2">
          <span class="text-sm text-gray-500 dark:text-gray-400">平均使用</span>
          <div class="w-8 h-8 rounded-lg bg-purple-50 dark:bg-purple-900/30 flex items-center justify-center">
            <UIcon name="i-solar-chart-2-bold-duotone" class="w-4 h-4 text-purple-500" />
          </div>
        </div>
        <div class="text-2xl font-bold text-gray-900 dark:text-white">{{ avgUsage }}</div>
        <div class="text-xs text-gray-400 mt-1">次/标签</div>
      </div>
    </div>

    <!-- 标签云 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-100 dark:border-gray-700 p-6">
      <h3 class="text-base font-semibold text-gray-900 dark:text-white mb-4 flex items-center space-x-2">
        <UIcon name="i-solar-cloud-bold-duotone" class="w-5 h-5 text-blue-500" />
        <span>标签云</span>
      </h3>

      <div v-if="loading" class="space-y-2">
        <USkeleton v-for="i in 10" :key="i" class="h-10 w-full" />
      </div>

      <div v-else-if="filteredTags.length === 0" class="py-12 text-center">
        <UIcon name="i-solar-tag-horizontal-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">{{ searchKeyword ? '未找到匹配的标签' : '暂无标签数据' }}</p>
      </div>

      <div v-else class="flex flex-wrap gap-3">
        <NuxtLink
          v-for="tag in filteredTags"
          :key="tag.name + tag.username"
          :to="'/tags/' + tag.username + '/' + tag.name"
          :style="{ fontSize: getTagSize(tag.count) + 'px' }"
          class="inline-flex items-center px-4 py-2 rounded-full font-medium transition-all duration-200 hover:scale-105 hover:shadow-md cursor-pointer"
          :class="getTagColor(tag.count)"
        >
          <span>{{ tag.name }}</span>
          <span class="ml-1.5 opacity-60 text-xs">({{ tag.count }})</span>
        </NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { UserVO } from '~/types'
import { useMyFetch, parseTags } from '~/utils'
import { toast } from 'vue-sonner'

definePageMeta({
  layout: 'admin',
})

const currentUser = useState<UserVO>('userinfo')

interface TagItem {
  name: string
  count: number
  username: string
}

const tags = ref<TagItem[]>([])
const loading = ref(false)
const searchKeyword = ref('')

const filteredTags = computed(() => {
  if (!searchKeyword.value) return tags.value
  const keyword = searchKeyword.value.toLowerCase()
  return tags.value.filter(t => t.name.toLowerCase().includes(keyword))
})

const totalUsage = computed(() => tags.value.reduce((sum, t) => sum + t.count, 0))
const avgUsage = computed(() => tags.value.length > 0 ? Math.round(totalUsage.value / tags.value.length * 10) / 10 : 0)
const mostUsedTag = computed(() => {
  if (tags.value.length === 0) return null
  return tags.value.reduce((max, t) => t.count > max.count ? t : max, tags.value[0]).name
})
const mostUsedCount = computed(() => {
  if (tags.value.length === 0) return 0
  return Math.max(...tags.value.map(t => t.count))
})

const getTagSize = (count: number) => {
  const minSize = 12
  const maxSize = 18
  if (!mostUsedCount.value || mostUsedCount.value === 0) return minSize
  const ratio = count / mostUsedCount.value
  return Math.round(minSize + ratio * (maxSize - minSize))
}

const getTagColor = (count: number) => {
  if (!mostUsedCount.value || mostUsedCount.value === 0) return 'bg-blue-50 text-blue-600 dark:bg-blue-900/30 dark:text-blue-400'

  const ratio = count / mostUsedCount.value
  if (ratio >= 0.7) return 'bg-red-50 text-red-600 dark:bg-red-900/30 dark:text-red-400'
  if (ratio >= 0.5) return 'bg-orange-50 text-orange-600 dark:bg-orange-900/30 dark:text-orange-400'
  if (ratio >= 0.3) return 'bg-yellow-50 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400'
  if (ratio >= 0.15) return 'bg-green-50 text-green-600 dark:bg-green-900/30 dark:text-green-400'
  return 'bg-blue-50 text-blue-600 dark:bg-blue-900/30 dark:text-blue-400'
}

const clearSearch = () => {
  searchKeyword.value = ''
}

const loadTags = async () => {
  loading.value = true
  try {
    let allMemos: any[] = []
    let page = 1
    let hasNext = true

    while (hasNext) {
      const res = await useMyFetch<{ list: any[]; total: number; hasNext: boolean }>('/memo/list', {
        page,
        size: 50,
      })
      if (res) {
        allMemos = [...allMemos, ...(res.list || [])]
        hasNext = res.hasNext || false
        page++
      } else {
        break
      }
    }

    const tagMap = new Map<string, { count: number; username: string }>()
    allMemos.forEach(memo => {
      const memoTags = parseTags(memo.tags)
      const username = memo.user?.username || 'admin'
      memoTags.forEach(tag => {
        const trimmed = tag.trim()
        if (trimmed) {
          const key = `${username}:${trimmed}`
          const existing = tagMap.get(key)
          if (existing) {
            existing.count++
          } else {
            tagMap.set(key, { count: 1, username })
          }
        }
      })
    })

    tags.value = Array.from(tagMap.entries())
      .map(([key, value]) => ({ name: key.split(':')[1], ...value }))
      .sort((a, b) => b.count - a.count)
  } catch (error) {
    console.error('加载标签失败:', error)
    toast.error('加载标签数据失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => loadTags())
</script>

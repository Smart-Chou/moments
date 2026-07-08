<template>
  <div class="min-h-screen bg-[#F7F7F7] dark:bg-[#202020]">
    <Header
      v-if="userProfile"
      :user="userProfile"
      hide-user-info
      center-title="导航"
      :center-actions="!!userProfile.email"
    />

    <div class="max-w-3xl mx-auto px-4 py-6">
      <div class="flex justify-center mb-10">
        <div class="inline-flex items-center gap-1 p-1 bg-gray-100 dark:bg-gray-800 rounded-full shadow-sm">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            class="px-4 py-1.5 text-sm font-medium rounded-full transition-all duration-300"
            :class="activeTab === tab.key ? 'bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm' : 'text-gray-500 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white'"
            @click="activeTab = tab.key"
          >
            {{ tab.label }}
          </button>
        </div>
      </div>

      <div
        class="transition-opacity duration-300"
        :class="loaded ? 'opacity-100' : 'opacity-0'"
      >
        <section v-if="activeTab === 'pages'">
          <div v-if="loaded && pages.length === 0" class="text-center py-20 text-gray-400 text-sm">
            暂无页面
          </div>
          <div v-else-if="pages.length > 0" class="flex flex-col gap-4">
            <NuxtLink
              v-for="page in pages"
              :key="page.id"
              :to="`/${page.slug}`"
              class="group relative flex items-center gap-5 rounded-2xl border border-gray-100 dark:border-neutral-800 bg-white dark:bg-neutral-900 p-6 pr-7 overflow-hidden hover:shadow-xl hover:shadow-gray-200/60 dark:hover:shadow-black/30 hover:border-gray-200 dark:hover:border-neutral-700 hover:-translate-y-0.5 transition-all duration-300"
            >
              <div class="absolute left-0 top-0 bottom-0 w-1 bg-gradient-to-b from-[#07C160] to-[#05a350] opacity-0 group-hover:opacity-100 transition-opacity duration-300" />
              <div class="flex-1 min-w-0">
                <h3 class="text-lg font-semibold text-gray-900 dark:text-white group-hover:text-[#07C160] transition-colors duration-300">
                  {{ page.title }}
                </h3>
                <p v-if="page.description" class="text-sm text-gray-500 dark:text-gray-400 mt-1.5 line-clamp-1">
                  {{ page.description }}
                </p>
                <p v-else class="text-sm text-gray-400 dark:text-gray-500 mt-1.5">
                  点击进入页面
                </p>
              </div>
              <div class="flex items-center gap-2 shrink-0">
                <span class="text-sm font-medium text-gray-400 dark:text-gray-500 opacity-0 group-hover:opacity-100 transition-all duration-300 -translate-x-2 group-hover:translate-x-0">
                  进入
                </span>
                <div class="w-10 h-10 rounded-full bg-gray-100 dark:bg-neutral-800 flex items-center justify-center group-hover:bg-[#07C160] transition-colors duration-300">
                  <UIcon name="i-heroicons-arrow-right" class="w-5 h-5 text-gray-400 dark:text-gray-500 group-hover:text-white transition-colors duration-300" />
                </div>
              </div>
            </NuxtLink>
          </div>
        </section>

        <section v-if="activeTab === 'projects'">
          <div v-if="loaded && projects.length === 0" class="text-center py-20 text-gray-400 text-sm">
            暂无项目
          </div>
          <div v-else-if="projects.length > 0" class="grid grid-cols-1 sm:grid-cols-2 gap-5">
            <a
              v-for="project in projects"
              :key="project.id"
              :href="project.url || '#'"
              target="_blank"
              class="group flex flex-col rounded-xl border border-gray-100 dark:border-neutral-800 bg-white dark:bg-neutral-900 overflow-hidden hover:shadow-lg hover:shadow-gray-200/50 dark:hover:shadow-black/20 hover:border-gray-200 dark:hover:border-neutral-700 transition-all duration-300"
            >
              <div class="relative aspect-[16/9] overflow-hidden bg-gray-50 dark:bg-neutral-800">
                <img
                  v-if="project.coverUrl"
                  :src="project.coverUrl"
                  :alt="project.name"
                  class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
                />
                <div
                  v-else
                  class="absolute inset-0 flex flex-col items-center justify-center"
                >
                  <div class="w-12 h-12 rounded-full bg-gray-100 dark:bg-neutral-700 flex items-center justify-center">
                    <UIcon name="i-heroicons-photo" class="w-5 h-5 text-gray-400 dark:text-gray-500" />
                  </div>
                  <span class="text-xs text-gray-400 dark:text-gray-500 mt-2">暂无封面</span>
                </div>
                <div class="absolute inset-0 bg-gradient-to-t from-black/40 via-transparent to-transparent opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>
                <UIcon name="i-heroicons-arrow-up-right" class="absolute top-3 right-3 w-4 h-4 text-white drop-shadow-md opacity-0 group-hover:opacity-100 transition-all duration-300 translate-y-1 group-hover:translate-y-0" />
              </div>
              <div class="p-4 flex flex-col flex-1">
                <h3 class="text-[15px] font-medium text-gray-900 dark:text-white truncate">
                  {{ project.name }}
                </h3>
                <p v-if="project.description" class="text-sm text-gray-500 dark:text-gray-400 mt-2 line-clamp-2 flex-1">
                  {{ project.description }}
                </p>
              </div>
            </a>
          </div>
        </section>

        <section v-if="activeTab === 'friends'">
          <div v-if="loaded && friends.length === 0" class="text-center py-20 text-gray-400 text-sm">
            暂无友情链接
          </div>
          <div v-else-if="friends.length > 0" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <a
              v-for="friend in friends"
              :key="friend.id"
              :href="friend.url"
              target="_blank"
              class="group relative flex items-center gap-4 rounded-xl border border-gray-100 dark:border-neutral-800 bg-white dark:bg-neutral-900 p-4 pr-5 overflow-hidden hover:shadow-lg hover:shadow-gray-200/50 dark:hover:shadow-black/20 hover:border-gray-200 dark:hover:border-neutral-700 transition-all duration-300"
            >
              <div class="relative shrink-0">
                <img
                  :src="friend.icon"
                  :alt="friend.name"
                  class="w-12 h-12 rounded-xl object-cover bg-gray-100 dark:bg-neutral-800 shadow-md ring-[3px] ring-white dark:ring-neutral-900 group-hover:scale-110 transition-transform duration-300"
                />
              </div>
              <div class="flex-1 min-w-0">
                <h3 class="text-sm font-semibold text-gray-900 dark:text-white truncate group-hover:text-amber-500 transition-colors duration-300">
                  {{ friend.name }}
                </h3>
                <p class="text-[11px] text-gray-400 dark:text-gray-500 mt-0.5 font-medium">
                  {{ getHost(friend.url) }}
                </p>
                <p v-if="friend.desc" class="text-xs text-gray-500 dark:text-gray-400 mt-1.5 line-clamp-1">
                  {{ friend.desc }}
                </p>
              </div>
              <UIcon name="i-heroicons-arrow-up-right" class="w-4 h-4 text-gray-300 dark:text-gray-600 group-hover:text-amber-500 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 transition-all duration-300 shrink-0" />
            </a>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { PageVO, ProjectItem, Friend, UserVO } from '~/types'

type TabKey = 'pages' | 'projects' | 'friends'

const tabs = [
  { key: 'pages' as TabKey, label: '页面' },
  { key: 'projects' as TabKey, label: '项目' },
  { key: 'friends' as TabKey, label: '友链' }
]
const activeTab = ref<TabKey>('pages')

const pages = ref<PageVO[]>([])
const projects = ref<ProjectItem[]>([])
const friends = ref<Friend[]>([])
const userProfile = ref<UserVO | null>(null)
const loaded = ref(false)

const loadData = async () => {
  try {
    const [pageRes, projectRes, friendRes] = await Promise.all([
      useMyFetch<{ list: PageVO[]; total: number }>('/page/list', { page: 1, size: 100 }),
      useMyFetch<{ list: ProjectItem[] }>('/project/list'),
      useMyFetch<{ list: Friend[] }>('/friend/list')
    ])
    if (pageRes) {
      pages.value = pageRes.list || []
    }
    if (projectRes) {
      projects.value = projectRes.list || []
    }
    if (friendRes) {
      friends.value = friendRes.list || []
    }
  } catch (e) {
    pages.value = []
    projects.value = []
    friends.value = []
  } finally {
    loaded.value = true
  }
}

const getHost = (url?: string) => {
  if (!url) return ''
  try {
    const host = new URL(url).hostname
    return host.replace(/^www\./, '')
  } catch {
    return url
  }
}

const loadUserProfile = async () => {
  try {
    const res = await useMyFetch<UserVO>('/user/profile')
    if (res) {
      userProfile.value = res
    }
  } catch (e) {
    userProfile.value = null
  }
}

onMounted(() => {
  loadData()
  loadUserProfile()
})
</script>
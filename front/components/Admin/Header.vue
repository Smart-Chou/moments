<template>
  <div
    ref="headerRef"
    class="z-20 flex items-center gap-1.5 py-3 px-4 -mx-4 -mt-4 relative md:sticky"
    :class="[focusMode ? 'md:top-0' : 'md:top-8', stuck ? 'bg-[#F9F9F9] dark:bg-[#202020]' : '']"
  >
    <button
      v-if="focusMode"
      class="w-8 h-8 -ml-1 flex items-center justify-center rounded-full hover:bg-black/5 dark:hover:bg-white/10 shrink-0"
      title="返回"
      @click="goBack"
    >
      <UIcon name="i-heroicons-chevron-left" class="w-5 h-5 text-gray-600 dark:text-gray-300" />
    </button>

    <div v-if="searchOpen" class="flex-1 min-w-0 flex items-center gap-1">
      <UInput
        ref="searchInputRef"
        :model-value="keyword"
        size="sm"
        icon="i-weui-search-outlined"
        placeholder="搜索..."
        class="w-full"
        :ui="{ rounded: 'rounded-full' }"
        @update:model-value="onKeywordInput"
        @keydown.esc="closeSearch"
      >
        <template #trailing>
          <button
            v-show="keyword"
            class="w-5 h-5 flex items-center justify-center rounded-full bg-black/5 dark:bg-white/10 hover:bg-black/10 dark:hover:bg-white/20 transition-colors"
            @click="clearKeyword"
          >
            <UIcon name="i-heroicons-x-mark-20-solid" class="w-3 h-3 text-gray-500 dark:text-gray-400" />
          </button>
        </template>
      </UInput>
      <button
        class="w-8 h-8 flex items-center justify-center rounded-full bg-black/5 dark:bg-white/10 hover:bg-black/10 dark:hover:bg-white/20 transition-colors shrink-0"
        @click="closeSearch"
      >
        <UIcon name="i-carbon-close" class="w-4 h-4 text-gray-500 dark:text-gray-400" />
      </button>
    </div>

    <template v-else>
      <h1 class="hidden md:block flex-1 min-w-0 truncate text-[17px] text-gray-900 dark:text-white">{{ title }}</h1>
      <div class="flex-1 md:hidden"></div>

      <button
        v-if="searchable"
        class="w-8 h-8 flex items-center justify-center rounded-full bg-black/5 dark:bg-white/10 hover:bg-black/10 dark:hover:bg-white/20 transition-colors shrink-0"
        title="搜索"
        @click="openSearch"
      >
        <UIcon name="i-weui-search-outlined" class="w-[18px] h-[18px] text-gray-600 dark:text-gray-300" />
      </button>

      <div v-if="focusMode" class="relative shrink-0">
        <button
          class="w-8 h-8 flex items-center justify-center rounded-full hover:bg-black/5 dark:hover:bg-white/10"
          title="页面导航"
          @click="menuOpen = !menuOpen"
        >
          <UIcon name="i-weui-more-filled" class="w-5 h-5 text-gray-600 dark:text-gray-300" />
        </button>
        <div
          v-show="menuOpen"
          class="absolute right-0 top-full mt-2 w-52 bg-white dark:bg-[#2A2A2A] rounded-xl shadow-lg border border-black/5 dark:border-white/10 py-2 z-30"
        >
          <button
            v-for="item in menuItems"
            :key="item.label"
            class="w-full flex items-center gap-3 px-4 py-2.5 text-left transition-colors"
            :class="item.active ? 'text-[#07C160] font-medium' : 'text-gray-700 dark:text-gray-200 hover:bg-[#F0F0F0] dark:hover:bg-white/5'"
            @click="item.onClick(); menuOpen = false"
          >
            <UIcon :name="item.icon" class="w-[18px] h-[18px] shrink-0" :class="item.active ? 'text-[#07C160]' : 'text-gray-400 dark:text-gray-500'" />
            <span class="text-sm">{{ item.label }}</span>
            <UIcon v-if="item.active" name="i-carbon-check" class="w-4 h-4 ml-auto text-[#07C160]" />
          </button>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  title: string
  searchable?: boolean
  keyword?: string
}>()

const emit = defineEmits<{
  (e: 'update:keyword', value: string): void
  (e: 'search'): void
}>()

const route = useRoute()
const focusMode = inject<Ref<boolean>>('focusMode', ref(false))

// 吸顶检测：标题栏顶边贴住吸附点后显示背景
const headerRef = ref<HTMLElement | null>(null)
const stuck = ref(false)

const updateStuck = () => {
  const el = headerRef.value
  if (!el) return
  const topOffset = focusMode.value ? 0 : 32
  stuck.value = el.getBoundingClientRect().top <= topOffset + 1
}

watch(focusMode, () => updateStuck())

onMounted(() => {
  window.addEventListener('scroll', updateStuck, { passive: true })
  updateStuck()
})

onUnmounted(() => {
  window.removeEventListener('scroll', updateStuck)
})

const adminNavMenu = [
  { path: '/admin', label: '概览', icon: 'i-carbon-dashboard' },
  { path: '/admin/memos', label: '动态', icon: 'i-carbon-notebook' },
  { path: '/admin/comments', label: '评论', icon: 'i-carbon-chat' },
  { path: '/admin/pages', label: '独立页面', icon: 'i-carbon-document' },
  { path: '/admin/users', label: '用户', icon: 'i-carbon-user-multiple' },
  { path: '/admin/tags', label: '标签', icon: 'i-carbon-tag' },
  { path: '/admin/files', label: '文件', icon: 'i-carbon-folder' },
  { path: '/admin/settings', label: '设置', icon: 'i-carbon-settings' },
  { path: '/admin/logs', label: '日志', icon: 'i-carbon-recently-viewed' },
]

const menuItems = computed(() => {
  const isActive = (path: string) => path === '/admin' ? route.path === '/admin' : route.path.startsWith(path)
  return adminNavMenu.map(item => ({ label: item.label, icon: item.icon, active: isActive(item.path), onClick: () => navigateTo(item.path) }))
})

const goBack = () => useRouter().back()

const searchOpen = ref(false)
const searchInputRef = ref()
const menuOpen = ref(false)

const openSearch = async () => {
  searchOpen.value = true
  await nextTick()
  const input = searchInputRef.value?.$el?.querySelector('input') as HTMLInputElement | null
  input?.focus()
}

const closeSearch = () => {
  searchOpen.value = false
}

const onKeywordInput = (value: string) => {
  emit('update:keyword', value)
  debouncedSearch()
}

// 输入防抖后通知页面搜索；清空时立即搜索
const debouncedSearch = useDebounceFn(() => emit('search'), 300)

const clearKeyword = () => {
  emit('update:keyword', '')
  emit('search')
}
</script>

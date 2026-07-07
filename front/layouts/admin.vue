<template>
  <div v-if="isLoggedIn && global.userinfo.id === 1" class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- 移动端遮罩层 -->
    <div
      v-if="isMobile && sidebarOpen"
      class="fixed inset-0 bg-black/50 z-40 lg:hidden"
      @click="sidebarOpen = false"
    />

    <!-- 侧边栏 -->
    <aside
      :class="[
        'fixed top-0 left-0 z-50 h-full bg-white dark:bg-gray-800 border-r border-gray-200 dark:border-gray-700 transition-all duration-300 ease-in-out',
        isMobile ? (sidebarOpen ? 'translate-x-0' : '-translate-x-full') : '',
        !isMobile ? (collapsed ? 'w-16' : 'w-56') : 'w-56'
      ]"
    >
      <!-- Logo区域 -->
      <div class="h-16 flex items-center px-4 border-b border-gray-200 dark:border-gray-700">
        <div class="flex items-center space-x-3 overflow-hidden">
          <div class="w-8 h-8 rounded-lg bg-gradient-to-br from-green-400 to-emerald-500 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-solar-leaf-bold-duotone" class="w-5 h-5 text-white" />
          </div>
          <span
            v-show="!collapsed || isMobile"
            class="text-lg font-semibold text-gray-900 dark:text-white whitespace-nowrap transition-opacity duration-200"
          >
            后台管理
          </span>
        </div>
        <button
          v-if="!isMobile"
          @click="collapsed = !collapsed"
          class="ml-auto p-2 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
        >
          <UIcon
            :name="collapsed ? 'i-lucide:sidebar-open' : 'i-lucide:sidebar-close'"
            class="w-5 h-5 text-gray-500"
          />
        </button>
        <button
          v-else
          @click="sidebarOpen = false"
          class="ml-auto p-2 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
        >
          <UIcon name="i-heroicons-x-mark" class="w-5 h-5 text-gray-500" />
        </button>
      </div>

      <!-- 导航菜单 -->
      <nav class="p-3 space-y-1 overflow-y-auto h-[calc(100%-8rem)] scrollbar">
        <NuxtLink
          v-for="item in menuItems"
          :key="item.path"
          :to="item.path"
          :class="[
            'flex items-center px-3 py-2.5 rounded-xl transition-all duration-200 group relative',
            isActive(item.path)
              ? 'bg-gradient-to-r from-green-50 to-emerald-50 dark:from-green-900/20 dark:to-emerald-900/20 text-green-600 dark:text-green-400 font-medium shadow-sm'
              : 'text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-700/50 hover:text-gray-900 dark:hover:text-white'
          ]"
          @click="isMobile && (sidebarOpen = false)"
        >
          <UIcon
            :name="item.icon"
            :class="[
              'w-5 h-5 flex-shrink-0 transition-transform',
              isActive(item.path) ? 'scale-110' : 'group-hover:scale-105'
            ]"
          />
          <span
            v-show="!collapsed || isMobile"
            class="ml-3 whitespace-nowrap transition-opacity duration-200"
          >
            {{ item.label }}
          </span>
          <div
            v-if="isActive(item.path) && (!collapsed || isMobile)"
            class="absolute left-0 top-1/2 -translate-y-1/2 w-1 h-6 bg-green-500 rounded-r-full"
          />
        </NuxtLink>
      </nav>

      <!-- 底部区域 -->
      <div class="absolute bottom-0 left-0 right-0 p-3 border-t border-gray-200 dark:border-gray-700">
        <button
          @click="toggleColorMode"
          :class="[
            'w-full flex items-center justify-between px-3 py-2.5 rounded-xl transition-all duration-200 text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-700/50 hover:text-gray-900 dark:hover:text-white'
          ]"
        >
          <div class="flex items-center">
            <UIcon 
              :name="mode.preference === 'light' ? 'i-carbon-sun' : mode.preference === 'dark' ? 'i-carbon-moon' : 'i-weui-display-outlined'" 
              class="w-5 h-5 flex-shrink-0" 
            />
            <span
              v-show="!collapsed || isMobile"
              class="ml-3 whitespace-nowrap"
            >
              {{ modeText }}
            </span>
          </div>
          <!-- 开关样式 -->
          <div
            v-show="!collapsed || isMobile"
            class="relative w-10 h-5 bg-gray-200 dark:bg-gray-700 rounded-full transition-colors"
            :class="{
              'bg-green-500/20 dark:bg-green-400/30': mode.preference === 'dark',
              'bg-blue-500/20 dark:bg-blue-400/30': mode.preference === 'light',
              'bg-purple-500/20 dark:bg-purple-400/30': mode.preference === 'system'
            }"
          >
            <div
              class="absolute top-0.5 left-0.5 w-4 h-4 bg-white dark:bg-gray-200 rounded-full shadow flex items-center justify-center transition-transform"
              :class="{
                'translate-x-5': mode.preference === 'dark' || mode.preference === 'system'
              }"
            >
              <UIcon
                :name="mode.preference === 'light' ? 'i-carbon-sun' : mode.preference === 'dark' ? 'i-carbon-moon' : 'i-weui-display-outlined'"
                class="w-2.5 h-2.5"
                :class="{
                  'text-yellow-500': mode.preference === 'light',
                  'text-indigo-500': mode.preference === 'dark',
                  'text-purple-500': mode.preference === 'system'
                }"
              />
            </div>
          </div>
        </button>
      </div>
    </aside>

    <!-- 主内容区 -->
    <div
      :class="[
        'transition-all duration-300 ease-in-out',
        isMobile ? 'ml-0' : collapsed ? 'ml-16' : 'ml-56'
      ]"
    >
      <!-- 顶部栏 -->
      <header class="sticky top-0 z-30 h-16 bg-white/80 dark:bg-gray-800/80 backdrop-blur-md border-b border-gray-200 dark:border-gray-700">
        <div class="h-full px-4 lg:px-6 flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <!-- 移动端菜单按钮 -->
            <button
              v-if="isMobile"
              @click="sidebarOpen = true"
              class="p-2 -ml-2 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
            >
              <UIcon name="i-heroicons-bars-3" class="w-5 h-5 text-gray-600 dark:text-gray-400" />
            </button>

            <!-- 页面标题 -->
            <h1 class="text-lg font-semibold text-gray-900 dark:text-white">{{ currentPageTitle }}</h1>
          </div>

          <!-- 右侧用户信息 -->
          <div class="flex items-center space-x-3">
            <div ref="dropdownRef" class="relative">
              <button
                ref="dropdownButtonRef"
                @click="showDropdown = !showDropdown"
                class="flex items-center space-x-2 p-1 rounded-xl hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
              >
                <UAvatar
                  :src="currentUser?.avatarUrl"
                  size="sm"
                  class="ring-2 ring-gray-200 dark:ring-gray-700"
                />
                <div class="text-left hidden sm:block">
                  <div class="text-sm font-semibold text-gray-900 dark:text-white">
                    {{ currentUser?.nickname || currentUser?.username || '管理员' }}
                  </div>
                  <div class="text-xs text-gray-500 dark:text-gray-400">
                    管理员
                  </div>
                </div>
                <UIcon
                  name="i-heroicons-chevron-up"
                  class="w-4 h-4 text-gray-400 transition-transform"
                  :class="{ 'rotate-180': !showDropdown }"
                />
              </button>

              <!-- 下拉菜单 -->
              <div
                ref="dropdownMenuRef"
                v-if="showDropdown"
                class="absolute right-0 top-full mt-2 bg-white dark:bg-gray-800 rounded-2xl shadow-xl border border-gray-100 dark:border-gray-700 overflow-hidden z-50"
              >
                <div class="p-1">
                  <NuxtLink
                    to="/"
                    class="flex items-center space-x-2 px-3 py-2.5 rounded-xl text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
                    @click="showDropdown = false"
                  >
                    <UIcon name="i-heroicons-home" class="w-4.5 h-4.5" />
                    <span class="text-sm">返回首页</span>
                  </NuxtLink>
                  <div class="border-t border-gray-100 dark:border-gray-700 mx-1 my-0.5"></div>
                  <button
                    @click="handleLogout"
                    class="w-full flex items-center space-x-2 px-3 py-2.5 rounded-xl text-red-500 hover:bg-red-50 dark:hover:bg-red-500/10 transition-colors"
                  >
                    <UIcon name="i-heroicons-arrow-left-on-rectangle" class="w-4.5 h-4.5" />
                    <span class="text-sm">退出登录</span>
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </header>

      <!-- 页面内容 -->
      <main class="p-4 lg:p-6 overflow-y-auto h-[calc(100vh-4rem)] scrollbar">
        <slot />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { SysConfigVO, UserVO } from '~/types'
import { toast } from 'vue-sonner'
import { useMyFetch } from '~/utils'
import { useGlobalState } from '~/store'

const mode = useColorMode()
const global = useGlobalState()

const isLoggedIn = computed(() => !!global.value.userinfo?.token)

if (!isLoggedIn.value || global.value.userinfo.id !== 1) {
  navigateTo('/', { redirectCode: 301 })
}

const modeText = computed(() => {
  if (mode.preference === 'light') {
    return '深色'
  } else if (mode.preference === 'dark') {
    return '浅色'
  } else {
    return '自动'
  }
})

const toggleColorMode = () => {
  if (mode.preference === 'system') {
    mode.preference = 'dark'
  } else if (mode.preference === 'dark') {
    mode.preference = 'light'
  } else {
    mode.preference = 'system'
  }
}

const currentUser = useState<UserVO>('userinfo')
const route = useRoute()
const router = useRouter()

// 获取最新的用户信息
try {
  const profile = await useMyFetch<UserVO>('/user/profile')
  if (profile) {
    currentUser.value = profile
  }
} catch (error) {
  // 未登录或获取失败
}

const collapsed = ref(false)
const sidebarOpen = ref(false)
const isMobile = ref(false)
const showDropdown = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const dropdownButtonRef = ref<HTMLElement | null>(null)
const dropdownMenuRef = ref<HTMLElement | null>(null)

// 监听下拉打开，设置宽度与外层容器一致
watch(showDropdown, async (newVal) => {
  if (newVal) {
    await nextTick()
    if (dropdownRef.value && dropdownMenuRef.value) {
      const containerWidth = dropdownRef.value.getBoundingClientRect().width
      const minWidth = Math.max(containerWidth, 120)
      dropdownMenuRef.value.style.width = `${minWidth}px`
      dropdownMenuRef.value.style.minWidth = `${minWidth}px`
    }
  }
})

const handleLogout = () => {
  global.value.userinfo = {}
  toast.success('已退出登录')
  navigateTo('/')
}

// 点击外部关闭下拉菜单
const handleClickOutside = (event: MouseEvent) => {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    showDropdown.value = false
  }
}

const menuItems = [
  { path: '/admin', label: '概览', icon: 'i-solar-home-2-bold-duotone' },
  { path: '/admin/memos', label: '动态', icon: 'i-solar-notes-bold-duotone' },
  { path: '/admin/comments', label: '评论', icon: 'i-solar-chat-round-dots-bold-duotone' },
  { path: '/admin/pages', label: '独立页面', icon: 'i-solar-document-text-bold-duotone' },
  { path: '/admin/users', label: '用户', icon: 'i-solar-users-group-rounded-bold-duotone' },
  { path: '/admin/tags', label: '标签', icon: 'i-solar-tag-horizontal-bold-duotone' },
  { path: '/admin/files', label: '文件', icon: 'i-solar-gallery-minimalistic-bold-duotone' },
  { path: '/admin/settings', label: '设置', icon: 'i-solar-settings-bold-duotone' },
  { path: '/admin/logs', label: '日志', icon: 'i-solar-document-text-bold-duotone' },
]

const currentPageTitle = computed(() => {
  const item = menuItems.find(i => {
    if (i.path === '/admin') return route.path === '/admin'
    return route.path.startsWith(i.path)
  })
  return item?.label || '管理后台'
})

const sysConfig = useState<SysConfigVO>('sysConfig')
let sysConfigVO = sysConfig.value
if (!sysConfigVO) {
  sysConfigVO = await useMyFetch<SysConfigVO>('/sysConfig/get')
  if (sysConfigVO) {
    sysConfig.value = sysConfigVO
  }
}

useHead(() => ({
  title: `${currentPageTitle.value} - ${sysConfigVO?.title || '后台管理'}`
}))

const isActive = (path: string) => {
  if (path === '/admin') {
    return route.path === '/admin'
  }
  return route.path.startsWith(path)
}

const checkMobile = () => {
  isMobile.value = window.innerWidth < 1024
  if (!isMobile.value) {
    sidebarOpen.value = false
  }
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
/* 自定义滚动条样式 */
.scrollbar::-webkit-scrollbar {
  width: 10px;
}

.scrollbar::-webkit-scrollbar-track {
  background: transparent;
}

.scrollbar::-webkit-scrollbar-thumb {
  background-color: rgba(156, 163, 175, 0.5);
  padding: 2px;
}

.scrollbar::-webkit-scrollbar-thumb:hover {
  background-color: rgba(156, 163, 175, 0.8);
}

/* 暗色模式下的滚动条样式 */
.dark .scrollbar::-webkit-scrollbar-thumb {
  background-color: rgba(75, 85, 99, 0.5);
}

.dark .scrollbar::-webkit-scrollbar-thumb:hover {
  background-color: rgba(75, 85, 99, 0.8);
}
</style>

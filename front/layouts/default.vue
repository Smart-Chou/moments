<template>
  <div class="relative min-h-screen dark:bg-[#111111]">
    <!-- 专注模式提示 -->
    <Transition name="fade">
      <div
        v-if="focusMode && showFocusTip"
        class="fixed top-4 left-1/2 -translate-x-1/2 z-[100] px-4 py-2 rounded-full bg-gray-900/80 text-white text-sm backdrop-blur-sm shadow-lg"
      >
        您已进入专注模式，按ESC退出
      </div>
    </Transition>

    <!-- 统一布局容器：PC 三栏 / 专注模式 / 移动端 -->
    <div class="min-h-screen md:flex md:justify-center" :class="focusMode ? '' : 'md:pt-6'">
      <div
        class="w-full min-h-screen bg-white dark:bg-[#111111] md:bg-[#E0E0E0] md:dark:bg-[#1E1E1E] md:shrink-0 md:overflow-clip md:shadow-2xl dark:md:shadow-black/40"
        :class="focusMode ? 'md:w-content-focus' : 'md:w-window md:rounded-t-lg'"
      >
        <!-- 顶部标题栏：横跨三栏，仅 PC 非专注模式显示 -->
        <div
          v-show="!focusMode"
          class="sticky top-0 z-10 h-8 bg-[#E0E0E0] dark:bg-[#1E1E1E] backdrop-blur-md hidden md:flex items-center justify-end px-3 shrink-0"
        >
          <div class="flex items-center">
            <button
              v-if="showBackToTop"
              @click="scrollToTop"
              class="w-8 h-8 flex items-center justify-center hover:bg-black/5 dark:hover:bg-white/10 transition-colors"
              title="返回顶部"
            >
              <UIcon name="i-lets-icons-expand-top-stop" class="w-4 h-4 text-gray-700 dark:text-gray-300" />
            </button>
            <button
              @click="toggleFocus"
              class="w-8 h-8 flex items-center justify-center hover:bg-black/5 dark:hover:bg-white/10 transition-colors"
              title="专注模式"
            >
              <UIcon name="i-weui-pad-outlined" class="w-4 h-4 text-gray-700 dark:text-gray-300" />
            </button>
            <button
              @click="goHome"
              class="w-8 h-8 flex items-center justify-center hover:bg-black/5 dark:hover:bg-white/10 transition-colors"
              title="返回首页"
            >
              <UIcon name="i-carbon-close" class="w-4 h-4 text-gray-700 dark:text-gray-300" />
            </button>
          </div>
        </div>

        <!-- 三栏 -->
        <div class="flex items-start md:items-stretch">
          <!-- 左栏：图标导航 -->
          <aside
            v-show="!focusMode"
            class="hidden md:block w-sidebar flex-shrink-0 self-start sticky top-8 h-[calc(100vh-2rem)] bg-[#E0E0E0] dark:bg-[#1E1E1E] backdrop-blur-md z-40"
          >
            <div class="h-full flex flex-col items-center pt-2.5 pb-5">
              <!-- 站长头像：点击弹出资料卡 -->
              <div ref="profileCardRef" class="relative mb-6">
                <button
                  @click="toggleProfileCard"
                  class="block w-9 h-9 rounded-lg overflow-hidden hover:opacity-90 transition-opacity focus:outline-none"
                  @mouseenter="showAvatarTip"
                  @mouseleave="hideTip"
                >
                  <img
                    :src="currentUser?.avatarUrl || '/avatar.webp'"
                    class="w-full h-full object-cover"
                    alt="avatar"
                  />
                </button>

                <!-- 资料卡面板 -->
                <Transition name="fade">
                  <div
                    v-if="showProfileCard"
                    ref="profilePanelRef"
                    class="absolute left-8 top-0 ml-3 w-[280px] bg-white dark:bg-[#242424] rounded-lg shadow-xl ring-1 ring-black/5 dark:ring-white/10 overflow-hidden"
                  >
                    <div>
                      <!-- 基本信息 -->
                      <div class="p-5 flex items-start gap-4">
                        <div class="relative shrink-0">
                          <img :src="currentUser?.avatarUrl || '/avatar.webp'" class="w-16 h-16 rounded-lg object-cover" alt="avatar"/>
                        </div>
                        <div class="flex-1 min-w-0">
                          <div class="flex items-center gap-1.5">
                            <span class="font-medium text-gray-900 dark:text-gray-100 truncate">{{ currentUser?.nickname || currentUser?.username }}</span>
                            <UIcon name="i-weui-me-filled" class="w-4 h-4 text-[#576b95] shrink-0"/>
                          </div>
                          <p class="mt-1.5 text-xs text-gray-500 dark:text-gray-400 truncate">{{ currentUser?.slogan || '这个人很懒，什么都没留下' }}</p>
                          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400 truncate">地区：{{ currentUser?.location || '贵州 黔西南' }}</p>
                        </div>
                      </div>
                      <div class="mx-5 h-px bg-gray-100 dark:bg-white/10"></div>

                      <div class="pl-5 pr-4 py-4 flex items-center">
                        <span class="w-20 shrink-0 text-[15px] text-gray-800 dark:text-gray-200">动态</span>
                        <div class="w-[164px] flex items-center justify-between rounded-lg p-1 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors group" @click="goProfileSpace">
                          <div class="w-[140px] flex items-center gap-1">
                            <template v-if="profileMomentThumbs.length">
                              <img v-for="(src, i) in profileMomentThumbs" :key="i" :src="src" class="w-8 h-8 rounded object-cover shrink-0" alt=""/>
                            </template>
                            <span v-else class="px-1 text-sm text-gray-400 dark:text-gray-500">暂无动态</span>
                          </div>
                          <UIcon name="i-weui-arrow-outlined" class="w-3.5 h-3.5 text-gray-400 shrink-0 opacity-0 group-hover:opacity-100 transition-opacity"/>
                        </div>
                      </div>
                      <div class="mx-5 h-px bg-gray-100 dark:bg-white/10"></div>

                      <div class="pl-5 pr-4 py-4 flex items-start">
                        <span class="w-20 shrink-0 text-[15px] text-gray-800 dark:text-gray-200">相册</span>
                        <div class="relative w-[164px] flex flex-col rounded-lg p-1 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors group" @click="goProfileAlbum">
                          <p class="px-1 pt-0.5 text-[15px] text-gray-900 dark:text-gray-100">共 {{ profilePhotoCount }} 张照片</p>
                          <div v-if="profileAlbumThumbs.length" class="mt-1 w-[140px] flex items-center gap-1">
                            <img v-for="(src, i) in profileAlbumThumbs" :key="i" :src="src" class="w-8 h-8 rounded object-cover shrink-0" alt=""/>
                          </div>
                          <UIcon name="i-weui-arrow-outlined" class="absolute right-1 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-gray-400 shrink-0 opacity-0 group-hover:opacity-100 transition-opacity"/>
                        </div>
                      </div>
                      <div class="mx-5 h-px bg-gray-100 dark:bg-white/10"></div>

                      <!-- 发动态：仅登录用户可见 -->
                      <div v-if="global.userinfo.token" class="py-4 flex justify-center">
                        <button class="flex flex-col items-center gap-1 text-[#576b95] hover:opacity-80 transition-opacity" @click="goNewMemo">
                          <UIcon name="i-carbon-edit" class="w-5 h-5"/>
                          <span class="text-sm">发动态</span>
                        </button>
                      </div>
                    </div>
                  </div>
                </Transition>
              </div>

              <!-- 主导航 -->
              <nav class="flex flex-col gap-2 items-center flex-1 justify-start pt-2">
                <button
                  v-for="item in mainNav"
                  :key="item.label"
                  @click="item.onClick"
                  @mouseenter="onNavTip($event, item.label)"
                  @mouseleave="hideTip"
                  :class="[
                    'group relative w-10 h-10 flex items-center justify-center rounded-md transition-all duration-200',
                    item.active ? '' : 'hover:bg-black/5 dark:hover:bg-white/10'
                  ]"
                >
                  <UIcon
                    :name="item.icon"
                    :class="[
                      'w-6 h-6 transition-colors',
                      item.active ? 'text-[#07C160]' : 'text-gray-700 dark:text-gray-300'
                    ]"
                  />
                  <div
                    v-if="item.active"
                    class="absolute -right-0.5 top-1/2 -translate-y-1/2 w-1 h-1 bg-[#07C160] rounded-full"
                  ></div>
                </button>
              </nav>

              <!-- 分隔线 -->
              <div class="w-5 h-px bg-black/10 dark:bg-white/10 my-3"></div>

              <!-- 底部功能 -->
              <div class="flex flex-col gap-2 items-center pb-2">
                <button
                  v-for="item in bottomNav"
                  :key="item.label"
                  @click="item.onClick"
                  @mouseenter="onNavTip($event, item.label)"
                  @mouseleave="hideTip"
                  :class="[
                    'group relative w-10 h-10 flex items-center justify-center rounded-md transition-all duration-200',
                    item.active ? '' : 'hover:bg-black/5 dark:hover:bg-white/10'
                  ]"
                >
                  <UIcon
                    :name="item.icon"
                    :class="[
                      'w-6 h-6 transition-colors',
                      item.active ? 'text-[#07C160]' : 'text-gray-700 dark:text-gray-300'
                    ]"
                  />
                  <div
                    v-if="item.active"
                    class="absolute -right-0.5 top-1/2 -translate-y-1/2 w-1 h-1 bg-[#07C160] rounded-full"
                  ></div>
                </button>
              </div>
            </div>
          </aside>

          <!-- 中间栏：列表导航 -->
          <aside
            v-show="!focusMode"
            class="hidden md:block w-list flex-shrink-0 self-start sticky top-8 h-[calc(100vh-2rem)] bg-[#F2F2F2] dark:bg-[#232323] rounded-tl-lg relative z-30"
          >
            <div class="h-full flex flex-col">
              <!-- 顶部标题 -->
              <div class="flex items-center px-4 h-12 shrink-0">
                <h2 class="text-gray-900 dark:text-white leading-5">{{ pageTitle }}</h2>
              </div>

              <!-- 二级导航内容 -->
              <div class="flex-1 overflow-y-auto space-y-2">
                <!-- 后台管理 -->
                <template v-if="isAdminRoute">
                  <MenuItem
                    v-for="item in adminMenu"
                    :key="item.path"
                    :label="item.label"
                    :icon="item.icon"
                    :active="isActiveAdmin(item.path)"
                    @click="navigateTo(item.path)"
                  />
                  <MenuItem
                    label="返回前台"
                    icon="i-carbon-arrow-left"
                    @click="goHome"
                  />
                </template>

                <!-- 首页 -->
                <template v-else-if="isHome">
                  <MenuItem
                    label="所有动态"
                    icon="i-carbon-aperture"
                    :active="true"
                    @click="goHome"
                  />

                  <!-- 那年今日：与当前日期同月同日的历史动态 -->
                  <OnThisDay />
                </template>

                <!-- 发现页 -->
                <template v-else-if="isDiscover">
                  <MenuItem
                    v-for="tab in discoverTabs"
                    :key="tab.key"
                    :label="tab.label"
                    :icon="tab.icon"
                    :active="activeDiscoverTab === tab.key"
                    @click="activeDiscoverTab = tab.key"
                  />
                </template>

                <!-- 个人设置 -->
                <template v-else-if="isSettings">
                  <MenuItem
                    label="个人资料"
                    icon="i-weui-me-outlined"
                    :active="true"
                    @click="scrollToSection('settings-profile')"
                  />
                  <MenuItem
                    v-if="isAdmin"
                    label="后台管理"
                    icon="i-carbon-settings"
                    @click="navigateTo('/admin')"
                  />
                </template>

                <!-- 用户空间 -->
                <template v-else-if="isUserSpace">
                  <MenuItem
                    v-for="tab in userTabs"
                    :key="tab.key"
                    :label="tab.label"
                    :icon="tab.icon"
                    :active="activeUserTab === tab.key"
                    @click="switchUserTab(tab.key)"
                  />
                </template>

                <!-- 标签页 -->
                <template v-else-if="isTagPage">
                  <MenuItem
                    :label="String(route.params.tag)"
                    icon="i-carbon-tag"
                    :active="true"
                    @click="scrollToTop"
                  />
                  <MenuItem
                    v-if="tagPageUserId"
                    label="TA 的空间"
                    icon="i-weui-me-outlined"
                    @click="navigateTo(`/user/${tagPageUserId}`)"
                  />
                </template>

                <!-- 详情页 -->
                <template v-else-if="isDetail">
                  <MenuItem
                    label="查看评论"
                    icon="i-weui-comment-outlined"
                    @click="scrollToSection('comment-section')"
                  />
                  <MenuItem
                    label="返回"
                    icon="i-carbon-arrow-left"
                    @click="goBack(router)"
                  />
                </template>

                <!-- 发表/编辑 -->
                <template v-else-if="isCompose">
                  <MenuItem
                    :label="route.path === '/new' ? '添加内容' : '编辑内容'"
                    :icon="route.path === '/new' ? 'i-weui-add-outlined' : 'i-carbon-edit'"
                    :active="true"
                    @click="scrollToTop"
                  />
                  <MenuItem
                    label="返回"
                    icon="i-carbon-arrow-left"
                    @click="goBack(router)"
                  />
                </template>

                <!-- 独立页面 -->
                <template v-else-if="isSlugPage">
                  <MenuItem
                    :label="pageTitleState || '页面'"
                    icon="i-carbon-document"
                    :active="true"
                    @click="scrollToTop"
                  />
                  <MenuItem
                    v-if="pageCommentsEnabled"
                    label="查看留言"
                    icon="i-weui-comment-outlined"
                    @click="scrollToSection('guestbook-section')"
                  />
                  <MenuItem
                    label="返回上级"
                    icon="i-carbon-arrow-left"
                    @click="goBack(router)"
                  />
                </template>

                <!-- 默认 -->
                <template v-else>
                  <div class="px-2 py-2 text-sm text-gray-500 dark:text-gray-400">{{ pageTitle }}</div>
                </template>
              </div>
            </div>
          </aside>

          <!-- 右栏：管理态保持标准 596px 宽，管理页面自行适配；移动端底部悬浮胶囊可见时预留其高度 + iOS 安全区 -->
          <main
            class="flex-1 min-w-0 flex flex-col bg-white dark:bg-[#111111] relative"
            :class="mobileNavVisible ? 'pb-[calc(5rem+env(safe-area-inset-bottom))] md:pb-0' : ''"
          >
            <slot />
            <Footer />
          </main>
        </div>
      </div>
    </div>

    <!-- 专注模式右侧胶囊导航 -->
    <div
      v-show="focusMode"
      class="fixed right-4 top-1/2 -translate-y-1/2 z-50 hidden md:flex flex-col items-center py-3 px-2 rounded-full bg-white/90 dark:bg-[#242424]/90 backdrop-blur-md shadow-xl border border-gray-200/60 dark:border-white/10"
    >
      <button
        v-for="item in mainNav"
        :key="item.label"
        @click="item.onClick"
        @mouseenter="onNavTip($event, item.label, 'left')"
        @mouseleave="hideTip"
        :class="[
          'w-10 h-10 flex items-center justify-center rounded-full transition-colors',
          item.active ? 'bg-[#07C160]/10' : 'hover:bg-black/5 dark:hover:bg-white/10'
        ]"
      >
        <UIcon
          :name="item.icon"
          :class="[
            'w-5 h-5 transition-colors',
            item.active ? 'text-[#07C160]' : 'text-gray-600 dark:text-gray-300'
          ]"
        />
      </button>

      <div class="w-5 h-px bg-black/10 dark:bg-white/10 my-1.5"></div>

      <button
        v-for="item in bottomNav"
        :key="item.label"
        @click="item.onClick"
        @mouseenter="onNavTip($event, item.label, 'left')"
        @mouseleave="hideTip"
        class="w-10 h-10 flex items-center justify-center rounded-full hover:bg-black/5 dark:hover:bg-white/10 transition-colors"
      >
        <UIcon
          :name="item.icon"
          class="w-5 h-5 text-gray-600 dark:text-gray-300"
        />
      </button>
      <Transition name="fade">
        <button
          v-if="showBackToTop"
          @click="scrollToTop"
          @mouseenter="onNavTip($event, '返回顶部', 'left')"
          @mouseleave="hideTip"
          class="w-10 h-10 flex items-center justify-center rounded-full hover:bg-black/5 dark:hover:bg-white/10 transition-colors"
        >
          <UIcon name="i-lets-icons-expand-top-stop" class="w-5 h-5 text-gray-600 dark:text-gray-300" />
        </button>
      </Transition>
    </div>

    <MobileNav />

    <LoginReg v-model="loginReg" />
    <Search />

    <!-- 左栏图标 tooltip：fixed 定位，避免被中间栏遮挡 -->
    <Teleport to="body">
      <Transition name="fade">
        <div
          v-if="tooltip.show"
          class="fixed z-[100] px-2.5 py-1 rounded-md bg-gray-900/90 dark:bg-[#3A3A3A]/95 text-white text-xs whitespace-nowrap pointer-events-none"
          :style="tooltip.style"
        >
          {{ tooltip.text }}
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script lang="ts" setup>
import type { MemoVO, SysConfigVO, UserVO } from '~/types';
import { useGlobalState } from '~/store';
import { onClickOutside, useWindowScroll, useStorage } from '@vueuse/core';
import type { MaybeElementRef } from '@vueuse/core';
import { memoReloadEvent } from '~/event';

const loginReg = useState<boolean>('loginReg', () => false);
const currentUser = useState<UserVO>('userinfo', () => ({} as UserVO));
const sysConfig = useState<SysConfigVO>('sysConfig', () => ({} as SysConfigVO));

useMyFetch<UserVO>('/user/profile').then((res) => {
  if (res) currentUser.value = res;
});
useMyFetch<SysConfigVO>('/sysConfig/get').then((res) => {
  if (res) sysConfig.value = res;
});

const focusMode = useState<boolean>('focusMode', () => false);
const showFocusTip = ref(false);
let focusTipTimer: ReturnType<typeof setTimeout> | null = null;

provide('focusMode', focusMode);

watch(focusMode, (val) => {
  if (val) {
    showFocusTip.value = true;
    if (focusTipTimer) clearTimeout(focusTipTimer);
    focusTipTimer = setTimeout(() => {
      showFocusTip.value = false;
    }, 5000);
  } else {
    showFocusTip.value = false;
    if (focusTipTimer) clearTimeout(focusTipTimer);
  }
});

const onKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape' && focusMode.value) {
    focusMode.value = false;
  }
};

onMounted(() => {
  window.addEventListener('keydown', onKeydown);
});

onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown);
  if (focusTipTimer) clearTimeout(focusTipTimer);
});

const route = useRoute();

/* ===== 管理后台（/admin）集成 ===== */
// 注意：必须先于 useHead 声明，useHead 的 getter 会被同步求值，后置声明会触发 TDZ 错误
const isAdminRoute = computed(() => route.path.startsWith('/admin'));

const isActiveAdmin = (path: string) => {
  if (path === '/admin') return route.path === '/admin';
  return route.path.startsWith(path);
};

const adminCurrentLabel = computed(() => {
  return adminMenu.find((item) => isActiveAdmin(item.path))?.label || '后台管理';
});

useHead(() => ({
  title: isAdminRoute.value
    ? `${adminCurrentLabel.value} - ${sysConfig.value.title || '后台管理'}`
    : sysConfig.value.title || '',
  link: [
    {
      rel: 'shortcut icon',
      type: 'image/png',
      href: sysConfig.value.favicon || '/favicon.png',
    },
    {
      rel: 'apple-touch-icon-precomposed',
      href: sysConfig.value.favicon || '/favicon.png',
    },
    {
      rel: 'alternate',
      type: 'application/rss+xml',
      title: '我的 RSS 订阅',
      href: `/feed`,
    },
  ],
  style: [
    {
      innerHTML: sysConfig.value.css || '',
    },
  ],
  script: [
    {
      type: 'text/javascript',
      innerHTML: sysConfig.value.js || '',
    },
    ...(sysConfig.value.enableGoogleRecaptcha
      ? [
          {
            type: 'text/javascript',
            src: `https://recaptcha.net/recaptcha/api.js?render=${sysConfig.value.googleSiteKey}`,
          },
        ]
      : []),
  ],
}));

/* ===== 顶部标题栏 ===== */
const router = useRouter();
const { y: windowY } = useWindowScroll();

const showBackToTop = computed(() => windowY.value > 300);

const scrollToTop = () => {
  window.scrollTo({ top: 0, behavior: 'smooth' });
};

const toggleFocus = () => {
  focusMode.value = !focusMode.value;
};

const goHome = async () => {
  if (route.path === '/') {
    window.scrollTo({ top: 0, behavior: 'smooth' });
    memoReloadEvent.emit('refresh');
  } else {
    await navigateTo('/');
  }
};

/* ===== 左栏图标导航 ===== */
const global = useGlobalState();

// 权限守卫（迁移自 layouts/admin.vue）：非管理员访问后台时跳回首页
watch(isAdminRoute, (val) => {
  if (!val) return;
  if (!global.value.userinfo?.token || Number(global.value.userinfo?.id) !== 1) {
    navigateTo('/');
  }
}, { immediate: true });

const mode = useColorMode();

const openSearchDrawer = () => {
  const showSearchDrawer = useState<boolean>('showSearchDrawer');
  showSearchDrawer.value = true;
};

const goMe = () => {
  if (global.value.userinfo.token) {
    navigateTo('/user/settings');
  } else {
    loginReg.value = true;
  }
};

const toggleMode = () => {
  if (mode.preference === 'system') {
    mode.preference = 'dark';
  } else if (mode.preference === 'dark') {
    mode.preference = 'light';
  } else {
    mode.preference = 'system';
  }
};

const isActive = (path: string) => {
  if (path === '/') return route.path === '/';
  return route.path.startsWith(path);
};

/* ===== 管理后台交互 ===== */

const mainNav = computed(() => {
  return [
    { icon: 'i-carbon-aperture', label: '动态', active: isActive('/'), onClick: goHome },
    { icon: 'i-heroicons-magnifying-glass', label: '搜索', active: false, onClick: openSearchDrawer },
    { icon: isActive('/pages') ? 'i-weui-discover-filled' : 'i-weui-discover-outlined', label: '发现', active: isActive('/pages'), onClick: () => navigateTo('/pages') },
    { icon: isActive('/user/settings') ? 'i-weui-me-filled' : 'i-weui-me-outlined', label: '我的', active: isActive('/user/settings'), onClick: goMe },
  ];
});

const bottomNav = computed(() => [
  {
    icon: mode.preference === 'light' ? 'i-carbon-sun' : mode.preference === 'dark' ? 'i-carbon-moon' : 'i-weui-display-outlined',
    label: mode.preference === 'light' ? '深色' : mode.preference === 'dark' ? '浅色' : '自动',
    active: false,
    onClick: toggleMode,
  },
]);

/* 图标 tooltip（fixed 定位，根据按钮位置动态计算坐标） */
const tooltip = reactive<{
  show: boolean;
  text: string;
  style: Record<string, string>;
}>({
  show: false,
  text: '',
  style: {},
});

const showTip = (e: MouseEvent, text: string, position: 'left' | 'right' = 'right') => {
  const rect = (e.currentTarget as HTMLElement)?.getBoundingClientRect();
  if (!rect) return;
  tooltip.text = text;
  if (position === 'left') {
    tooltip.style = {
      right: `${window.innerWidth - rect.left + 8}px`,
      left: 'auto',
      top: `${rect.top + rect.height / 2 - 12}px`,
    };
  } else {
    tooltip.style = {
      left: `${rect.right + 8}px`,
      right: 'auto',
      top: `${rect.top + rect.height / 2 - 12}px`,
    };
  }
  tooltip.show = true;
};

const onNavTip = (e: MouseEvent, label: string, position: 'left' | 'right' = 'right') => showTip(e, label, position);
const showAvatarTip = (e: MouseEvent) => showTip(e, '个人名片');
const hideTip = () => {
  tooltip.show = false;
};

/* ===== 左栏头像资料卡（微信风，相对头像 absolute 定位） ===== */
const profileCardRef = ref<HTMLElement | null>(null);
const profilePanelRef = ref<HTMLElement | null>(null);
const showProfileCard = ref(false);
const cardLoaded = ref(false);
const cardMemos = ref<MemoVO[]>([]);

const toggleProfileCard = () => {
  showProfileCard.value = !showProfileCard.value;
  if (showProfileCard.value && !cardLoaded.value) loadProfileCardData();
};

const loadProfileCardData = async () => {
  const uid = currentUser.value?.id;
  if (!uid) return;
  cardLoaded.value = true;
  try {
    // 拉最近 50 条，保证 4 个图位能凑满（窗口太小会只取到少量图片）
    const res = await useMyFetch<{ list: MemoVO[] }>('/memo/list', { page: 1, size: 50, userId: uid });
    cardMemos.value = res?.list || [];
  } catch {
    cardMemos.value = [];
  }
};

// 动态缩略图：每条动态取第一张图
const profileMomentThumbs = computed(() =>
  cardMemos.value
    .map(m => m.imgConfigs?.[0]?.thumbUrl || m.imgConfigs?.[0]?.url || '')
    .filter(Boolean)
    .slice(0, 4)
);

// 相册：所有动态图片平铺总数 + 前 4 张缩略
const profileAlbumThumbs = computed(() =>
  cardMemos.value
    .flatMap(m => (m.imgs ? m.imgs.split(',') : []))
    .filter(Boolean)
    .slice(0, 4)
);

const profilePhotoCount = computed(() =>
  cardMemos.value.reduce((n, m) => n + (m.imgs ? m.imgs.split(',').filter(Boolean).length : 0), 0)
);

const closeProfileCard = () => {
  showProfileCard.value = false;
};

const goProfileSpace = () => {
  closeProfileCard();
  if (currentUser.value?.id) navigateTo(`/user/${currentUser.value.id}`);
};

const goProfileAlbum = () => {
  closeProfileCard();
  if (currentUser.value?.id) navigateTo(`/user/${currentUser.value.id}?tab=album`);
};

const goNewMemo = () => {
  closeProfileCard();
  if (global.value.userinfo.token) {
    navigateTo('/new');
  } else {
    loginReg.value = true;
  }
};

// 点击面板外关闭（点击头像本身由 toggle 处理，避免重复触发）
onClickOutside(profilePanelRef as MaybeElementRef, (event) => {
  const target = event.target as Node | null;
  if (target && profileCardRef.value?.contains(target)) return;
  showProfileCard.value = false;
});

/* ===== 中间栏列表导航 ===== */
const pageCommentsEnabled = useState<boolean>('pageCommentsEnabled', () => false);
const pageTitleState = useState<string>('pageTitle', () => '');
const tagPageUserId = useState<number>('tagPageUserId', () => 0);
const activeDiscoverTab = useStorage<'pages' | 'projects' | 'friends'>('discover-tab', 'pages');


const isHome = computed(() => route.path === '/');
const isDiscover = computed(() => route.path === '/pages');
const isSettings = computed(() => route.path === '/user/settings');
const isUserSpace = computed(() => route.path.startsWith('/user/') && !isSettings.value);
const isDetail = computed(() => route.path.startsWith('/memo/'));
const isTagPage = computed(() => route.path.startsWith('/tags/'));
const isSlugPage = computed(() => {
  return /^\/[^/]+$/.test(route.path) && !['/', '/pages', '/new'].includes(route.path);
});
const isCompose = computed(() => route.path === '/new' || route.path.startsWith('/edit/'));

// 与 MobileNav 的 hiddenPaths 保持一致（新增隐藏路由需同步两处）
const mobileNavVisible = computed(() => !['/new', '/edit', '/memo', '/admin'].some(p => route.path.startsWith(p)));

const pageTitle = computed(() => {
  if (isAdminRoute.value) return '后台管理';
  if (isHome.value) return '首页';
  if (isDiscover.value) return '发现';
  if (isSettings.value) return '设置';
  if (isUserSpace.value) return '归档';
  if (isDetail.value) return '详情';
  if (route.path === '/new') return '发表';
  if (route.path.startsWith('/edit/')) return '编辑';
  if (route.path.startsWith('/tags/')) return '标签';
  return '页面';
});

const isAdmin = computed(() => {
  const id = Number(currentUser.value?.id || 0);
  return id === 1;
});

const discoverTabs = [
  { key: 'pages' as const, label: '页面', icon: 'i-heroicons-document-text' },
  { key: 'projects' as const, label: '项目', icon: 'i-heroicons-rocket-launch' },
  { key: 'friends' as const, label: '友链', icon: 'i-heroicons-users' },
];

const userTabs = [
  { key: 'memos', label: '动态', icon: 'i-weui-text-outlined' },
  { key: 'album', label: '相册', icon: 'i-weui-album-outlined' },
];

const activeUserTab = computed(() => {
  return String(route.query.tab) === 'album' ? 'album' : 'memos';
});

const switchUserTab = (key: string) => {
  navigateTo({ path: route.path, query: { ...route.query, tab: key } });
};

// 吸顶预留偏移：PC 三栏顶栏 32px + 详情页吸顶头（p-4）约 48px；移动/专注模式吸顶头贴顶
const SECTION_SCROLL_OFFSET = 80;

const scrollToSection = (id: string) => {
  const el = document.getElementById(id);
  if (el) {
    const top = el.getBoundingClientRect().top + window.scrollY - SECTION_SCROLL_OFFSET;
    window.scrollTo({ top, behavior: 'smooth' });
  }
};
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>

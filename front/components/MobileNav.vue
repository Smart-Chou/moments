<template>
  <div
    v-if="showNav"
    class="md:hidden fixed bottom-[calc(0.75rem+env(safe-area-inset-bottom))] left-1/2 -translate-x-1/2 z-50 flex items-center gap-3 px-4 py-2 rounded-full bg-white/90 dark:bg-[#242424]/90 backdrop-blur-md shadow-xl transition-all duration-300"
  >
    <button
      type="button"
      class="flex flex-col items-center gap-1 min-w-[44px] active:scale-95 transition-transform"
      @click="handleHomeClick"
    >
      <UIcon
        :name="$route.path === '/' ? 'i-weui-home-filled' : 'i-weui-home-outlined'"
        class="w-6 h-6 transition-colors"
        :class="$route.path === '/' ? 'text-[#07C160]' : 'text-gray-500 dark:text-gray-400'"
      />
      <span class="text-[10px] leading-none" :class="$route.path === '/' ? 'text-[#07C160] font-medium' : 'text-gray-500 dark:text-gray-400'">首页</span>
    </button>

    <button
      type="button"
      class="flex flex-col items-center gap-1 min-w-[44px] active:scale-95 transition-transform"
      @click="openSearchDrawer"
    >
      <UIcon name="i-heroicons-magnifying-glass" class="w-6 h-6 text-gray-500 dark:text-gray-400" />
      <span class="text-[10px] leading-none text-gray-500 dark:text-gray-400">搜索</span>
    </button>

    <button
      type="button"
      class="flex flex-col items-center gap-1 min-w-[44px] active:scale-95 transition-transform"
      @click="navigate('/pages')"
    >
      <UIcon
        :name="$route.path === '/pages' ? 'i-weui-discover-filled' : 'i-weui-discover-outlined'"
        class="w-6 h-6 transition-colors"
        :class="$route.path === '/pages' ? 'text-[#07C160]' : 'text-gray-500 dark:text-gray-400'"
      />
      <span class="text-[10px] leading-none" :class="$route.path === '/pages' ? 'text-[#07C160] font-medium' : 'text-gray-500 dark:text-gray-400'">发现</span>
    </button>

    <button
      type="button"
      class="flex flex-col items-center gap-1 min-w-[44px] active:scale-95 transition-transform"
      @click="handleMeClick"
    >
      <UIcon
        :name="$route.path === '/user/settings' ? 'i-weui-me-filled' : 'i-weui-me-outlined'"
        class="w-6 h-6 transition-colors"
        :class="$route.path === '/user/settings' ? 'text-[#07C160]' : 'text-gray-500 dark:text-gray-400'"
      />
      <span class="text-[10px] leading-none" :class="$route.path === '/user/settings' ? 'text-[#07C160] font-medium' : 'text-gray-500 dark:text-gray-400'">我的</span>
    </button>

    <div class="w-px h-6 bg-black/10 dark:bg-white/10 mx-0.5"></div>

    <button
      type="button"
      class="flex flex-col items-center gap-1 min-w-[44px] active:scale-95 transition-transform"
      :title="`切换到${themeLabel}模式`"
      @click="toggleMode"
    >
      <UIcon :name="themeIcon" class="w-6 h-6 text-gray-500 dark:text-gray-400" />
      <span class="text-[10px] leading-none text-gray-500 dark:text-gray-400">{{ themeLabel }}</span>
    </button>
  </div>
</template>

<script setup lang="ts">
import { useGlobalState } from "~/store";

const global = useGlobalState();
const loginReg = useState<boolean>('loginReg');
const route = useRoute();

// 与桌面端一致的三态主题切换：跟随系统 → 深色 → 浅色
const mode = useColorMode();
const themeIcon = computed(() =>
  mode.preference === 'light' ? 'i-carbon-sun' :
  mode.preference === 'dark' ? 'i-carbon-moon' : 'i-weui-display-outlined'
);
const themeLabel = computed(() =>
  mode.preference === 'light' ? '深色' :
  mode.preference === 'dark' ? '浅色' : '自动'
);
const toggleMode = () => {
  if (mode.preference === 'system') {
    mode.preference = 'dark';
  } else if (mode.preference === 'dark') {
    mode.preference = 'light';
  } else {
    mode.preference = 'system';
  }
};

const handleMeClick = () => {
  if (global.value.userinfo.token) {
    navigateTo('/user/settings');
  } else {
    loginReg.value = true;
  }
};

const showNav = computed(() => {
  const hiddenPaths = ['/new', '/edit', '/memo', '/admin'];
  return !hiddenPaths.some(p => route.path.startsWith(p));
});

const navigate = async (url: string) => {
  await navigateTo(url);
};

const handleHomeClick = async () => {
  const route = useRoute();
  if (route.path === '/') {
    window.scrollTo({ top: 0, behavior: 'smooth' });
    const { memoReloadEvent } = await import('~/event');
    memoReloadEvent.emit('refresh');
  } else {
    await navigateTo('/');
  }
};

const openSearchDrawer = async () => {
  const showSearchDrawer = useState<boolean>('showSearchDrawer');
  showSearchDrawer.value = true;
};
</script>

<style scoped></style>

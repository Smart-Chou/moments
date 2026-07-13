<template>
  <div class="relative">
    <div class="hidden md:flex justify-center items-start min-h-screen">
      <div
        class="w-[567px] mx-auto h-full shadow-2xl dark:bg-neutral-900"
      >
        <slot />
        <Footer />
      </div>
      
      <aside
        v-if="!sysConfig?.enableHorizontalNav && !isMemoDetail"
        class="hidden md:flex fixed right-3 top-1/2 -translate-y-1/2 flex-col items-center gap-1.5 py-3 px-1.5 rounded-full bg-white/80 dark:bg-neutral-800/90 backdrop-blur-xl border border-gray-200/60 dark:border-gray-700/60 shadow-xl shadow-gray-300/20 dark:shadow-black/30 transition-all duration-500 hover:shadow-2xl hover:shadow-gray-300/30 dark:hover:shadow-black/40 z-30"
      >
        <nav class="flex flex-col gap-1">
          <button
            @click="handleHomeClick"
            :class="[
              'group relative w-9 h-9 flex items-center justify-center rounded-full transition-all duration-300',
              isActive('/') ? 'bg-[#07C160]/10 dark:bg-[#07C160]/20' : 'hover:bg-gray-100 dark:hover:bg-gray-700/50'
            ]"
          >
            <UIcon
              :name="isActive('/') ? 'i-weui-home-filled' : 'i-weui-home-outlined'"
              :class="[
                'w-5 h-5 transition-all duration-300',
                isActive('/') ? 'text-[#07C160] dark:text-[#07C160] scale-110' : 'text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white'
              ]"
            />
            <div
              v-if="isActive('/')"
              class="absolute -right-0.5 top-1/2 -translate-y-1/2 bg-[#07C160] rounded-full"
            ></div>
            <div class="absolute right-full mr-2.5 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              动态
            </div>
          </button>
          
          <button
            @click="openSearchDrawer"
            class="group relative w-9 h-9 flex items-center justify-center rounded-full hover:bg-gray-100 dark:hover:bg-gray-700/50 transition-all duration-300"
          >
            <UIcon
              name="i-heroicons-magnifying-glass"
              class="w-5 h-5 text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white transition-all duration-300"
            />
            <div class="absolute right-full mr-2.5 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              搜索
            </div>
          </button>

          <NuxtLink
            to="/pages"
            :class="[
              'group relative w-9 h-9 flex items-center justify-center rounded-full transition-all duration-300 block',
              isActive('/pages') ? 'bg-[#07C160]/10 dark:bg-[#07C160]/20' : 'hover:bg-gray-100 dark:hover:bg-gray-700/50'
            ]"
          >
            <UIcon
              :name="isActive('/pages') ? 'i-weui-discover-filled' : 'i-weui-discover-outlined'"
              :class="[
                'w-5 h-5 transition-all duration-300',
                isActive('/pages') ? 'text-[#07C160] dark:text-[#07C160] scale-110' : 'text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white'
              ]"
            />
            <div
              v-if="isActive('/pages')"
              class="absolute -right-0.5 top-1/2 -translate-y-1/2 bg-[#07C160] rounded-full"
            ></div>
            <div class="absolute right-full mr-2.5 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              发现
            </div>
          </NuxtLink>

          <button
            @click="handleMeClick"
            :class="[
              'group relative w-9 h-9 flex items-center justify-center rounded-full transition-all duration-300',
              isActive('/user/settings') ? 'bg-[#07C160]/10 dark:bg-[#07C160]/20' : 'hover:bg-gray-100 dark:hover:bg-gray-700/50'
            ]"
          >
            <UIcon
              :name="isActive('/user/settings') ? 'i-weui-me-filled' : 'i-weui-me-outlined'"
              :class="[
                'w-5 h-5 transition-all duration-300',
                isActive('/user/settings') ? 'text-[#07C160] dark:text-[#07C160] scale-110' : 'text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white'
              ]"
            />
            <div
              v-if="isActive('/user/settings')"
              class="absolute -right-0.5 top-1/2 -translate-y-1/2 bg-[#07C160] rounded-full"
            ></div>
            <div class="absolute right-full mr-2.5 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              我的
            </div>
          </button>
        </nav>

        <div class="w-5 h-px bg-gradient-to-r from-transparent via-gray-300 dark:via-gray-600 to-transparent my-0.5"></div>

        <div class="flex flex-col gap-1">
          <button
            @click="toggleMode"
            class="group relative w-9 h-9 flex items-center justify-center rounded-full hover:bg-gray-100 dark:hover:bg-gray-700/50 transition-all duration-300"
          >
            <UIcon
              v-if="mode.preference === 'light'"
              name="i-carbon-sun"
              class="w-5 h-5 text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white transition-all duration-300"
            />
            <UIcon
              v-else-if="mode.preference === 'dark'"
              name="i-carbon-moon"
              class="w-5 h-5 text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white transition-all duration-300"
            />
            <UIcon
              v-else
              name="i-weui-display-outlined"
              class="w-5 h-5 text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white transition-all duration-300"
            />
            <div class="absolute right-full mr-2.5 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              {{ modeText }}
            </div>
          </button>

          <button
            v-if="showBackToTop"
            @click="scrollToTop"
            class="group relative w-9 h-9 flex items-center justify-center rounded-full hover:bg-gray-100 dark:hover:bg-gray-700/50 transition-all duration-300"
          >
            <UIcon
              name="i-lets-icons-expand-top-stop"
              class="w-5 h-5 text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white transition-all duration-300"
            />
            <div class="absolute right-full mr-2.5 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              返回顶部
            </div>
          </button>
        </div>
      </aside>

      <aside
        v-if="sysConfig?.enableHorizontalNav && !isMemoDetail"
        class="hidden md:flex fixed bottom-6 left-1/2 -translate-x-1/2 flex-row items-center gap-1.5 py-2 px-3 rounded-full bg-white/80 dark:bg-neutral-800/90 backdrop-blur-xl border border-gray-200/60 dark:border-gray-700/60 shadow-xl shadow-gray-300/20 dark:shadow-black/30 transition-all duration-500 hover:shadow-2xl hover:shadow-gray-300/30 dark:hover:shadow-black/40 z-30"
      >
        <nav class="flex flex-row gap-1">
          <button
            @click="handleHomeClick"
            :class="[
              'group relative w-9 h-9 flex items-center justify-center rounded-full transition-all duration-300',
              isActive('/') ? 'bg-[#07C160]/10 dark:bg-[#07C160]/20' : 'hover:bg-gray-100 dark:hover:bg-gray-700/50'
            ]"
          >
            <UIcon
              :name="isActive('/') ? 'i-weui-home-filled' : 'i-weui-home-outlined'"
              :class="[
                'w-5 h-5 transition-all duration-300',
                isActive('/') ? 'text-[#07C160] dark:text-[#07C160] scale-110' : 'text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white'
              ]"
            />
            <div
              v-if="isActive('/')"
              class="absolute -top-0.5 left-1/2 -translate-x-1/2 bg-[#07C160] rounded-full"
            ></div>
            <div class="absolute bottom-full mb-2 left-1/2 -translate-x-1/2 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              动态
            </div>
          </button>
          
          <button
            @click="openSearchDrawer"
            class="group relative w-9 h-9 flex items-center justify-center rounded-full hover:bg-gray-100 dark:hover:bg-gray-700/50 transition-all duration-300"
          >
            <UIcon
              name="i-heroicons-magnifying-glass"
              class="w-5 h-5 text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white transition-all duration-300"
            />
            <div class="absolute bottom-full mb-2 left-1/2 -translate-x-1/2 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              搜索
            </div>
          </button>

          <NuxtLink
            to="/pages"
            :class="[
              'group relative w-9 h-9 flex items-center justify-center rounded-full transition-all duration-300 block',
              isActive('/pages') ? 'bg-[#07C160]/10 dark:bg-[#07C160]/20' : 'hover:bg-gray-100 dark:hover:bg-gray-700/50'
            ]"
          >
            <UIcon
              :name="isActive('/pages') ? 'i-weui-discover-filled' : 'i-weui-discover-outlined'"
              :class="[
                'w-5 h-5 transition-all duration-300',
                isActive('/pages') ? 'text-[#07C160] dark:text-[#07C160] scale-110' : 'text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white'
              ]"
            />
            <div
              v-if="isActive('/pages')"
              class="absolute -top-0.5 left-1/2 -translate-x-1/2 bg-[#07C160] rounded-full"
            ></div>
            <div class="absolute bottom-full mb-2 left-1/2 -translate-x-1/2 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              发现
            </div>
          </NuxtLink>

          <button
            @click="handleMeClick"
            :class="[
              'group relative w-9 h-9 flex items-center justify-center rounded-full transition-all duration-300',
              isActive('/user/settings') ? 'bg-[#07C160]/10 dark:bg-[#07C160]/20' : 'hover:bg-gray-100 dark:hover:bg-gray-700/50'
            ]"
          >
            <UIcon
              :name="isActive('/user/settings') ? 'i-weui-me-filled' : 'i-weui-me-outlined'"
              :class="[
                'w-5 h-5 transition-all duration-300',
                isActive('/user/settings') ? 'text-[#07C160] dark:text-[#07C160] scale-110' : 'text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white'
              ]"
            />
            <div
              v-if="isActive('/user/settings')"
              class="absolute -top-0.5 left-1/2 -translate-x-1/2 bg-[#07C160] rounded-full"
            ></div>
            <div class="absolute bottom-full mb-2 left-1/2 -translate-x-1/2 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              我的
            </div>
          </button>
        </nav>

        <div class="w-px h-5 bg-gradient-to-b from-transparent via-gray-300 dark:via-gray-600 to-transparent mx-0.5"></div>

        <div class="flex flex-row gap-1">
          <button
            @click="toggleMode"
            class="group relative w-9 h-9 flex items-center justify-center rounded-full hover:bg-gray-100 dark:hover:bg-gray-700/50 transition-all duration-300"
          >
            <UIcon
              v-if="mode.preference === 'light'"
              name="i-carbon-sun"
              class="w-5 h-5 text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white transition-all duration-300"
            />
            <UIcon
              v-else-if="mode.preference === 'dark'"
              name="i-carbon-moon"
              class="w-5 h-5 text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white transition-all duration-300"
            />
            <UIcon
              v-else
              name="i-weui-display-outlined"
              class="w-5 h-5 text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white transition-all duration-300"
            />
            <div class="absolute bottom-full mb-2 left-1/2 -translate-x-1/2 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              {{ modeText }}
            </div>
          </button>

          <button
            v-if="showBackToTop"
            @click="scrollToTop"
            class="group relative w-9 h-9 flex items-center justify-center rounded-full hover:bg-gray-100 dark:hover:bg-gray-700/50 transition-all duration-300"
          >
            <UIcon
              name="i-lets-icons-expand-top-stop"
              class="w-5 h-5 text-gray-600 dark:text-gray-400 group-hover:text-gray-900 dark:group-hover:text-white transition-all duration-300"
            />
            <div class="absolute bottom-full mb-2 left-1/2 -translate-x-1/2 px-2 py-1 rounded-full bg-gray-900/90 dark:bg-gray-700/90 text-white text-xs whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none">
              返回顶部
            </div>
          </button>
        </div>
      </aside>
    </div>

    <div class="md:hidden">
      <div
        class="w-full mx-auto h-full shadow-2xl dark:bg-neutral-900"
      >
        <slot />
        <Footer />
      </div>

      <MobileNav />
      <LoginReg v-model="loginReg" />
      <Search />
    </div>
  </div>
</template>

<script lang="ts" setup>
import type { SysConfigVO, UserVO } from "~/types";
import { useGlobalState } from "~/store";
import { useWindowScroll } from "@vueuse/core";
import { memoReloadEvent } from "~/event";

const global = useGlobalState();
const loginReg = useState<boolean>("loginReg", () => false);
const currentUser = useState<UserVO>("userinfo", () => ({} as UserVO));
const sysConfig = useState<SysConfigVO>("sysConfig", () => ({} as SysConfigVO));

useMyFetch<UserVO>("/user/profile").then((res) => {
  if (res) currentUser.value = res;
});
useMyFetch<SysConfigVO>("/sysConfig/get").then((res) => {
  if (res) sysConfig.value = res;
});
const { y } = useWindowScroll();
const mode = useColorMode();
const route = useRoute();

const showBackToTop = computed(() => y.value > 300);
const isMemoDetail = computed(() => route.path.startsWith('/memo/'));

const scrollToTop = () => {
  window.scrollTo({ top: 0, behavior: 'smooth' });
};

const isActive = (path: string) => {
  if (path === '/') {
    return route.path === '/';
  }
  return route.path.startsWith(path);
};

const modeText = computed(() => {
  if (mode.preference === 'light') {
    return '深色';
  } else if (mode.preference === 'dark') {
    return '浅色';
  } else {
    return '自动';
  }
});

const toggleMode = () => {
  if (mode.preference === "system") {
    mode.preference = "dark";
  } else if (mode.preference === "dark") {
    mode.preference = "light";
  } else {
    mode.preference = "system";
  }
};

const handleHomeClick = async () => {
  if (route.path === '/') {
    window.scrollTo({ top: 0, behavior: 'smooth' });
    memoReloadEvent.emit('refresh');
  } else {
    await navigateTo('/');
  }
};

const handleMeClick = () => {
  if (global.value.userinfo.token) {
    navigateTo('/user/settings');
  } else {
    loginReg.value = true;
  }
};

const openSearchDrawer = () => {
  const showSearchDrawer = useState<boolean>('showSearchDrawer');
  showSearchDrawer.value = true;
};

useHead(() => ({
  title: sysConfig.value.title || "",
  link: [
    {
      rel: "shortcut icon",
      type: "image/png",
      href: sysConfig.value.favicon || "/favicon.png",
    },
    {
      rel: "apple-touch-icon-precomposed",
      href: sysConfig.value.favicon || "/favicon.png",
    },
    {
      rel: "alternate",
      type: "application/rss+xml",
      title: "我的 RSS 订阅",
      href: `/feed`,
    },
  ],
  style: [
    {
      innerHTML: sysConfig.value.css || "",
    },
  ],
  script: [
    {
      type: "text/javascript",
      innerHTML: sysConfig.value.js || "",
    },
    ...(sysConfig.value.enableGoogleRecaptcha
      ? [
          {
            type: "text/javascript",
            src: `https://recaptcha.net/recaptcha/api.js?render=${sysConfig.value.googleSiteKey}`,
          },
        ]
      : []),
  ],
}));
</script>

<style scoped>
/* Smooth tooltip animation */
@keyframes tooltipFadeIn {
  from {
    opacity: 0;
    transform: translateX(4px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}

.group:hover .absolute.right-full {
  animation: tooltipFadeIn 0.2s ease-out;
}
</style>

<template>
  <div
    v-if="$route.path !== '/new' && $route.path.indexOf('/edit/') < 0"
    :class="{ 'mb-14': $route.path.indexOf('/memo/') < 0 }"
    class="header relative"
  >
    <div
      v-if="$route.path !== '/'"
      :class="{ 
        'bg-[#F5F5F5] dark:bg-[#202020] backdrop-blur-md text-[#202020] dark:text-[#F5F5F5]': y > 100, 
        'text-[#F5F5F5]': y <= 100,
        'sm:mt-14': y > 100 && showNav,
        'mt-0': true
      }"
      class="flex fixed justify-between items-center p-4 w-full md:w-[567px] top-0 z-10 transition-all duration-300"
    >
      <NuxtLink class="flex items-center" title="返回">
        <UIcon
          @click="goBack"
          name="i-carbon-chevron-left"
          class="w-5 h-5 cursor-pointer mr-4"
        />
        <span v-if="$route.path === '/sys/settings'">系统设置</span>
        <span v-else-if="$route.path === '/user/manage'">用户管理</span>
        <span v-else-if="$route.path === '/user/settings'">个人资料</span>
        <span v-else-if="$route.path.indexOf('/tags/') >= 0">
          {{ route.params.tag || "话题专栏" }}
        </span>
        <span v-else-if="$route.path === '/friend'">友情链接</span>
        <span v-else-if="$route.path === '/discover'">发现</span>
        <span v-else>{{ props.user.nickname }} 的空间</span>
      </NuxtLink>

      <span
        v-if="$route.path === '/sys/settings' && props.showCleanCache"
        class="flex"
        title="清理缓存"
        @click="emit('clean-cache')"
      >
        <UIcon name="i-weui-refresh-filled" class="w-5 h-5 cursor-pointer" />
      </span>

      <NuxtLink
        v-else-if="$route.path === '/user/settings' && global.userinfo.token"
        class="flex"
        title="登出"
        @click="logout"
      >
        <UIcon name="i-carbon-logout" class="w-5 h-5 cursor-pointer" />
      </NuxtLink>

      <span
        v-else-if="$route.path === '/friend' && global.userinfo.id === 1"
        class="flex"
      >
        <UIcon
          name="i-weui-add-friends-outlined"
          class="w-6 h-6 cursor-pointer"
          @click="$emit('add-friend')"
        />
      </span>
    </div>
    <div
      v-if="$route.path === '/' && global.userinfo.token"
      :class="{ 
        'bg-[#F9F9F9]/95 dark:bg-[#202020]/95 backdrop-blur-md z-10': y > 100, 
        'text-[#F5F5F5]': y <= 100
      }"
      class="flex md:justify-end justify-between items-center px-4 py-3 w-full md:w-[567px] md:absolute fixed top-0 transition-all duration-300"
      title="发表"
    >
      <div class="flex-1 flex justify-center md:hidden">
        <h1 v-show="y > 100">{{ props.user.nickname }}</h1>
      </div>
      <UIcon 
        :name="y > 100 ? 'i-weui-camera-outlined' : 'i-weui-camera-filled'" 
        class="w-5 h-5 cursor-pointer" 
        @click="openMemoDrawer"
      />
    </div>

    <!-- PC端顶部导航 -->
    <div 
      v-if="showNav"
      class="hidden sm:flex fixed top-0 left-0 right-0 bg-white dark:bg-[#202020] backdrop-blur-md z-30 transition-all duration-300"
      :class="{ 'translate-y-0': y > 100, '-translate-y-full': y <= 100 }"
    >
      <div class="max-w-6xl mx-auto w-full flex items-center justify-between px-6 py-3">
        <div class="flex items-center space-x-4">
          <NuxtLink to="/" class="flex items-center space-x-2 group">
            <img
              :src="props.user.avatarUrl"
              class="avatar w-10 h-10 rounded-lg"
            />
            <span class="text-xl font-bold text-gray-800 dark:text-white">{{ props.user.nickname }}</span>
          </NuxtLink>
        </div>

        <div class="hidden md:flex items-center space-x-1">
          <div
            class="relative px-4 py-2 rounded-lg cursor-pointer transition-all duration-200"
            :class="{ 'bg-[#07C160]/10 dark:bg-[#07C160]/20 text-[#07C600]': $route.path === '/' }"
            @click="handleHomeClick"
          >
            <div class="flex items-center space-x-2">
              <UIcon name="i-carbon-activity" class="w-5 h-5" />
              <span class="font-medium">动态</span>
            </div>
          </div>

          <NuxtLink
            to="/discover"
            class="relative px-4 py-2 rounded-lg transition-all duration-200"
            :class="{ 'bg-[#07C160]/10 dark:bg-[#07C160]/20 text-[#07C600]': $route.path === '/discover' }"
          >
            <div class="flex items-center space-x-2">
              <UIcon :name="$route.path === '/discover' ? 'i-weui-discover-filled' : 'i-weui-discover-outlined'" class="w-5 h-5" />
              <span class="font-medium">发现</span>
            </div>
          </NuxtLink>

          <NuxtLink
            v-if="global.userinfo.token"
            to="/user/settings"
            class="relative px-4 py-2 rounded-lg transition-all duration-200"
            :class="{ 'bg-[#07C160]/10 dark:bg-[#07C160]/20 text-[#07C600]': $route.path === '/user/settings' }"
          >
            <div class="flex items-center space-x-2">
              <UIcon :name="$route.path === '/user/settings' ? 'i-weui-me-filled' : 'i-weui-me-outlined'" class="w-5 h-5" />
              <span class="font-medium">我的</span>
            </div>
          </NuxtLink>
          <div
            v-else
            @click="handleUserClick"
            class="relative px-4 py-2 rounded-lg cursor-pointer transition-all duration-200"
          >
            <div class="flex items-center space-x-2">
              <UIcon :name="$route.path === '/user/settings' ? 'i-weui-me-filled' : 'i-weui-me-outlined'" class="w-5 h-5" />
              <span class="font-medium">我</span>
            </div>
          </div>
        </div>

        <!-- 操作区域 -->
        <div class="flex items-center space-x-3">
          <UIcon @click="openSearchDrawer" name="i-heroicons-magnifying-glass" class="w-5 h-5 cursor-pointer" />
        </div>
      </div>
    </div>
    <img class="header-img w-full" :src="props.user.coverUrl" alt="" />
    <div class="absolute right-2 bottom-[-40px]">
        <div class="userinfo flex flex-col">
          <div class="flex flex-row items-center gap-4 justify-end">
            <NuxtLink :to="$route.path === '/' ? `/user/${props.user.id}` : '/'" class="username text-lg font-bold text-white hover:text-primary-200 transition-colors">
              {{ props.user.nickname }}
            </NuxtLink>
            <img
              :src="props.user.avatarUrl"
              class="avatar w-[70px] h-[70px] rounded-xl"
            />
          </div>
          <div class="slogon text-gray truncate w-full text-end text-xs mt-2">
            {{ props.user.slogan }}
          </div>
        </div>
      </div>
    <MessageBox v-if="$route.path === '/' && global.userinfo.token" />
    <LoginReg v-model="loginReg" />

    <!-- 发表动态抽屉 -->
    <USlideover
      v-model="showMemoDrawer"
      :ui="{
        width: 'sm:max-w-md md:max-w-lg lg:max-w-xl w-screen',
        overlay: {
          base: 'fixed inset-0 bg-gray-900/50 backdrop-blur-sm',
        },
        background: 'bg-white dark:bg-gray-900',
        ring: '',
        rounded: '',
        shadow: 'shadow-xl',
        padding: 'p-0',
        margin: '',
        height: 'h-screen',
      }"
    >
      <div class="h-[calc(100vh-12px)] overflow-y-auto">
        <MemoEdit :inDrawer="true" @success="handleMemoSuccess" @close="closeMemoDrawer" />
      </div>
    </USlideover>

    <Search />
  </div>
</template>
<script setup lang="ts">
import type { UserVO } from "~/types";
import { useGlobalState } from "~/store";
import { memoReloadEvent } from "~/event";
import MemoEdit from "~/components/MemoEdit.vue";
import Search from "~/components/Search.vue";

const global = useGlobalState();
const route = useRoute();
const router = useRouter();

const props = defineProps<{
  user: UserVO;
  showCleanCache?: boolean;
}>();
const emit = defineEmits(["add-friend", "clean-cache"]);
const { y } = useWindowScroll();
const loginReg = useState<boolean>("loginReg", () => false);

const showMemoDrawer = ref(false);

const handleUserClick = async () => {
  if (global.value.userinfo.token) {
    await navigateTo("/user/settings");
  } else {
    loginReg.value = true;
  }
};

// 添加计算属性判断是否显示导航栏
const showNav = computed(() => {
  return ['/', '/discover', '/user/settings'].includes(route.path);
});

const handleHomeClick = async () => {
  if (route.path === '/') {
    // 如果当前在主页，触发内容刷新事件
    memoReloadEvent.emit('refresh');
  } else {
    // 否则导航到主页
    await navigateTo('/');
  }
};

const logout = async () => {
  global.value.userinfo = {};
  await navigateTo("/");
};

const goBack = () => {
  if (window.history.length > 1) {
    router.back();
  } else {
    navigateTo("/");
  }
};

// 发表动态抽屉
const openMemoDrawer = () => {
  if (!global.value.userinfo.token) {
    loginReg.value = true;
    return;
  }
  showMemoDrawer.value = true;
};

const closeMemoDrawer = () => {
  showMemoDrawer.value = false;
};

const handleMemoSuccess = async () => {
  closeMemoDrawer();

  if (route.path === '/') {
    memoReloadEvent.emit('refresh');
  }
};

// 打开搜索抽屉
const openSearchDrawer = () => {
  const showSearchDrawer = useState<boolean>('showSearchDrawer');
  showSearchDrawer.value = true;
};
</script>

<style scoped></style>

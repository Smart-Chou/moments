<template>
  <div
    v-if="$route.path !== '/new' && $route.path.indexOf('/edit/') < 0"
    :class="{ 'mb-14': $route.path.indexOf('/memo/') < 0 && !props.hideUserInfo }"
    class="header relative"
  >
    <img class="header-img w-full object-cover" :class="props.coverClass" :src="props.user.coverUrl" alt="" />

    <div class="absolute inset-0 bg-gradient-to-b from-black/40 via-black/10 to-black/30 pointer-events-none"></div>

    <div
      v-if="props.centerTitle"
      class="absolute inset-0 flex flex-col items-center justify-center px-6 text-center pt-8"
    >
      <h1 class="text-xl md:text-3xl font-medium text-white tracking-wider drop-shadow-md">
        {{ props.centerTitle }}
      </h1>
      <span class="mt-3 w-8 h-px bg-white/60 rounded-full"></span>
      <p
        v-if="props.centerDescription"
        class="mt-3 text-xs md:text-sm text-white/80 text-center max-w-2xl leading-relaxed drop-shadow-md"
      >
        {{ props.centerDescription }}
      </p>
      <div v-if="props.centerActions" class="mt-4 flex items-center gap-5 text-sm text-white/80">
        <a
          v-if="props.user?.email"
          :href="`mailto:${props.user.email}`"
          class="flex items-center gap-1.5 hover:text-white transition-colors drop-shadow-md"
        >
          <UIcon name="i-heroicons-envelope" class="w-4 h-4" />
          <span>邮件</span>
        </a>
        <a
          href="/feed"
          target="_blank"
          class="flex items-center gap-1.5 hover:text-white transition-colors drop-shadow-md"
        >
          <UIcon name="i-heroicons-rss" class="w-4 h-4" />
          <span>RSS</span>
        </a>
      </div>
      <!-- 封面标题下的扩展位（如留言板模板的留言统计），无内容时不占位 -->
      <slot name="cover-extra" />
    </div>

    <div v-if="!props.hideUserInfo" class="absolute right-2 bottom-[-40px]">
      <div class="userinfo flex flex-col">
        <div class="flex flex-row items-center gap-4 justify-end">
          <NuxtLink :to="$route.path === '/' ? `/user/${props.user.id}` : '/'" class="username text-lg font-bold text-white hover:text-primary-200 transition-colors">
            {{ props.user.nickname }}
          </NuxtLink>
          <img
            :src="props.user.avatarUrl"
            :class="['avatar w-[70px] h-[70px]', avatarClass]"
          />
        </div>
        <div class="slogon text-gray-500 dark:text-gray-400 truncate w-full text-end text-xs mt-2">
          {{ props.user.slogan }}
        </div>
      </div>
    </div>

    <div
      v-if="$route.path !== '/'"
      :class="headerWidthClass"
      class="flex justify-between items-center p-4 w-full z-10 text-[#F5F5F5] absolute top-0"
    >
      <NuxtLink class="flex items-center" title="返回">
        <UIcon
          @click="goBack(router)"
          name="i-carbon-chevron-left"
          class="w-5 h-5 cursor-pointer mr-4"
        />
        <span v-if="$route.path === '/user/settings'">个人设置</span>
        <span v-else-if="$route.path.indexOf('/tags/') >= 0">
          {{ route.params.tag }}
        </span>
        <span v-else-if="props.centerTitle">返回</span>
        <span v-else>{{ props.user.nickname }} 的空间</span>
      </NuxtLink>

      <NuxtLink
        v-if="$route.path === '/user/settings' && global.userinfo.token"
        class="flex"
        title="登出"
        @click="logout"
      >
        <UIcon name="i-carbon-logout" class="w-5 h-5 cursor-pointer" />
      </NuxtLink>

    </div>
    <div
      v-if="$route.path === '/'"
      :class="[
        y > 100 ? 'bg-[#FAFAFA] border-black/[0.04] dark:bg-[#111111]/80 dark:border-white/[0.06]' : 'text-[#F5F5F5] border-transparent',
        focusMode
          ? 'md:right-0 md:mx-auto md:w-content-focus'
          : y > 24
            ? 'md:top-8 md:left-m-content-half md:w-content'
            : 'md:absolute md:w-content',
      ]"
      class="flex md:justify-end justify-between items-center px-4 h-12 w-full fixed top-0 left-0 z-10 border-b">
      <div v-show="y > 100" class="absolute inset-0 flex items-center justify-center pointer-events-none">
        <h1>{{ props.user.nickname }}</h1>
      </div>
      <UIcon
        v-show="y > 100"
        name="i-carbon-chevron-left"
        title="刷新"
        class="w-5 h-5 cursor-pointer hover:opacity-80 transition-opacity"
        :class="focusMode ? '' : 'md:hidden'"
        @click="refreshMoments"
      />
      <div class="flex items-center gap-5 leading-none ml-auto">
        <MessageBox v-if="global.userinfo.token" :stuck="y > 100" />
        <UTooltip v-if="global.userinfo.token" text="发表">
          <UIcon
            :name="y > 100 ? 'i-weui-camera-outlined' : 'i-weui-camera-filled'"
            class="w-5 h-5 cursor-pointer hover:opacity-80 transition-opacity"
            @click="openMemoDrawer"
          />
        </UTooltip>
      </div>
    </div>

    <USlideover
      v-model="showMemoDrawer"
      :ui="{
        width: 'sm:max-w-md md:max-w-lg lg:max-w-xl w-screen',
        overlay: {
          base: 'fixed inset-0 bg-gray-900/50 backdrop-blur-sm',
        },
        background: 'bg-white dark:bg-[#1E1E1E]',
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
  </div>
</template>
<script setup lang="ts">
import type { UserVO, SysConfigVO } from "~/types";
import { useGlobalState } from "~/store";
import { memoReloadEvent } from "~/event";
import MemoEdit from "~/components/MemoEdit.vue";
import { useWindowScroll } from "@vueuse/core";

const focusMode = inject<Ref<boolean>>('focusMode', ref(false));
const headerWidthClass = computed(() => focusMode.value ? 'md:w-content-focus' : 'md:w-content');

const props = defineProps<{
  user: UserVO;
  showCleanCache?: boolean;
  hideUserInfo?: boolean;
  centerTitle?: string;
  centerDescription?: string;
  centerActions?: boolean;
  coverClass?: string;
}>();
const emit = defineEmits(["clean-cache"]);

const global = useGlobalState();
const sysConfig = useState<SysConfigVO>("sysConfig");
const route = useRoute();
const router = useRouter();
const { y } = useWindowScroll();

const avatarClass = computed(() => {
  return sysConfig.value?.useCircleAvatar ? 'rounded-full' : 'rounded-lg'
})

const showMemoDrawer = ref(false);


const logout = async () => {
  global.value.userinfo = {};
  await navigateTo("/");
};

const openMemoDrawer = () => {
  if (!global.value.userinfo.token) {
    const loginReg = useState<boolean>("loginReg");
    loginReg.value = true;
    return;
  }
  showMemoDrawer.value = true;
};

const refreshMoments = () => {
  memoReloadEvent.emit('refresh');
  window.scrollTo({ top: 0, behavior: 'smooth' });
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
</script>

<style scoped></style>

<template>
  <div v-if="showNav" class="md:hidden fixed bottom-0 left-0 right-0 bg-[#F9F9F9]/95 dark:bg-[#202020]/95 backdrop-blur-md z-10 transition-all duration-300">
    <div class="flex justify-around items-center">
      <div
        class="flex flex-col items-center py-1"
        :class="{ 'text-[#07C160]': $route.path === '/' }"
        @click="handleHomeClick"
      >
        <UIcon :name="$route.path === '/' ? 'i-weui-home-filled' : 'i-weui-home-outlined'" class="w-6 h-6" />
        <span class="text-[10px] mt-0.5">动态</span>
      </div>
      
      <div
        class="flex flex-col items-center py-1"
        @click="openSearchDrawer"
      >
        <UIcon name="i-heroicons-magnifying-glass" class="w-6 h-6" />
        <span class="text-[10px] mt-0.5">搜索</span>
      </div>
      
      <div
        class="flex flex-col items-center py-1"
        :class="{ 'text-[#07C160]': $route.path === '/pages' }"
        @click="navigate('/pages')"
      >
        <UIcon :name="$route.path === '/pages' ? 'i-weui-discover-filled' : 'i-weui-discover-outlined'" class="w-6 h-6" />
        <span class="text-[10px] mt-0.5">发现</span>
      </div>

      <div
        class="flex flex-col items-center py-1"
        :class="{ 'text-[#07C160]': $route.path === '/user/settings' }"
        @click="handleMeClick"
      >
        <UIcon :name="$route.path === '/user/settings' ? 'i-weui-me-filled' : 'i-weui-me-outlined'" class="w-6 h-6" />
        <span class="text-[10px] mt-0.5">我的</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useGlobalState } from "~/store";

const global = useGlobalState();
const loginReg = useState<boolean>('loginReg');
const route = useRoute();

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

<template>
  <div
    class="w-full md:w-[567px] mx-auto h-full shadow-2xl dark:bg-neutral-900"
  >
    <slot />
    <Footer />
  </div>

  <!-- PC端返回顶部按钮 -->
  <div
    title="到顶部"
    v-if="y > 300"
    @click="y = 0"
    class="hidden md:flex fixed bottom-8 right-8 z-50"
  >
    <div
      class="w-12 h-12 rounded-full bg-white dark:bg-gray-800 shadow-lg hover:shadow-xl transition-all duration-300 flex items-center justify-center cursor-pointer group border border-gray-200 dark:border-gray-700 hover:-translate-y-1"
    >
      <UIcon
        name="i-lets-icons-expand-top-stop"
        class="w-6 h-6 text-gray-500 dark:text-gray-400 group-hover:text-[#9fc84a] transition-colors duration-300"
      ></UIcon>
    </div>
  </div>

  <div class="md:hidden relative">
    <!-- 移动端返回顶部按钮 -->
    <div
      v-if="y > 400"
      @click="y = 0"
      class="fixed right-4 bottom-24 z-50"
    >
      <div
        class="w-11 h-11 rounded-full bg-white dark:bg-gray-800 shadow-lg hover:shadow-xl transition-all duration-300 flex items-center justify-center cursor-pointer border border-gray-200 dark:border-gray-700 active:scale-95"
      >
        <UIcon
          name="i-lets-icons-expand-top-stop"
          class="w-5 h-5 text-gray-500 dark:text-gray-400"
        ></UIcon>
      </div>
    </div>

    <!-- 底部导航栏 -->
    <MobileNav />
    <LoginReg v-model="mobileloginReg" />
  </div>
</template>

<script lang="ts" setup>
import type { SysConfigVO, UserVO } from "~/types";
import { useGlobalState } from "~/store";
import { useWindowScroll } from "@vueuse/core";

const global = useGlobalState();
const mobileloginReg = useState<boolean>("mobileloginReg", () => false);
const currentUser = useState<UserVO>("userinfo");
const sysConfig = useState<SysConfigVO>("sysConfig");
const currentProfile = await useMyFetch<UserVO>("/user/profile");
const sysConfigVO = await useMyFetch<SysConfigVO>("/sysConfig/get");
if (currentProfile) {
  currentUser.value = currentProfile;
  sysConfig.value = sysConfigVO;
}
const { y } = useWindowScroll();
useHead({
  title: sysConfigVO.title,
  link: [
    {
      rel: "shortcut icon",
      type: "image/png",
      href: sysConfigVO.favicon || "/favicon.png",
    },
    {
      rel: "apple-touch-icon-precomposed",
      href: sysConfigVO.favicon || "/favicon.png",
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
      innerHTML: sysConfigVO.css || "",
    },
  ],
  script: [
    {
      type: "text/javascript",
      innerHTML: sysConfigVO.js || "",
    },
  ],
});

if (sysConfigVO.enableGoogleRecaptcha) {
  useHead({
    script: [
      {
        type: "text/javascript",
        src: `https://recaptcha.net/recaptcha/api.js?render=${sysConfigVO.googleSiteKey}`,
      },
    ],
  });
}
</script>

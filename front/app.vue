<template>
  <NuxtLayout>
    <NuxtPage/>
    <MusicPlayer/>
    <Toaster richColors position="bottom-center"/>
  </NuxtLayout>
</template>

<script lang="ts" setup>
import { Toaster } from 'vue-sonner'
import "@fancyapps/ui/dist/fancybox/fancybox.css";
import '~/assets/simple-markdown.scss'
</script>

<style>
/* 三栏布局宽度 token：单一数据源，Tailwind 工具类（nuxt.config.ts）引用这些变量 */
:root {
  --m-sidebar-w: 60px;        /* 左栏图标导航 */
  --m-list-w: 240px;          /* 中间栏列表 */
  --m-content-w: 596px;       /* 右栏内容区（普通模式） */
  --m-content-w-focus: 576px; /* 右栏内容区（专注模式） */
  --m-window-w: calc(var(--m-sidebar-w) + var(--m-list-w) + var(--m-content-w));
}

div.grecaptcha-badge{
  display: none !important;
}
</style>

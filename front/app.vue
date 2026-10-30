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

/* 全局黑胶唱片样式（全局音乐播放器默认样式，音乐模板页共用同一份，勿在组件内复制副本）：
   沟槽/高光/中心唱片标 + 播放旋转动画，随 app.vue 进入入口 CSS，不依赖 [slug] 页面的 _slug_.css（会被 Go embed 排除） */
.vinyl-grooves {
  background: repeating-radial-gradient(circle at 50% 50%, #101113 0 1.5px, #23262a 1.5px 3px);
  box-shadow: inset 0 0 4px rgba(0, 0, 0, 0.8);
}
.vinyl-sheen {
  background:
    linear-gradient(135deg, rgba(255, 255, 255, 0.22) 0%, rgba(255, 255, 255, 0.05) 35%, rgba(255, 255, 255, 0) 50%),
    radial-gradient(circle at 70% 75%, rgba(255, 255, 255, 0.1) 0%, rgba(255, 255, 255, 0) 40%);
}
.vinyl-label {
  background: radial-gradient(circle at 35% 30%, #35e88f 0%, #07C160 55%, #068a47 100%);
  box-shadow: 0 0 0 1.5px rgba(0, 0, 0, 0.55), 0 0 6px rgba(7, 193, 96, 0.5);
}
.vinyl-spinning {
  animation: cover-spin 7s linear infinite;
  will-change: transform;
}
@keyframes cover-spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>

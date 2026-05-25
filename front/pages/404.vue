<template>
  <div class="min-h-screen bg-gradient-to-br from-green-50 to-emerald-100 dark:from-gray-900 dark:to-gray-800 flex items-center justify-center">
    <div class="max-w-lg mx-auto px-4 py-16 sm:py-24 text-center">
      <!-- 404 主视觉 -->
      <div class="relative mb-10">
        <div class="flex justify-center">
          <div class="relative">
            <!-- 装饰光晕 -->
            <div class="absolute inset-0 bg-green-300/20 dark:bg-green-500/10 rounded-full blur-3xl transform scale-150"></div>
            <!-- 404 数字层叠效果 -->
            <div class="relative select-none">
              <div class="text-8xl sm:text-9xl font-extrabold tracking-tighter leading-none">
                <span class="text-green-300/30 dark:text-green-400/20">4</span>
                <span class="text-green-400/40 dark:text-green-400/35">0</span>
                <span class="text-green-500/50 dark:text-green-400/45">4</span>
              </div>
            </div>
          </div>
        </div>
        <!-- 指南针装饰 -->
        <div class="absolute -bottom-2 left-1/2 -translate-x-1/2 animate-bounce">
          <UIcon name="i-carbon-compass" class="w-10 h-10 text-green-400 dark:text-green-500/80" />
        </div>
      </div>

      <h1 class="text-2xl sm:text-3xl font-bold text-gray-800 dark:text-gray-100 mb-3">
        页面走丢了
      </h1>
      <p class="text-gray-500 dark:text-gray-400 mb-8 text-sm sm:text-base leading-relaxed">
        该页面可能已被移动、删除或暂时不可用<br/>
        不如去逛逛其他朋友的动态吧
      </p>

      <div class="flex flex-col sm:flex-row items-center justify-center gap-3">
        <NuxtLink to="/"
          class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 bg-gradient-to-r from-green-500 to-emerald-500 text-white font-medium rounded-xl shadow-lg shadow-green-500/20 hover:shadow-xl hover:shadow-green-500/30 hover:-translate-y-0.5 active:translate-y-0 transition-all duration-300">
          <UIcon name="i-carbon-home" class="w-5 h-5" />
          返回首页
        </NuxtLink>

        <button
          @click="goRandomMemo"
          :disabled="loading"
          class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 border-2 border-green-400/50 dark:border-green-500/40 text-green-700 dark:text-green-300 font-medium rounded-xl hover:bg-green-50 dark:hover:bg-green-900/20 hover:-translate-y-0.5 active:translate-y-0 transition-all duration-300 disabled:opacity-60 disabled:cursor-not-allowed disabled:hover:translate-y-0"
        >
          <UIcon
            :name="loading ? 'i-carbon-circle-dash' : 'i-carbon-shuffle'"
            :class="{ 'animate-spin': loading }"
            class="w-5 h-5"
          />
          {{ loading ? '随机挑选中...' : '随便逛逛' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { MemoVO } from "~/types";

useHead({
  title: '页面未找到 - 404'
})

const loading = ref(false)

const goRandomMemo = async () => {
  if (loading.value) return
  loading.value = true

  try {
    // 第一步：获取总数
    const first = await useMyFetch<{
      list: Array<MemoVO>
      total: number
      hasNext: boolean
    }>('/memo/list', { page: 1, size: 1 })

    const total = first?.total || 0

    if (total === 0) {
      // 没有动态，跳首页引导用户
      await navigateTo('/')
      return
    }

    // 第二步：随机取一页数据
    const pageSize = 10
    const maxPage = Math.ceil(total / pageSize)
    const randomPage = Math.max(1, Math.ceil(Math.random() * maxPage))

    const res = await useMyFetch<{
      list: Array<MemoVO>
      total: number
      hasNext: boolean
    }>('/memo/list', { page: randomPage, size: pageSize })

    if (res?.list?.length > 0) {
      const randomIndex = Math.floor(Math.random() * res.list.length)
      const memo = res.list[randomIndex]
      await navigateTo(`/memo/${memo.id}`)
    } else {
      await navigateTo('/')
    }
  } catch {
    await navigateTo('/')
  } finally {
    loading.value = false
  }
}
</script>

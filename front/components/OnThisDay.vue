<template>
  <!-- 那年今日：与当前日期同月同日发布的历史动态，默认最多 5 条，超过时点击标题行展开/收起 -->
  <div v-if="list.length > 0">
    <!-- 标题行：与「所有动态」MenuItem 同款式，条数旁的箭头控制展开/收起 -->
    <div
      class="flex items-center gap-3 px-3 py-3 select-none transition-all duration-200 border-b border-black/5 dark:border-white/5"
      :class="expandable ? 'cursor-pointer hover:bg-[#DBDBDB] dark:hover:bg-neutral-800' : ''"
      @click="toggle"
    >
      <UIcon name="i-carbon-calendar" class="w-5 h-5 flex-shrink-0 text-gray-700 dark:text-gray-300" />
      <span class="flex-1 text-[16px] text-gray-900 dark:text-gray-100">那年今日</span>
      <span class="text-[10px] leading-none px-1.5 py-1 rounded-full bg-black/5 dark:bg-white/10 text-gray-400 dark:text-gray-500">
        {{ list.length }}
      </span>
      <UIcon
        v-if="expandable"
        :name="expanded ? 'i-carbon-chevron-up' : 'i-carbon-chevron-right'"
        class="w-4 h-4 text-gray-400 dark:text-gray-500 flex-shrink-0"
      />
    </div>

    <!-- 条目列表 -->
    <div class="pb-1">
      <div
        v-for="memo in visibleList"
        :key="memo.id"
        class="group flex items-start gap-2.5 px-3 pt-2 cursor-pointer hover:bg-[#DBDBDB] dark:hover:bg-neutral-800"
        @click="navigateTo('/memo/' + memo.id)"
      >
        <img
          v-if="thumbOf(memo)"
          :src="thumbOf(memo)"
          class="shrink-0 w-10 h-10 rounded-md object-cover border border-black/5 dark:border-white/10"
          loading="lazy"
          alt=""
        />
        <div
          v-else
          class="shrink-0 w-10 h-10 rounded-md bg-black/5 dark:bg-white/10 flex items-center justify-center"
        >
          <UIcon name="i-carbon-calendar" class="w-4 h-4 text-gray-400 dark:text-gray-500" />
        </div>

        <div class="flex-1 min-w-0 pb-2 border-b border-black/5 dark:border-white/5">
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-medium text-gray-900 dark:text-gray-100 truncate">{{ yearOf(memo) }} 年</span>
            <span class="shrink-0 text-[10px] text-gray-400 dark:text-gray-500">{{ dateOf(memo) }}</span>
          </div>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400 truncate group-hover:text-gray-700 dark:group-hover:text-gray-300">
            {{ excerptOf(memo) }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import type { MemoVO } from '~/types';
import { memoReloadEvent } from '~/event';
import { md } from '~/utils';

const list = ref<MemoVO[]>([]);
const expanded = ref(false);
const expandable = computed(() => list.value.length > 5);

const visibleList = computed(() => (expanded.value ? list.value : list.value.slice(0, 5)));

const toggle = () => {
  if (expandable.value) {
    expanded.value = !expanded.value;
  }
};

const load = async () => {
  const res = await useMyFetch<{ list: MemoVO[]; total: number; hasNext: boolean }>('/memo/list', { page: 1, size: 50, onThisDay: true });
  list.value = res.list || [];
};

const yearOf = (memo: MemoVO) => String(memo.createdAt || '').slice(0, 4);
const dateOf = (memo: MemoVO) => String(memo.createdAt || '').slice(5, 10);
const thumbOf = (memo: MemoVO) => memo.imgConfigs?.[0]?.thumbUrl || memo.imgConfigs?.[0]?.url || '';

/* 摘要：有标题优先显示标题，无标题才回退内容摘要 */
const excerptOf = (memo: MemoVO) => {
  const title = (memo.title || '').trim();
  if (title) return title;
  return excerpt(memo.content);
};

/* 内容摘要：走项目统一的 markdown 渲染（md.render）再剥掉 HTML 标签，避免摘要里出现原始 markdown 语法 */
const excerpt = (content: string) => {
  const text = md
    .render(content || '')
    .replace(/<[^>]+>/g, '')
    .replace(/&nbsp;/g, ' ')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&amp;/g, '&')
    .replace(/\s+/g, ' ')
    .trim();
  return text.length > 40 ? text.slice(0, 40) + '…' : text;
};

onMounted(load);
const offReload = memoReloadEvent.on(load);
onUnmounted(() => {
  offReload();
});
</script>

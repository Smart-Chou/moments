<template>
  <Header v-bind:user="currentUser"/>
  <!-- 未读互动通知条，仅专注模式/移动端，位于封面与列表之间 -->
  <div
    v-if="currentUser.id && unreadCount > 0"
    class="flex justify-center px-3 pb-3"
    :class="focusMode ? '' : 'md:hidden'"
  >
    <button
      class="flex items-center gap-3.5 pl-1.5 pr-4 py-1.5 bg-[#3B3B3B]/90 dark:bg-neutral-600/90 backdrop-blur-md rounded-md hover:bg-[#3B3B3B] dark:hover:bg-neutral-600 transition-colors"
      @click="messageDrawerOpen = true"
    >
      <img
        v-if="unreadAvatar"
        :src="unreadAvatar"
        alt=""
        class="w-6 h-6 rounded object-cover shrink-0"
      />
      <span v-else class="w-6 h-6 rounded-full bg-[#07C160] flex items-center justify-center shrink-0">
        <UIcon name="i-weui-bellring-on-filled" class="w-3.5 h-3.5 text-white" />
      </span>
      <span class="text-[13px] text-white/95">{{ unreadCount }}条新消息</span>
    </button>
  </div>
  <div class="flex flex-col divide-y divide-[#C0BEBF]/20">
    <Memo v-bind:memo="m" v-for="m in memos" :key="m.id" />
  </div>
  <div ref="loadMoreEle" class="text-xs text-center text-gray-500 py-2" :class="loadingMore ? '' : 'cursor-pointer'" @click="loadMore" v-if="hasNext">{{ loadingMore ? '加载中...' : '点击加载更多' }}</div>
  <div class="text-xs text-center text-gray-500 py-2" v-else>已经到底啦</div>
</template>

<script setup lang="ts">
import type {MemoVO, SysConfigVO, UserVO} from "~/types";
import Memo from "~/components/Memo.vue";
import {memoChangedEvent, memoReloadEvent} from "~/event";
import {useElementVisibility} from '@vueuse/core'

const currentUser = useState<UserVO>('userinfo')
const sysConfig = useState<SysConfigVO>('sysConfig')
const focusMode = inject<Ref<boolean>>('focusMode', ref(false))
const unreadCount = useState<number>('messageUnreadCount', () => 0)
const unreadAvatar = useState<string>('messageUnreadAvatar', () => '')
const messageDrawerOpen = useState<boolean>('messageDrawerOpen', () => false)

const loadMoreEle = ref(null)
const targetIsVisible = useElementVisibility(loadMoreEle)
watch(targetIsVisible, async (visible) => {
  if (visible && sysConfig.value.enableAutoLoadNextPage) {
    await loadMore()
  }
})
const hasNext = ref(false)
const state = reactive({
  page: 1,
  size: 10,
})

const memos = ref<Array<MemoVO>>([])
const loadingMore = ref(false)
onMounted(async () => {
  await reload()
})

const reload = async () => {
  state.page = 1
  const res = await useMyFetch<{
    list: Array<MemoVO>,
    total: number,
    hasNext: boolean
  }>('/memo/list', state)
  memos.value = res.list
  hasNext.value = res.hasNext
}

const loadMore = async () => {
  if (loadingMore.value) return
  loadingMore.value = true
  try {
    state.page = state.page + 1
    const res = await useMyFetch<{
      list: Array<MemoVO>,
      total: number,
      hasNext: boolean
    }>('/memo/list', state)
    memos.value = [...memos.value, ...res.list]
    hasNext.value = res.hasNext
  } finally {
    loadingMore.value = false
  }
}

const offReload = memoReloadEvent.on(async () => {
  await reload()
})

const offChanged = memoChangedEvent.on(async (id: number) => {
  const res = await useMyFetch<MemoVO>('/memo/get?latest=1&id=' + id)
  if (memos.value && memos.value.length > 0) {
    const index = memos.value.findIndex(r => r.id === id)
    if (index >= 0) {
      memos.value[index] = res
    }
  }
})

onUnmounted(() => {
  offReload()
  offChanged()
})
</script>

<style scoped>

</style>
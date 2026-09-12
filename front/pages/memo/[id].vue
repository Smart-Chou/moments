<template>
  <MemoDetail v-if="memo" :memo="memo" />
</template>

<script setup lang="ts">
import type { MemoVO } from "~/types";
import { memoChangedEvent } from "~/event";
import MemoDetail from "~/components/MemoDetail.vue";

const route = useRoute()
const id = route.params.id as any as number
const memo = ref<MemoVO>()

const reload = async (allow404: boolean = true) => {
  try {
    const res = await useMyFetch<MemoVO>('/memo/get?id=' + id)
    if (!res) {
      if (allow404) navigateTo('/404')
      return false
    }
    memo.value = res
    return true
  } catch (error) {
    if (allow404) navigateTo('/404')
    return false
  }
}

const offChanged = memoChangedEvent.on(async () => {
  await reload(false)
})

onUnmounted(() => {
  offChanged()
})

// 增加访问量
const addViewCount = async () => {
  try {
    await useMyFetch('/memo/view?id=' + id)
  } catch (error) {
    console.error('增加访问量失败:', error)
  }
}

onMounted(async () => {
  await reload()
  await addViewCount()
})
</script>

<style scoped>
</style>

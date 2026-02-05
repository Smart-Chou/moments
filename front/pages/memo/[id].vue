<template>
  <div class="min-h-screen flex flex-col">
    <Header v-if="memo && memo.user" v-bind:user="memo.user" v-bind:memo-item="memo"/>

    <div class="flex-1">
      <Memo v-if="memo" v-bind:memo="memo"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import type {MemoVO} from "~/types";
import {memoChangedEvent} from "~/event";

const route = useRoute()
const id = route.params.id as any as number
const memo = ref<MemoVO>()
const reload = async () => {
  try {
    const res = await useMyFetch<MemoVO>('/memo/get?id=' + id)
    if (!res) {
      navigateTo('/404');
      return;
    }
    memo.value = res;
  } catch (error) {
    navigateTo('/404');
  }
}

memoChangedEvent.on(async () => {
  await reload()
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
  // 页面加载后增加访问量
  await addViewCount()
})


</script>

<style scoped>

</style>
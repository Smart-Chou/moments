<template>
  <USlideover v-model="isOpen" :ui="{ width: 'w-full max-w-md' }">
    <div class="h-full flex flex-col">
      <!-- 标题栏 -->
      <div class="flex items-center justify-between p-4 border-b border-gray-100 dark:border-gray-700">
        <h3 class="text-lg font-medium">添加豆瓣</h3>
        <UButton color="gray" variant="ghost" icon="i-heroicons-x-mark" @click="isOpen = false"/>
      </div>

      <!-- 内容区域 -->
      <div class="flex-1 overflow-y-auto p-4 space-y-4">
        <UFormGroup label="选择类型" :ui="{label:{base:'font-bold text-sm'}}"></UFormGroup>
        <div class="grid grid-cols-2 gap-3">
          <div
            class="relative flex flex-col items-center justify-center p-4 rounded-lg border-2 cursor-pointer transition-all duration-200"
            :class="type === 'book' ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/20' : 'border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:hover:border-gray-600'"
            @click="type = 'book'"
          >
            <UIcon name="i-carbon-book" class="w-8 h-8 mb-2" :class="type === 'book' ? 'text-blue-500' : 'text-gray-400 dark:text-gray-500'"/>
            <span class="text-sm font-medium" :class="type === 'book' ? 'text-blue-700 dark:text-blue-300' : 'text-gray-600 dark:text-gray-300'">豆瓣读书</span>
            <div v-if="type === 'book'" class="absolute top-2 right-2">
              <UIcon name="i-carbon-checkmark-filled" class="w-4 h-4 text-blue-500"/>
            </div>
          </div>
          <div
            class="relative flex flex-col items-center justify-center p-4 rounded-lg border-2 cursor-pointer transition-all duration-200"
            :class="type === 'movie' ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/20' : 'border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:hover:border-gray-600'"
            @click="type = 'movie'"
          >
            <UIcon name="i-carbon-film" class="w-8 h-8 mb-2" :class="type === 'movie' ? 'text-blue-500' : 'text-gray-400 dark:text-gray-500'"/>
            <span class="text-sm font-medium" :class="type === 'movie' ? 'text-blue-700 dark:text-blue-300' : 'text-gray-600 dark:text-gray-300'">豆瓣电影</span>
            <div v-if="type === 'movie'" class="absolute top-2 right-2">
              <UIcon name="i-carbon-checkmark-filled" class="w-4 h-4 text-blue-500"/>
            </div>
          </div>
        </div>

        <UFormGroup :label="type === 'book' ? '豆瓣读书ID' : '豆瓣电影ID'" :ui="{label:{base:'font-bold text-sm'}}">
          <template #hint>
            <ULink class="text-xs text-blue-500 hover:underline" target="_blank" :to="type === 'book' ? 'https://book.douban.com/' : 'https://movie.douban.com/'">
              前往{{ type === 'book' ? '豆瓣读书' : '豆瓣电影' }}
            </ULink>
          </template>
          <UInput v-model="data.id" type="text" size="sm" :placeholder="type === 'book' ? '请输入豆瓣读书ID' : '请输入豆瓣电影ID'"/>
        </UFormGroup>
      </div>

      <!-- 底部按钮 -->
      <div class="p-4 border-t border-gray-100 dark:border-gray-700 flex gap-2">
        <UButton @click="doParse" :disabled="pending" :loading="pending" color="primary" class="flex-1 justify-center">确定</UButton>
        <UButton color="white" @click="reset">清空</UButton>
      </div>
    </div>
  </USlideover>
</template>

<script setup lang="ts">
import type {DoubanBook, DoubanMovie} from "~/types";
import { parseDoubanInfo } from "~/utils";
import { toast } from "vue-sonner";

const emit = defineEmits(['confirm'])

const type = defineModel<'book' | 'movie'>('type', { default: 'book' })
const data = defineModel<DoubanBook | DoubanMovie>('data', {
  default: {
    id: ""
  }
})
const isOpen = defineModel<boolean>('open', { default: false })

const pending = ref(false)

const doParse = async () => {
  pending.value = true
  const result = await parseDoubanInfo(type.value || 'book', data.value.id || '')
  pending.value = false

  if (result.success) {
    Object.assign(data.value, result.data)
    emit('confirm', { type: type.value, data: data.value })
    isOpen.value = false
    toast.success("获取成功")
  } else {
    toast.error(result.error || "获取失败")
  }
}

const reset = () => {
  type.value = 'book'
  data.value = { id: "" }
  emit('confirm', { type: 'book', data: { id: "" } })
  isOpen.value = false
}

// 暴露方法给父组件
defineExpose({
  reset
})
</script>

<style scoped>

</style>

<template>
  <USlideover v-model="isOpen" :ui="{ width: 'w-full max-w-md' }">
    <div class="h-full flex flex-col">
      <!-- 标题栏 -->
      <div class="flex items-center justify-between p-4 border-b border-gray-100 dark:border-gray-700">
        <h3 class="text-lg font-medium">添加链接</h3>
        <UButton color="gray" variant="ghost" icon="i-heroicons-x-mark" @click="isOpen = false"/>
      </div>

      <!-- 内容区域 -->
      <div class="flex-1 overflow-y-auto p-4 space-y-4">
        <UFormGroup label="链接URL" :ui="{label:{base:'font-bold text-sm'}}">
          <UInput v-model="url" type="text" size="sm" placeholder="请输入链接地址，如 https://example.com"/>
        </UFormGroup>

        <UFormGroup label="标题" :ui="{label:{base:'font-bold text-sm'}}">
          <template #hint>
            <UButton size="xs" color="gray" variant="ghost" @click="autoGetInfo" :disabled="loading || !url" :loading="loading">
              <UIcon name="i-carbon-magic-wand" class="w-4 h-4 mr-1"/>
              自动获取
            </UButton>
          </template>
          <UInput v-model="title" type="text" size="sm" placeholder="请输入链接标题"/>
        </UFormGroup>

        <UFormGroup label="网站图标" :ui="{label:{base:'font-bold text-sm'}}">
          <div class="flex gap-2">
            <UInput v-model="favicon" type="text" size="sm" placeholder="请输入favicon地址" class="flex-1"/>
            <UAvatar :src="favicon" size="sm"/>
          </div>
        </UFormGroup>

        <div v-if="loading" class="text-center py-4">
          <UIcon name="i-carbon-circle-dash" class="w-6 h-6 animate-spin text-blue-500"/>
          <span class="ml-2 text-sm text-gray-500">正在获取网站信息...</span>
        </div>
      </div>

      <!-- 底部按钮 -->
      <div class="p-4 border-t border-gray-100 dark:border-gray-700 flex gap-2">
        <UButton @click="confirm" :disabled="!url" color="primary" class="flex-1 justify-center">确定</UButton>
        <UButton color="white" @click="reset">清空</UButton>
      </div>
    </div>
  </USlideover>
</template>

<script setup lang="ts">
import { getFaviconAndTitle } from "~/utils";
import { toast } from "vue-sonner";

interface ExternalUrlDTO {
  url?: string
  title?: string
  favicon?: string
}

const props = withDefaults(defineProps<ExternalUrlDTO>(), {
  url: "",
  title: "",
  favicon: ""
})

const emit = defineEmits(['confirm'])

const url = defineModel<string>('url', { default: "" })
const title = defineModel<string>('title', { default: "" })
const favicon = defineModel<string>('favicon', { default: "" })
const isOpen = defineModel<boolean>('open', { default: false })

const loading = ref(false)

const autoGetInfo = async () => {
  if (!url.value) {
    toast.error("请输入链接地址")
    return
  }

  loading.value = true
  const result = await getFaviconAndTitle(url.value)
  loading.value = false

  if (result.success) {
    title.value = result.title || ""
    favicon.value = result.favicon || ""
    toast.success("获取成功")
  } else {
    toast.error(result.error || "获取失败")
  }
}

const confirm = () => {
  if (!url.value) {
    toast.error("请输入链接地址")
    return
  }
  emit('confirm', { url: url.value, title: title.value, favicon: favicon.value })
  isOpen.value = false
  toast.success("已添加链接")
}

const reset = () => {
  url.value = ""
  title.value = ""
  favicon.value = ""
  emit('confirm', { url: "", title: "", favicon: "" })
  isOpen.value = false
}

// 暴露方法给父组件
defineExpose({
  reset
})
</script>

<style scoped>

</style>

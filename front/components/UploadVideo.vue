<template>
  <USlideover v-model="isOpen" :ui="{ width: 'w-full max-w-md' }">
    <div class="h-full flex flex-col">
      <!-- 标题栏 -->
      <div class="flex items-center justify-between p-4 border-b border-gray-100 dark:border-gray-700">
        <h3 class="text-lg font-medium">添加视频</h3>
        <UButton color="gray" variant="ghost" icon="i-heroicons-x-mark" @click="isOpen = false"/>
      </div>

      <!-- 内容区域 -->
      <div class="flex-1 overflow-y-auto p-4 space-y-4">
        <UTabs :items="items" class="w-full">
          <template #onlineUrl="{ item }">
            <div class="space-y-4 pt-2">
              <div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-4 space-y-3">
                <div class="text-xs text-gray-400">嵌入b站视频</div>
                <UInput type="text" size="sm" v-model="bilibiliUrl" placeholder="输入B站视频链接">
                  <template #leading>
                    <svg xmlns="http://www.w3.org/2000/svg" x="0px" y="0px" width="20" height="20" viewBox="0 0 48 48">
                      <path fill="#1e88e5" d="M36.5,12h-7.086l3.793-3.793c0.391-0.391,0.391-1.023,0-1.414s-1.023-0.391-1.414,0L26.586,12 h-5.172l-5.207-5.207c-0.391-0.391-1.023-0.391-1.414,0s-0.391,1.023,0,1.414L18.586,12H12.5C9.467,12,7,14.467,7,17.5v15 c0,3.033,2.467,5.5,5.5,5.5h2c0,0.829,0.671,1.5,1.5,1.5s1.5-0.671,1.5-1.5h14c0,0.829,0.671,1.5,1.5,1.5s1.5-0.671,1.5-1.5h2 c3.033,0,5.5-2.467,5.5-5.5v-15C42,14.467,39.533,12,36.5,12z"/>
                    </svg>
                  </template>
                </UInput>
              </div>
              <div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-4 space-y-3">
                <div class="text-xs text-gray-400">嵌入Youtube视频</div>
                <UInput type="text" size="sm" v-model="youtubeUrl" placeholder="输入Youtube视频链接">
                  <template #leading>
                    <svg xmlns="http://www.w3.org/2000/svg" x="0px" y="0px" width="20" height="20" viewBox="0 0 48 48">
                      <path fill="#FF3D00" d="M43.2,33.9c-0.4,2.1-2.1,3.7-4.2,4c-3.3,0.5-8.8,1.1-15,1.1c-6.1,0-11.6-0.6-15-1.1c-2.1-0.3-3.8-1.9-4.2-4C4.4,31.6,4,28.2,4,24c0-4.2,0.4-7.6,0.8-9.9c0.4-2.1,2.1-3.7,4.2-4C12.3,9.6,17.8,9,24,9c6.2,0,11.6,0.6,15,1.1c2.1,0.3,3.8,1.9,4.2,4c0.4,2.3,0.9,5.7,0.9,9.9C44,28.2,43.6,31.6,43.2,33.9z"/>
                      <path fill="#FFF" d="M20 31L20 17 32 24z"/>
                    </svg>
                  </template>
                </UInput>
              </div>
            </div>
          </template>

          <template #uploadVideo="{ item }">
            <div class="space-y-4 pt-2">
              <UInput v-model="onlineUrl" placeholder="输入视频地址" size="sm"/>
              <div class="border-2 border-dashed border-gray-300 dark:border-gray-600 rounded-lg p-6 text-center hover:border-blue-400 dark:hover:border-blue-500 transition-colors duration-200">
                <UIcon name="i-carbon-cloud-upload" class="w-12 h-12 text-gray-400 dark:text-gray-500 mx-auto mb-3 cursor-pointer hover:text-blue-500 transition-colors duration-200" @click="openFileDialog" />
                <div class="text-sm text-gray-600 dark:text-gray-300 mb-2">
                  <label class="text-blue-500 dark:text-blue-400 cursor-pointer hover:underline">
                    点击上传视频
                    <input ref="fileInput" type="file" accept="video/*" @change="handleUploadVideo" class="hidden" />
                  </label>
                </div>
                <p class="text-xs text-gray-400 dark:text-gray-500">支持 MP4、WebM 等格式</p>
              </div>
              <div v-if="isUploading" class="space-y-2">
                <div class="flex justify-between text-sm">
                  <span class="text-gray-600 dark:text-gray-300">{{ filename }}</span>
                  <span class="text-gray-500 dark:text-gray-400">{{ current }}/{{ total }}</span>
                </div>
                <UProgress :value="progress" size="sm" />
              </div>
            </div>
          </template>
        </UTabs>
      </div>

      <!-- 底部按钮 -->
      <div class="p-4 border-t border-gray-100 dark:border-gray-700 flex gap-2">
        <UButton @click="confirm" color="primary" class="flex-1 justify-center">确定</UButton>
        <UButton color="white" @click="reset">清空</UButton>
      </div>
    </div>
  </USlideover>
</template>

<script setup lang="ts">
import type { Video, VideoType } from "~/types";
import { toast } from "vue-sonner";
import { useUpload, parseVideoUrl } from "~/utils";

const emit = defineEmits(['confirm'])

const video = defineModel<Video>('video', {
  default: () => ({ type: 'youtube' as VideoType, value: '' })
})
const isOpen = defineModel<boolean>('open', { default: false })

const youtubeUrl = ref('')
const bilibiliUrl = ref('')
const onlineUrl = ref('')
const progress = ref(0)
const filename = ref('')
const total = ref(0)
const current = ref(0)
const isUploading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

const items = [{
  slot: 'onlineUrl',
  label: '在线视频'
}, {
  slot: 'uploadVideo',
  label: '本地上传'
}]

watch(() => video.value, () => {
  if (video.value.type === 'youtube') {
    youtubeUrl.value = video.value.value
  } else if (video.value.type === 'bilibili') {
    bilibiliUrl.value = video.value.value
  } else if (video.value.type === 'online') {
    onlineUrl.value = video.value.value
  }
}, { immediate: true })

const handleUploadVideo = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const files = target.files
  if (!files || files.length === 0) return

  for (let i = 0; i < files.length; i++) {
    if (files[i].type.indexOf("video") < 0) {
      toast.error("只能上传视频文件");
      return
    }
  }

  isUploading.value = true
  const result = await useUpload(files, (totalSize: number, index: number, name: string, p: number) => {
    progress.value = Math.round(p * 100)
    filename.value = name
    total.value = totalSize
    current.value = index
  })
  isUploading.value = false

  if (result.length) {
    toast.success("上传成功")
    onlineUrl.value = result[0]
  }
}

const emitUrl = (type: VideoType, value: string) => {
  if (type !== 'youtube') {
    youtubeUrl.value = ''
  }

  if (type !== 'bilibili') {
    bilibiliUrl.value = ''
  }

  if (type !== 'online') {
    onlineUrl.value = ''
  }

  emit('confirm', {
    type,
    value,
  })
}

const confirm = () => {
  const result = parseVideoUrl(bilibiliUrl.value, youtubeUrl.value)

  if (bilibiliUrl.value.trim() && youtubeUrl.value.trim()) {
    toast.warning("请勿同时填写两个地址")
    return
  }

  if (result) {
    emitUrl(result.type, result.value)
    isOpen.value = false
    return
  }

  if (onlineUrl.value.trim()) {
    emitUrl('online', onlineUrl.value.trim())
    isOpen.value = false
    return
  }

  if (bilibiliUrl.value.trim() || youtubeUrl.value.trim()) {
    if (bilibiliUrl.value.trim()) {
      toast.warning("无效的B站视频地址")
    } else {
      toast.warning("无效的Youtube视频地址")
    }
    return
  }

  isOpen.value = false
}

const reset = () => {
  youtubeUrl.value = ''
  bilibiliUrl.value = ''
  onlineUrl.value = ''
  progress.value = 0
  filename.value = ''

  emit('confirm', {
    type: 'youtube',
    value: ""
  })
}

const openFileDialog = () => {
  fileInput.value?.click()
}

// 暴露方法给父组件
defineExpose({
  openFileDialog,
  reset
})
</script>

<style scoped></style>

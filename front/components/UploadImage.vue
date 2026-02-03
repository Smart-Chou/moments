<template>
  <!-- Slideover 模式 -->
  <USlideover v-if="mode === 'slideover'" v-model="isOpen" :ui="{ width: 'w-full max-w-md' }">
    <div class="h-full flex flex-col">
      <!-- 标题栏 -->
      <div class="flex items-center justify-between p-4 border-b border-gray-100 dark:border-gray-700">
        <h3 class="text-lg font-medium">上传图片</h3>
        <UButton color="gray" variant="ghost" icon="i-heroicons-x-mark" @click="isOpen = false"/>
      </div>

      <!-- 内容区域 -->
      <div class="flex-1 overflow-y-auto p-4 space-y-4">
        <!-- 上传区域 -->
        <div class="border-2 border-dashed border-gray-300 dark:border-gray-600 rounded-lg p-6 text-center hover:border-blue-400 dark:hover:border-blue-500 transition-colors duration-200">
          <UIcon name="i-carbon-cloud-upload" class="w-12 h-12 text-gray-400 dark:text-gray-500 mx-auto mb-3 cursor-pointer hover:text-blue-500 transition-colors duration-200" @click="openFileDialog" />
          <div class="text-sm text-gray-600 dark:text-gray-300 mb-2">
            拖拽图片到此处或
            <label class="text-blue-500 dark:text-blue-400 cursor-pointer hover:underline">
              点击上传
              <input ref="fileInput" type="file" accept="image/*" multiple @change="upload" class="hidden" />
            </label>
          </div>
          <p class="text-xs text-gray-400 dark:text-gray-500">支持 JPG、PNG、WEBP 等格式</p>
        </div>

        <!-- 上传进度 -->
        <div v-if="isUploading" class="space-y-2">
          <div class="flex justify-between text-sm">
            <span class="text-gray-600 dark:text-gray-300">{{ filename }}</span>
            <span class="text-gray-500 dark:text-gray-400">{{ current }}/{{ total }}</span>
          </div>
          <div class="relative">
            <UProgress :value="progress" size="sm" />
            <span class="absolute right-0 top-0 text-xs text-gray-500 dark:text-gray-400 -mt-1">{{ progress }}%</span>
          </div>
        </div>

        <!-- 已添加图片列表 -->
        <div v-if="imgList.length > 0" class="space-y-3">
          <h4 class="text-sm font-medium text-gray-700 dark:text-gray-300">已添加 {{ imgList.length }} 张图片</h4>
          <div class="grid grid-cols-4 gap-2">
            <div v-for="(img, index) in imgList" :key="index" class="relative group aspect-square">
              <img :src="img" class="w-full h-full object-cover rounded-md border border-gray-200 dark:border-gray-600" />
              <div class="absolute inset-0 bg-black bg-opacity-0 group-hover:bg-opacity-50 transition-opacity duration-200 rounded-md flex items-center justify-center">
                <UIcon name="i-carbon-close" class="w-5 h-5 text-white opacity-0 group-hover:opacity-100 cursor-pointer" @click="removeImg(index)" />
              </div>
            </div>
          </div>
        </div>

        <!-- 图片URL输入 -->
        <div class="space-y-2">
          <label class="text-sm text-gray-600 dark:text-gray-300">添加图片链接</label>
          <div class="flex gap-2">
            <UInput v-model="imgUrlToAdd" placeholder="输入图片URL" class="flex-1" size="sm" />
            <UButton @click="addImg" size="sm" color="primary">
              <UIcon name="i-carbon-add" class="w-4 h-4" />
            </UButton>
          </div>
        </div>
      </div>

      <!-- 底部按钮 -->
      <div class="p-4 border-t border-gray-100 dark:border-gray-700 flex gap-2">
        <UButton @click="confirm" color="primary" class="flex-1 justify-center">确定</UButton>
        <UButton color="white" @click="clear">清空</UButton>
      </div>
    </div>
  </USlideover>

  <!-- UPopover 模式（原有） -->
  <UPopover v-else :popper="{ arrow: true }" mode="click">
    <UIcon name="i-carbon-image" class="cursor-pointer w-6 h-6 text-gray-600 transition-colors duration-200" />
    <div v-if="imgList.length > 0" class="absolute -top-1 -right-1 bg-blue-500 text-white text-xs rounded-full w-4 h-4 flex items-center justify-center">
      {{ imgList.length }}
    </div>

    <template #panel="{ close }">
      <div class="w-72 max-w-72 bg-white dark:bg-gray-900 rounded-lg shadow-xl border border-gray-100 dark:border-gray-700">
        <div class="p-4 space-y-4">
          <div class="border-2 border-dashed border-gray-300 dark:border-gray-600 rounded-lg p-6 text-center hover:border-blue-400 dark:hover:border-blue-500 transition-colors duration-200">
            <UIcon name="i-carbon-cloud-upload" class="w-12 h-12 text-gray-400 dark:text-gray-500 mx-auto mb-2 cursor-pointer hover:text-blue-500 transition-colors duration-200" @click="openFileDialog" />
            <div class="text-sm text-gray-600 dark:text-gray-300 mb-2">
              拖拽图片到此处或
              <label class="text-blue-500 dark:text-blue-400 cursor-pointer hover:underline">
                点击上传
                <input ref="fileInput" type="file" accept="image/*" multiple @change="upload" class="hidden" />
              </label>
            </div>
            <p class="text-xs text-gray-400 dark:text-gray-500">支持 JPG、PNG、WEBP 等格式</p>
          </div>

          <div v-if="isUploading" class="space-y-2">
            <div class="flex justify-between text-sm">
              <span class="text-gray-600 dark:text-gray-300">{{ filename }}</span>
              <span class="text-gray-500 dark:text-gray-400">{{ current }}/{{ total }}</span>
            </div>
            <div class="relative">
              <UProgress :value="progress" size="sm" />
              <span class="absolute right-0 top-0 text-xs text-gray-500 dark:text-gray-400 -mt-1">{{ progress }}%</span>
            </div>
          </div>

          <div v-if="imgList.length > 0" class="space-y-3 max-h-56 overflow-y-auto">
            <h4 class="text-sm font-medium text-gray-700 dark:text-gray-300">已添加 {{ imgList.length }} 图</h4>
            <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
              <div v-for="(img, index) in imgList" :key="index" class="relative group">
                <img :src="img" class="w-full h-20 object-cover rounded-md border border-gray-200 dark:border-gray-600" />
                <div class="absolute inset-0 bg-black bg-opacity-0 group-hover:bg-opacity-50 transition-opacity duration-200 rounded-md flex items-center justify-center">
                  <UIcon name="i-carbon-close" class="w-4 h-4 text-white opacity-0 group-hover:opacity-100 cursor-pointer" @click="removeImg(index)" />
                </div>
              </div>
            </div>
          </div>

          <div class="space-y-2">
            <div class="flex gap-2">
              <UInput v-model="imgUrlToAdd" placeholder="输入图片URL" class="flex-1" size="sm" />
              <UButton @click="addImg" size="sm" color="primary" variant="ghost">
                <UIcon name="i-carbon-add" class="w-4 h-4" />
              </UButton>
            </div>
          </div>

          <UButtonGroup>
            <UButton @click="close">确定</UButton>
            <UButton color="white" @click="clear(close)">清空</UButton>
          </UButtonGroup>
        </div>
      </div>
    </template>
  </UPopover>
</template>

<script setup lang="ts">
import { useUpload } from "~/utils";
import { toast } from "vue-sonner";

const props = withDefaults(defineProps<{
  mode?: 'popover' | 'slideover'
}>(), {
  mode: 'popover'
})

const emit = defineEmits(['confirm', 'clear'])

const imgs = defineModel<string>('imgs', { default: '' })
const isOpen = defineModel<boolean>('open', { default: false })

const progress = ref(0)
const filename = ref('')
const total = ref(0)
const current = ref(0)
const imgUrlToAdd = ref("")
const isUploading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

const imgList = computed(() => {
  return (imgs.value || '').split(',').filter(Boolean)
})

const upload = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const files = target.files

  if (!files || files.length === 0) {
    return
  }

  const fileArray = Array.from(files)
  const containsOtherFile = fileArray.some(file => !file.type.startsWith('image/'))

  if (containsOtherFile) {
    toast.error("只能上传图片")
    return
  }

  isUploading.value = true

  try {
    const result = await useUpload(files, (totalSize: number, index: number, name: string, p: number) => {
      progress.value = Math.round(p * 100)
      filename.value = name
      total.value = totalSize
      current.value = index
    })

    if (result && result.length) {
      toast.success("上传成功")
      imgs.value = [...imgList.value, ...result].filter(Boolean).join(',')
    }
  } finally {
    isUploading.value = false
    progress.value = 0
    target.value = ''
  }
}

const addImg = () => {
  if (!imgUrlToAdd.value) {
    toast.error("请输入图片URL");
    return
  }

  imgs.value = [imgs.value, imgUrlToAdd.value].filter(Boolean).join(',')
  imgUrlToAdd.value = ''
}

const removeImg = (index: number) => {
  const imgsArr = imgs.value.split(',').filter(Boolean)
  imgsArr.splice(index, 1)
  imgs.value = imgsArr.join(',')
}

const clear = (close?: Function) => {
  imgs.value = ''
  imgUrlToAdd.value = ''
  emit('clear')
  if (close) close()
}

const confirm = () => {
  emit('confirm', imgs.value)
  isOpen.value = false
}

const openFileDialog = () => {
  fileInput.value?.click()
}

// 暴露方法给父组件
defineExpose({
  openFileDialog,
  clear
})
</script>

<style scoped>
/* Custom styles for better visual appearance */
</style>

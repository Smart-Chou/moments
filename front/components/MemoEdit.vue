<template>
  <div class="px-4 space-y-4 bg-gray-50 dark:bg-gray-900 min-h-screen">
    <!-- 顶部导航 -->
    <div class="flex justify-between items-center pt-4 text-gray-600">
      <div class="flex items-center" title="返回">
        <UIcon @click="goBack" name="i-carbon-chevron-left" class="w-5 h-5 cursor-pointer mr-4"/>
        <span v-if="props.inDrawer || $route.path==='/new'" :class="titleClass">添加内容</span>
        <span v-else :class="titleClass">编辑内容</span>
      </div>
      <UButton @click="saveMemo" :disabled="!hasContent">发表</UButton>
    </div>

    <!-- 输入区 + 附件预览 + 上传按钮 + 功能按钮 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl overflow-visible" @paste="handlePaste">
      <div class="p-4 relative space-y-3">
        <UInput
          v-model="state.title"
          placeholder="标题（选填）"
          class="text-base font-medium"
          :ui="{
            base: '!border-0 !bg-transparent !shadow-none !ring-0 focus:!ring-0 focus:!border-0 placeholder:text-gray-400',
            padding: {
              sm: 'px-0 py-0'
            },
            wrapper: '!border-0 !shadow-none !ring-0',
            input: '!border-0 !bg-transparent !shadow-none !ring-0 focus:!ring-0'
          }"
        />
        <div v-if="state.content" class="absolute right-1 top-[52px] z-10">
          <UIcon
            name="i-carbon-close-filled"
            class="w-5 h-5 text-gray-300 hover:text-gray-500 cursor-pointer transition-colors"
            @click="clearContent"
            title="清空内容"
          />
        </div>
        <UTextarea
          ref="contentRef"
          v-model="state.content"
          :rows="isSmallScreen ? 1 : 3"
          autoresize
          autofocus
          placeholder="分享新鲜事..."
          class="text-lg resize-none !border-0 !shadow-none !ring-0 !bg-transparent"
          :ui="{
            base: '!border-0 !bg-transparent !shadow-none !ring-0 focus:!ring-0 focus:!border-0',
            padding: {
              sm: 'px-0 py-0'
            },
            wrapper: '!border-0 !shadow-none !ring-0',
            textarea: '!border-0 !bg-transparent !shadow-none !ring-0 focus:!ring-0'
          }"
        />
      </div>

      <!-- 附件预览区域 -->
      <div class="px-4 pb-4 space-y-2">
        <upload-image-preview :imgs="state.imgs" :inDrawer="props.inDrawer" @remove-image="handleRemoveImage" @drag-image="handleDragImage"/>
        <music-preview v-if="state.music && state.music.id && state.music.type && state.music.server"
                       v-bind="state.music"/>
        <div v-if="state.music.server === 'local' && state.music.id" class="flex items-center gap-2">
          <button
            type="button"
            class="w-9 h-9 rounded-lg overflow-hidden bg-gray-100 dark:bg-white/10 flex items-center justify-center flex-shrink-0 ring-1 ring-black/[0.06] dark:ring-white/10"
            title="上传/更换歌曲封面"
            @click="openMusicCoverDialog"
          >
            <img v-if="state.music.cover" :src="state.music.cover" class="w-full h-full object-cover" alt="歌曲封面" />
            <UIcon v-else name="i-carbon-image" class="w-4 h-4 text-gray-400" />
          </button>
          <UInput v-model="state.music.title" placeholder="歌曲名称（选填）" size="sm" class="flex-1"/>
          <UInput v-model="state.music.artist" placeholder="歌手名称（选填）" size="sm" class="flex-1"/>
          <UButton color="gray" variant="ghost" size="sm" icon="i-carbon-close" title="移除音频" @click="clearLocalAudio"/>
          <input ref="musicCoverInput" type="file" accept="image/*" class="hidden" @change="uploadMusicCover" />
        </div>
        <div v-if="state.video.value" class="relative group/video">
          <video-preview-iframe v-if="state.video.type === 'bilibili' && state.video.value" :url="state.video.value"/>
          <video-preview v-if="state.video.type === 'online' && state.video.value" :url="state.video.value"/>
          <div class="absolute top-1 right-1 z-10 w-6 h-6 rounded-full bg-black/50 text-white flex items-center justify-center opacity-100 md:opacity-0 md:group-hover/video:opacity-100 transition-opacity cursor-pointer" title="移除视频" @click="clearVideo">
            <UIcon name="i-weui-close-outlined" class="w-3.5 h-3.5"/>
          </div>
        </div>
        <external-url-preview :favicon="state.externalFavicon" :title="state.externalTitle" :url="state.externalUrl"/>
      </div>

      <!-- 附件上传：点击 + 直接选文件；链接模式为一体化输入组（输入框+添加+切换） -->
      <div class="px-4 pb-4">
        <div class="flex items-end gap-1.5">
          <div v-if="linkMode" class="flex-1 flex items-center gap-0.5 bg-gray-100 dark:bg-gray-800 rounded-lg pl-3 pr-1.5 h-10">
            <UInput
              v-model="imgUrlToAdd"
              placeholder="粘贴图片链接，按 Enter 添加"
              size="sm"
              variant="none"
              class="flex-1"
              :ui="{
                base: '!bg-transparent !shadow-none !ring-0 focus:!ring-0',
                wrapper: '!bg-transparent !shadow-none !ring-0'
              }"
              @keyup.enter="addImgFromUrl"
            />
            <button class="group/transfer p-1.5 rounded-md flex items-center justify-center text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors" title="返回上传" @click="toggleLinkMode">
              <UIcon name="i-weui-transfer2-outlined" class="w-5 h-5 block group-hover/transfer:hidden"/>
              <UIcon name="i-weui-transfer2-filled" class="w-5 h-5 hidden group-hover/transfer:block"/>
            </button>
            <button class="p-1.5 rounded-md flex items-center justify-center text-[#07C160] hover:text-[#06AD56] transition-colors" title="添加图片" @click="addImgFromUrl">
              <UIcon name="i-weui-add-outlined" class="w-5 h-5 block"/>
            </button>
          </div>
          <template v-else>
            <div class="relative w-20 h-20 bg-gray-100 dark:bg-gray-800 rounded-lg flex items-center justify-center cursor-pointer hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors" title="上传图片、视频或音频" @click="openFileDialog">
              <UIcon name="i-weui-add-outlined" class="w-8 h-8 text-gray-400"/>
              <input ref="fileInput" type="file" accept="image/*,video/*,audio/*" multiple class="hidden" @change="uploadFiles"/>
            </div>
            <button class="group/transfer rounded-md text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors" title="添加图片链接" @click="toggleLinkMode">
              <UIcon name="i-weui-transfer2-outlined" class="w-5 h-5 block group-hover/transfer:hidden"/>
              <UIcon name="i-weui-transfer2-filled" class="w-5 h-5 hidden group-hover/transfer:block"/>
            </button>
          </template>
        </div>
        <div v-if="isUploading" class="mt-2 max-w-xs space-y-1">
          <div class="flex justify-between text-xs text-gray-500 dark:text-gray-400">
            <span class="truncate">{{ uploadFilename }}</span>
            <span class="flex-shrink-0 ml-2">{{ uploadCurrent }}/{{ uploadTotal }}</span>
          </div>
          <UProgress :value="uploadProgress" size="sm"/>
        </div>
      </div>

      <!-- 在线功能按钮组 -->
      <div class="px-4 pb-4 flex flex-wrap gap-2 relative">
        <UButton color="gray" variant="ghost" size="sm" @click="toggleEmoji" title="表情">
          <UIcon :name="emojiShow ? 'i-weui-keyboard-outlined' : 'i-weui-sticker-outlined'" class="w-5 h-5"/>
        </UButton>
        <!-- 表情面板 - 在按钮下方展示 -->
        <div v-if="emojiShow" class="absolute top-full left-0 mt-2 z-50 w-full">
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-100 dark:border-gray-700 overflow-hidden h-[190px]">
            <Emoji @selected="emojiSelected" @close="emojiShow=false" class="h-full"/>
          </div>
        </div>
        <UButton color="gray" variant="ghost" size="sm" @click="openMusicSlideover" title="音乐">
          <UIcon name="i-carbon-music" class="w-5 h-5"/>
        </UButton>
        <UButton color="gray" variant="ghost" size="sm" @click="openVideoSlideover" title="视频">
          <UIcon name="i-carbon-video-player" class="w-5 h-5"/>
        </UButton>
        <UButton color="gray" variant="ghost" size="sm" @click="openLinkSlideover" title="链接">
          <UIcon name="i-carbon-link" class="w-5 h-5"/>
        </UButton>
      </div>
    </div>

    <div class="bg-white dark:bg-gray-800 rounded-lg overflow-hidden">
      <div class="divide-y divide-gray-100 dark:divide-gray-700">
        <!-- 添加标签 -->
        <div class="px-4 py-3 flex items-center justify-between cursor-pointer hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors" @click="openTagSlideover">
          <div class="flex items-center gap-2">
            <UIcon name="i-weui-tag-outlined" class="w-5 h-5 text-gray-500"/>
            <span class="text-gray-700 dark:text-gray-300">标签</span>
          </div>
          <div class="flex items-center space-x-2">
            <span class="text-gray-500 dark:text-gray-400 text-sm">{{ selectedLabel.length ? `已选${selectedLabel.length}个` : '未添加' }}</span>
            <UIcon name="i-heroicons-chevron-right" class="w-4 h-4 text-gray-400"/>
          </div>
        </div>

        <!-- 所在位置 -->
        <div class="px-4 py-3 flex items-center justify-between cursor-pointer hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors" @click="openLocationSlideover">
          <div class="flex items-center gap-2">
            <UIcon name="i-weui-location-outlined" class="w-5 h-5 text-gray-500"/>
            <span class="text-gray-700 dark:text-gray-300">定位</span>
          </div>
          <div class="flex items-center space-x-2">
            <span class="text-gray-500 dark:text-gray-400 text-sm">{{ state.location ? locationLabel : '未设置' }}</span>
            <UIcon name="i-heroicons-chevron-right" class="w-4 h-4 text-gray-400"/>
          </div>
        </div>

        <!-- 权限设置 -->
        <div class="px-4 py-3 flex items-center justify-between cursor-pointer hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors" @click="openPermissionSlideover">
          <div class="flex items-center gap-2">
            <UIcon name="i-weui-me-outlined" class="w-5 h-5 text-gray-500"/>
            <span class="text-gray-700 dark:text-gray-300">谁可以看</span>
          </div>
          <div class="flex items-center space-x-2">
            <span class="text-gray-500 dark:text-gray-400 text-sm">{{ state.showType ? '所有人可见' : '仅自己可见' }}</span>
            <UIcon name="i-heroicons-chevron-right" class="w-4 h-4 text-gray-400"/>
          </div>
        </div>

        <!-- 更多设置 -->
        <div class="px-4 py-3 flex items-center justify-between cursor-pointer hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors" @click="openPublishSlideover">
          <div class="flex items-center gap-2">
            <UIcon name="i-weui-more-outlined" class="w-5 h-5 text-gray-500"/>
            <span class="text-gray-700 dark:text-gray-300">更多</span>
          </div>
          <div class="flex items-center space-x-2">
            <span class="text-gray-500 dark:text-gray-400 text-sm">默认</span>
            <UIcon name="i-heroicons-chevron-right" class="w-4 h-4 text-gray-400"/>
          </div>
        </div>
      </div>
    </div>

    <UploadVideo
      v-model:video="state.video"
      v-model:open="isVideoSlideoverOpen"
      @confirm="handleVideoConfirm"
    />

    <Music
      v-model:id="state.music.id"
      v-model:server="state.music.server"
      v-model:type="state.music.type"
      v-model:api="state.music.api"
      v-model:title="state.music.title"
      v-model:artist="state.music.artist"
      v-model:lyrics="state.music.lyrics"
      v-model:cover="state.music.cover"
      v-model:open="isMusicSlideoverOpen"
      @confirm="handleMusicConfirm"
    />

    <ExternalUrl
      v-model:url="state.externalUrl"
      v-model:title="state.externalTitle"
      v-model:favicon="state.externalFavicon"
      v-model:open="isLinkSlideoverOpen"
      @confirm="handleExternalUrlConfirm"
    />

    <!-- 权限设置 Slideover -->
    <USlideover v-model="isPermissionSlideoverOpen" :ui="{ width: 'w-full max-w-md' }">
      <div class="p-4 space-y-4 h-full flex flex-col">
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-medium">权限设置</h3>
          <UButton color="gray" variant="ghost" icon="i-heroicons-x-mark" @click="isPermissionSlideoverOpen = false"/>
        </div>

        <div class="space-y-4 flex-1">
          <!-- 可见性 -->
          <div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-4">
            <div class="flex items-center justify-between mb-3">
              <div class="flex items-center gap-2">
                <UIcon name="i-weui-me-outlined" class="w-5 h-5 text-gray-500"/>
                <span class="text-gray-700 dark:text-gray-300 font-medium">谁可以看</span>
              </div>
              <UToggle v-model="state.showType" color="primary"/>
            </div>
            <p class="text-sm text-gray-500">{{ state.showType ? '所有人都可以看到你的动态' : '只有你自己可以看到这条动态' }}</p>
          </div>
        </div>

        <UButton color="primary" block @click="isPermissionSlideoverOpen = false">完成</UButton>
      </div>
    </USlideover>

    <!-- 更多设置 Slideover -->
    <USlideover v-model="isPublishSlideoverOpen" :ui="{ width: 'w-full max-w-md' }">
      <div class="p-4 space-y-4 h-full flex flex-col">
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-medium">更多设置</h3>
          <UButton color="gray" variant="ghost" icon="i-heroicons-x-mark" @click="isPublishSlideoverOpen = false"/>
        </div>

        <div class="space-y-4 flex-1">
          <!-- 自定义时间 -->
          <div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-4">
            <div class="flex items-center gap-2 mb-3">
              <UIcon name="i-carbon-calendar" class="w-5 h-5 text-gray-500"/>
              <span class="text-gray-700 dark:text-gray-300 font-medium">自定义时间</span>
            </div>
            <DatePicker
              v-model="state.createdAt"
              mode="datetime"
              is24hr
              :time-accuracy="2"
              :rules="{ seconds: 0 }"
            />
            <p class="text-xs text-gray-500 mt-2">不设置则使用当前时间</p>
          </div>

          <!-- 置顶设置 -->
          <div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-4">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <UIcon name="i-carbon-pin" class="w-5 h-5 text-gray-500"/>
                <span class="text-gray-700 dark:text-gray-300 font-medium">置顶动态</span>
              </div>
              <UToggle v-model="state.pinned" color="primary"/>
            </div>
          </div>
        </div>

        <UButton color="primary" block @click="isPublishSlideoverOpen = false">完成</UButton>
      </div>
    </USlideover>

    <!-- 标签 Slideover -->
    <USlideover v-model="isTagSlideoverOpen" :ui="{ width: 'w-full max-w-md' }">
      <div class="p-4 space-y-4 h-full flex flex-col">
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-medium">添加标签</h3>
          <UButton color="gray" variant="ghost" icon="i-heroicons-x-mark" @click="isTagSlideoverOpen = false"/>
        </div>

        <div class="space-y-4 flex-1 overflow-auto">
          <div class="p-1">
            <UInput 
              v-model="newTag" 
              placeholder="输入标签，按 Enter 确认" 
              size="md"
              @keyup.enter="addTag"
            />
          </div>

          <div v-if="selectedLabel.length" class="space-y-2">
            <p class="text-sm text-gray-500">已选择的标签</p>
            <div class="flex flex-wrap gap-2">
              <UBadge 
                v-for="(tag,index) in selectedLabel" 
                :key="index" 
                size="sm" 
                color="blue" 
                variant="soft"
                class="cursor-pointer hover:bg-blue-200 dark:hover:bg-blue-600 transition-colors flex items-center gap-1"
              >
                {{ tag }}
                <UIcon name="i-carbon-close" class="w-3 h-3" @click.stop="removeTag(index)"/>
              </UBadge>
            </div>
          </div>

          <div v-if="existTags.length" class="space-y-2">
            <p class="text-sm text-gray-500">常用标签</p>
            <div class="flex flex-wrap gap-2">
              <UBadge 
                v-for="(tag,index) in existTags" 
                :key="index" 
                size="sm" 
                color="gray" 
                variant="soft"
                class="cursor-pointer hover:bg-gray-200 dark:hover:bg-gray-600 transition-colors"
                :class="{ 'opacity-50': selectedLabel.includes(tag) }"
                @click="clickTag(tag)"
              >
                {{ tag }}
              </UBadge>
            </div>
          </div>
        </div>

        <UButton color="primary" block @click="isTagSlideoverOpen = false">完成</UButton>
      </div>
    </USlideover>

    <!-- 位置 Slideover -->
    <USlideover v-model="isLocationSlideoverOpen" :ui="{ width: 'w-full max-w-md' }">
      <div class="p-4 space-y-4 h-full flex flex-col">
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-medium">所在位置</h3>
          <UButton color="gray" variant="ghost" icon="i-heroicons-x-mark" @click="isLocationSlideoverOpen = false"/>
        </div>

        <div class="space-y-4 flex-1">
          <UInput
            v-model="state.location"
            placeholder="例如：北京 朝阳区 三里屯"
            size="md"
          />
          <p class="text-xs text-gray-500">多个位置用空格分隔，显示时会用"·"连接</p>

          <div v-if="state.location" class="p-3 bg-gray-50 dark:bg-gray-800 rounded-lg">
            <p class="text-sm text-gray-600">预览：{{ locationLabel }}</p>
          </div>
        </div>

        <UButton color="primary" block @click="isLocationSlideoverOpen = false">完成</UButton>
      </div>
    </USlideover>

  </div>
</template>

<script setup lang="ts">
import {useBreakpoints} from '@vueuse/core'
import type {
  ExtDTO,
  MemoVO,
  MetingMusicServer,
  MetingMusicType,
  MusicDTO,
  Video,
  VideoType
} from "~/types";
import {toast} from "vue-sonner";
import Emoji from "~/components/Emoji.vue";
import dayjs from "dayjs";
import { useUpload } from "~/utils";

const props = defineProps<{ id?: number, inDrawer?: boolean }>()
const emit = defineEmits(['success', 'close'])

const focusMode = inject<Ref<boolean>>('focusMode', ref(false))
const titleClass = computed(() => (props.inDrawer || focusMode.value) ? '' : 'md:hidden')
const defaultState = {
  id: props.id || 0,
  createdAt: '' as string,
  title: "",
  content: "",
  ext: "",
  pinned: false,
  showType: true,
  location: "",
  externalFavicon: "",
  externalTitle: "",
  externalUrl: "",
  imgs: "",
  music: {
    id: '',
    api: 'https://api.i-meto.com/meting/api?server=:server&type=:type&id=:id&r=:r',
    server: 'netease' as MetingMusicServer,
    type: 'song' as MetingMusicType,
    title: '',
    artist: '',
    lyrics: '',
    cover: ''
  },
  video: {
    type: 'bilibili' as VideoType,
    value: ""
  },
  tags: Array<string>(),
}
const selectedTags = ref<Array<string>>([])
const selectedLabel = computed({
  get:()=>selectedTags.value,
  set:(labels:Array<string>)=>{
    const tempLabels = Array<string>()
    labels.map(label=>{
      // @ts-ignore
      if(typeof  label !== 'string'){
        // @ts-ignore
        label = label.label
      }
      tempLabels.push(label)
      if(!existTags.value.includes(label)){
        existTags.value.push(label)
      }
    })
    selectedTags.value = [...tempLabels]
  }
})
const state = reactive({
  ...defaultState
})
const existTags = ref<string[]>([])

const reset = () => {
  Object.assign(state, defaultState)
  selectedTags.value = []
  linkMode.value = false
  imgUrlToAdd.value = ''
}

const clearContent = () => {
  state.content = ''
}

const locationLabel = computed(() => {
  return state.location.split(" ").join(" · ")
})

const hasContent = computed(() => {
  return !!(
    state.title.trim() ||
    state.content.trim() ||
    state.imgs.trim() ||
    state.externalUrl.trim() ||
    (state.music.id && state.music.type && state.music.server) ||
    state.video.value ||
    state.location.trim() ||
    selectedLabel.value.length > 0
  )
})

const imgList = computed(() => {
  return (state.imgs || '').split(',').filter(Boolean)
})

const isPermissionSlideoverOpen = ref(false)
const isPublishSlideoverOpen = ref(false)
const isTagSlideoverOpen = ref(false)
const isLocationSlideoverOpen = ref(false)
const isVideoSlideoverOpen = ref(false)
const isMusicSlideoverOpen = ref(false)
const isLinkSlideoverOpen = ref(false)

const openPermissionSlideover = () => {
  isPermissionSlideoverOpen.value = true
}

const openPublishSlideover = () => {
  isPublishSlideoverOpen.value = true
}

const openTagSlideover = () => {
  isTagSlideoverOpen.value = true
}

const openLocationSlideover = () => {
  isLocationSlideoverOpen.value = true
}

const openVideoSlideover = () => {
  isVideoSlideoverOpen.value = true
}

const openMusicSlideover = () => {
  isMusicSlideoverOpen.value = true
}

const openLinkSlideover = () => {
  isLinkSlideoverOpen.value = true
}

// Slideover 组件回调函数
const handleVideoConfirm = (video: Video) => {
  if (video.value) {
    state.video = video
    toast.success(`已添加${video.type === 'bilibili' ? 'B站' : ''}视频`)
  } else {
    state.video = { type: 'bilibili', value: '' }
  }
}

const handleMusicConfirm = (music: MusicDTO) => {
  if (music.id) {
    state.music = {
      id: music.id,
      server: music.server || 'netease',
      type: music.type || 'song',
      api: music.api || 'https://api.i-meto.com/meting/api?server=:server&type=:type&id=:id&r=:r',
      title: music.title || '',
      artist: music.artist || '',
      lyrics: music.lyrics || '',
      cover: music.cover || ''
    }
    toast.success("已添加音乐")
  } else {
    state.music = { ...defaultState.music }
  }
}

const handleExternalUrlConfirm = ({ url, title, favicon }: { url: string, title: string, favicon: string }) => {
  state.externalUrl = url
  state.externalTitle = title
  state.externalFavicon = favicon
  if (url) {
    toast.success("已添加链接")
  }
}

// 附件上传相关
const fileInput = ref<HTMLInputElement | null>(null)
const linkMode = ref(false)

const isUploading = ref(false)
const uploadProgress = ref(0)
const uploadFilename = ref('')
const uploadTotal = ref(0)
const uploadCurrent = ref(0)
const imgUrlToAdd = ref('')

const openFileDialog = () => {
  fileInput.value?.click()
}

const toggleLinkMode = () => {
  linkMode.value = !linkMode.value
  if (!linkMode.value) imgUrlToAdd.value = ''
}

const filesToFileList = (files: File[]): FileList => {
  const dataTransfer = new DataTransfer()
  files.forEach(file => dataTransfer.items.add(file))
  return dataTransfer.files
}

const uploadFiles = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const files = target.files
  if (!files || files.length === 0) return
  await uploadFileList(Array.from(files))
  target.value = ''
}

// 上传核心：文件选择与粘贴共用
const uploadFileList = async (fileArray: File[]) => {
  const imageFiles = fileArray.filter(file => file.type.startsWith('image/'))
  const videoFiles = fileArray.filter(file => file.type.startsWith('video/'))
  const audioFiles = fileArray.filter(file => file.type.startsWith('audio/'))

  if (imageFiles.length === 0 && videoFiles.length === 0 && audioFiles.length === 0) {
    toast.error("不支持的文件类型")
    return
  }

  isUploading.value = true
  try {
    if (imageFiles.length > 0) {
      const result = await useUpload(filesToFileList(imageFiles), (totalCount, currentCount, name, progress) => {
        uploadProgress.value = Math.round(progress * 100)
        uploadFilename.value = name
        uploadTotal.value = totalCount
        uploadCurrent.value = currentCount
      })
      if (result && result.length) {
        toast.success(`成功上传 ${result.length} 张图片`)
        state.imgs = [...imgList.value, ...result].filter(Boolean).join(',')
      }
    }

    if (videoFiles.length > 0) {
      const result = await useUpload(filesToFileList(videoFiles), (totalCount, currentCount, name, progress) => {
        uploadProgress.value = Math.round(progress * 100)
        uploadFilename.value = name
      })
      if (result.length) {
        toast.success("视频上传成功")
        state.video = { type: 'online', value: result[0] }
      }
    }

    if (audioFiles.length > 0) {
      const result = await useUpload(filesToFileList(audioFiles), (totalCount, currentCount, name, progress) => {
        uploadProgress.value = Math.round(progress * 100)
        uploadFilename.value = name
      })
      if (result.length) {
        toast.success("音频上传成功")
        state.music = {
          id: result[0],
          api: '',
          server: 'local',
          type: 'song',
          title: '',
          artist: '',
          lyrics: state.music.lyrics || '',
          cover: ''
        }
      }
    }
  } finally {
    isUploading.value = false
    uploadProgress.value = 0
  }
}

// 粘贴上传：在编辑卡片内任意位置粘贴图片/视频/音频文件直接上传
const handlePaste = async (e: ClipboardEvent) => {
  const items = e.clipboardData?.items
  if (!items || items.length === 0) return
  const files: File[] = []
  for (const item of items) {
    if (item.kind === 'file') {
      const f = item.getAsFile()
      if (f) files.push(f)
    }
  }
  const supported = files.filter(f => /^(image|video|audio)\//.test(f.type))
  if (supported.length === 0) return
  e.preventDefault() // 有可上传文件时阻止默认粘贴（如把图片当文本插入）
  await uploadFileList(supported)
}

const addImgFromUrl = () => {
  if (!imgUrlToAdd.value) {
    toast.error("请输入图片URL")
    return
  }
  state.imgs = [state.imgs, imgUrlToAdd.value].filter(Boolean).join(',')
  imgUrlToAdd.value = ''
}

const clearVideo = () => {
  state.video = { type: 'bilibili', value: '' }
}

const clearLocalAudio = () => {
  if (state.music.server === 'local') {
    state.music = {
      id: '',
      api: 'https://api.i-meto.com/meting/api?server=:server&type=:type&id=:id&r=:r',
      server: 'netease',
      type: 'song',
      title: '',
      artist: '',
      lyrics: '',
      cover: ''
    }
  }
}

const musicCoverInput = ref<HTMLInputElement>()

const openMusicCoverDialog = () => {
  musicCoverInput.value?.click()
}

const uploadMusicCover = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return
  if (!file.type.startsWith('image/')) {
    toast.error("只能上传图片文件")
    target.value = ''
    return
  }

  isUploading.value = true
  try {
    const result = await useUpload(filesToFileList([file]))
    if (result?.length) {
      state.music.cover = result[0]
      toast.success("封面上传成功")
    } else {
      toast.error("封面上传失败")
    }
  } catch (error) {
    toast.error(`封面上传失败: ${error}`)
  } finally {
    isUploading.value = false
    target.value = ''
  }
}

const handleDragImage = (imgs: string[]) => {
  state.imgs = imgs.filter(Boolean).join(",")
}

const handleRemoveImage = (img: string) => {
  state.imgs = state.imgs
    .split(",")
    .filter(item => item && item != img)
    .join(",")
}

const loadTags = async () => {
  const res = await useMyFetch<{
    tags: { name: string; count: number }[]
  }>("/tag/list")
  existTags.value = (res.tags || []).map(t => t.name)
}

const emojiShow = ref(false)
const newTag = ref('')

const isSmallScreen = useBreakpoints({ sm: 640 }).smaller('sm')

const toggleEmoji = () => {
  emojiShow.value = !emojiShow.value
}

const addTag = () => {
  const tag = newTag.value.trim()
  if (tag && !selectedLabel.value.includes(tag)) {
    selectedLabel.value.push(tag)
    if (!existTags.value.includes(tag)) {
      existTags.value.push(tag)
    }
    newTag.value = ''
  }
}

const removeTag = (index: number) => {
  selectedLabel.value.splice(index, 1)
}
const emojiSelected = (emoji: string) => {
  state.content = state.content + emoji
}

const clickTag = (tag: string) => {
  if (!selectedLabel.value.includes(tag)){
    selectedLabel.value.push(tag)
  }
}

const router = useRouter();

const goBack = () => {
  if (props.inDrawer) {
    emit('close');
  } else {
    if (window.history.length > 1) {
      router.back();
    } else {
      navigateTo("/");
    }
  }
};

onMounted(async () => {
  if (state.id > 0) {
    const res = await useMyFetch<MemoVO>('/memo/get?id=' + state.id)
    Object.assign(state, res)
    state.showType = res.showType === 1
    const ext = JSON.parse(res.ext) as ExtDTO
    Object.assign(state.music, ext.music)
    Object.assign(state.video, ext.video)
    selectedLabel.value = res.tags ? res.tags.substring(0,res.tags.length-1).split(',') : []
    state.createdAt = dayjs(res.createdAt).format()
  }
  await loadTags()
})

const saveMemo = async () => {
  await useMyFetch('/memo/save', {
    id: state.id,
    title: state.title,
    content: state.content,
    ext: {
      music: state.music.id ? state.music : {},
      video: state.video.value ? state.video : {},
    },
    pinned: state.pinned,
    showType: state.showType ? 1 : 0,
    externalFavicon: state.externalUrl ? state.externalFavicon : "",
    externalTitle: state.externalTitle,
    externalUrl: state.externalUrl,
    imgs: state.imgs.split(",").filter(Boolean),
    location: state.location,
    tags: selectedLabel.value,
    createdAt: state.createdAt || dayjs().format(),
  })
  toast.success("保存成功!")

  if (props.inDrawer) {
    emit('success')
  } else {
    await navigateTo('/')
  }
}

</script>

<style scoped>

</style>

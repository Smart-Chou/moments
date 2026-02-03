<template>
  <div class="px-4 space-y-4 bg-gray-50 dark:bg-gray-900 min-h-screen">
    <!-- 顶部导航 -->
    <div class="flex justify-between items-center pt-4 text-gray-600">
      <div class="flex items-center" title="返回">
        <UIcon @click="goBack" name="i-carbon-chevron-left" class="w-5 h-5 cursor-pointer mr-4"/>
        <span v-if="props.inDrawer || $route.path==='/new'">添加内容</span>
        <span v-else>编辑内容</span>
      </div>
      <UButton @click="saveMemo" :disabled="!hasContent">发表</UButton>
    </div>

    <!-- 输入区 + 附件预览 + 上传按钮 + 功能按钮 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl overflow-visible">
      <div class="p-4 relative">
        <div v-if="state.content" class="absolute right-4 top-4 z-10">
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
        <douban-book-preview :book="doubanData" v-if="doubanType === 'book' && doubanData&& doubanData.title"/>
        <douban-movie-preview :movie="doubanData" v-if="doubanType === 'movie' && doubanData&& doubanData.title"/>
        <video-preview-iframe v-if="['bilibili', 'youtube'].includes(state.video.type) && state.video.value" :url="state.video.value"/>
        <video-preview v-if="state.video.type === 'online' && state.video.value" :url="state.video.value"/>
        <external-url-preview :favicon="state.externalFavicon" :title="state.externalTitle" :url="state.externalUrl"/>
      </div>

      <!-- 附件上传 -->
      <div class="px-4 pb-4">
        <div @click="isAttachmentSlideoverOpen = true" class="w-20 h-20 bg-gray-100 dark:bg-gray-800 rounded-lg flex flex-col items-center justify-center cursor-pointer hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors relative">
          <UIcon name="i-weui-add-outlined" class="w-8 h-8 text-gray-400"/>
        </div>
      </div>

      <!-- 在线功能按钮组 -->
      <div class="px-4 pb-4 flex flex-wrap gap-2 relative">
        <UButton color="gray" variant="ghost" size="sm" @click="toggleEmoji" title="表情">
          <UIcon :name="emojiShow ? 'weui-keyboard-outlined' : 'i-weui-sticker-outlined'" class="w-5 h-5 text-[#9fc84a]"/>
        </UButton>
        <!-- 表情面板 - 在按钮下方展示 -->
        <div v-if="emojiShow" class="absolute top-full left-0 mt-2 z-50 w-full">
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-100 dark:border-gray-700 overflow-hidden h-[190px]">
            <Emoji @selected="emojiSelected" @close="emojiShow=false" class="h-full"/>
          </div>
        </div>
        <UButton color="gray" variant="ghost" size="sm" @click="openVideoSlideover" title="视频">
          <UIcon name="i-carbon-video-player" class="w-5 h-5"/>
        </UButton>
        <UButton color="gray" variant="ghost" size="sm" @click="openMusicSlideover" title="音乐">
          <UIcon name="i-carbon-music" class="w-5 h-5"/>
        </UButton>
        <UButton color="gray" variant="ghost" size="sm" @click="openDoubanSlideover" title="豆瓣">
          <svg class="w-5 h-5" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
            <path d="M15.2735 15H5V7H19V15H17.3764L16.0767 19H21V21H3V19H7.6123L6.8 16.5L8.70211 15.882L9.71522 19H13.9738L15.2735 15ZM3.5 3H20.5V5H3.5V3ZM7 9V13H17V9H7Z"/>
          </svg>
        </UButton>
        <UButton color="gray" variant="ghost" size="sm" @click="openLinkSlideover" title="链接">
          <UIcon name="i-carbon-link" class="w-5 h-5"/>
        </UButton>
        <UButton v-if="aiConfig.enableAI" color="gray" variant="ghost" size="sm" @click="isAISlideoverOpen = true" title="AI润文">
          <UIcon name="i-heroicons-sparkles" class="w-5 h-5 text-purple-500"/>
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
            <span class="text-gray-700 dark:text-gray-300">其他</span>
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
      v-model:open="isMusicSlideoverOpen"
      @confirm="handleMusicConfirm"
    />

    <DoubanEdit
      v-model:type="doubanType"
      v-model:data="doubanData"
      v-model:open="isDoubanSlideoverOpen"
      @confirm="handleDoubanConfirm"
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
          <UInput 
            v-model="newTag" 
            placeholder="输入标签，按 Enter 确认" 
            size="md"
            @keyup.enter="addTag"
          />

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

    <!-- 附件上传 Slideover -->
    <USlideover v-model="isAttachmentSlideoverOpen" :ui="{ width: 'w-full max-w-md' }">
      <div class="p-4 space-y-4 h-full flex flex-col">
        <!-- 标题栏 -->
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-medium">上传附件</h3>
          <UIcon name="i-carbon-close" class="w-5 h-5 cursor-pointer" @click="isAttachmentSlideoverOpen = false"/>
        </div>

        <div class="flex-1 overflow-y-auto p-4 space-y-4">
          <!-- 上传区域 -->
          <div class="border-2 border-dashed border-gray-300 dark:border-gray-600 rounded-lg p-6 text-center hover:border-blue-400 dark:hover:border-blue-500 transition-colors duration-200">
            <UIcon name="i-carbon-cloud-upload" class="w-12 h-12 text-gray-400 dark:text-gray-500 mx-auto mb-3 cursor-pointer hover:text-blue-500 transition-colors duration-200" @click="openFileDialog" />
            <div class="text-sm text-gray-600 dark:text-gray-300 mb-2">
              拖拽文件到此处或
              <label class="text-blue-500 dark:text-blue-400 cursor-pointer hover:underline">
                点击上传
                <input ref="fileInput" type="file" accept="image/*,video/*,audio/*" multiple @change="uploadFiles" class="hidden" />
              </label>
            </div>
            <p class="text-xs text-gray-400 dark:text-gray-500">支持图片、视频、音频</p>
          </div>

          <!-- 上传进度 -->
          <div v-if="isUploading" class="space-y-2">
            <div class="flex justify-between text-sm">
              <span class="text-gray-600 dark:text-gray-300">{{ uploadFilename }}</span>
              <span class="text-gray-500 dark:text-gray-400">{{ uploadCurrent }}/{{ uploadTotal }}</span>
            </div>
            <UProgress :value="uploadProgress" size="sm" />
          </div>

          <!-- 已添加图片列表 -->
          <div v-if="imgList.length > 0" class="space-y-2">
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

          <!-- 在线视频 -->
          <div v-if="state.video.value && state.video.type === 'online'" class="p-3 bg-green-50 dark:bg-green-900/20 rounded-lg">
            <div class="flex items-center gap-2">
              <UIcon name="i-carbon-video-player" class="w-5 h-5 text-green-500"/>
              <span class="text-sm text-green-700 dark:text-green-300 truncate flex-1">视频: {{ state.video.value }}</span>
              <UIcon name="i-carbon-close" class="w-5 h-5 text-gray-400 cursor-pointer" @click="clearVideo"/>
            </div>
          </div>

          <!-- 本地音频 -->
          <div v-if="uploadedAudioUrl || (state.music.server === 'local' && state.music.id)" class="space-y-3">
            <div class="p-3 bg-green-50 dark:bg-green-900/20 rounded-lg">
              <div class="flex items-center gap-2">
                <UIcon name="i-carbon-music" class="w-5 h-5 text-green-500"/>
                <span class="text-sm text-green-700 dark:text-green-300 truncate flex-1">音频已添加</span>
                <UIcon name="i-carbon-close" class="w-5 h-5 text-gray-400 cursor-pointer" @click="clearLocalAudio"/>
              </div>
            </div>
            <UInput v-model="musicTitle" placeholder="歌曲名称（选填）" size="sm" />
            <UInput v-model="musicArtist" placeholder="歌手名称（选填）" size="sm" />
          </div>

          <!-- 图片URL输入 -->
          <div class="space-y-2">
            <label class="text-sm text-gray-600 dark:text-gray-300">添加图片链接</label>
            <div class="flex gap-2">
              <UInput v-model="imgUrlToAdd" placeholder="输入图片URL" class="flex-1" size="sm" />
              <UButton @click="addImgFromUrl" size="sm" color="primary">
                <UIcon name="i-carbon-add" class="w-4 h-4" />
              </UButton>
            </div>
          </div>
        </div>

        <!-- 底部按钮 -->
        <div class="flex gap-2">
          <UButton @click="confirmAttachments" color="primary" class="flex-1 justify-center">确定</UButton>
          <UButton color="white" @click="clearAllAttachments">清空</UButton>
        </div>
      </div>
    </USlideover>

    <!-- AI润文 Slideover -->
    <USlideover v-model="isAISlideoverOpen" :ui="{ width: 'w-full max-w-lg' }">
      <div class="h-full flex flex-col">
        <div class="flex items-center justify-between p-4 border-b border-gray-100 dark:border-gray-700">
          <h3 class="text-lg font-medium flex items-center gap-2">
            <UIcon name="i-heroicons-sparkles" class="w-5 h-5 text-purple-500"/>
            AI润文
          </h3>
          <div class="flex items-center gap-2">
            <UButton v-if="aiChatRef?.messages?.length > 0" color="gray" variant="ghost" size="xs" @click="aiChatRef?.clearHistory">
              <UIcon name="i-weui-delete-outlined" class="w-4 h-4 mr-1"/>
              清空
            </UButton>
            <UButton v-if="aiChatRef?.lastAIResponse" color="green" variant="soft" size="xs" @click="applyAIContentFromChat">
              <UIcon name="i-weui-done-filled" class="w-4 h-4 mr-1"/>
              应用
            </UButton>
            <UIcon name="i-carbon-close" class="w-5 h-5 cursor-pointer ml-2" @click="isAISlideoverOpen = false"/>
          </div>
        </div>
        <div class="flex-1 overflow-hidden">
          <AIChat 
            ref="aiChatRef"
            :content="state.content" 
            :embedded="true"
            @close="isAISlideoverOpen = false" 
            @applyContent="applyAIContent"
          />
        </div>
      </div>
    </USlideover>
  </div>
</template>

<script setup lang="ts">
import {useBreakpoints} from '@vueuse/core'
import type {
  DoubanBook,
  DoubanMovie,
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
import AIChat from "~/components/AIChat.vue";
import dayjs from "dayjs";
import { useUpload } from "~/utils";

const doubanType = ref<'book' | 'movie'>('book')
const doubanData = ref<DoubanBook | DoubanMovie>({})
const props = defineProps<{ id?: number, inDrawer?: boolean }>()
const emit = defineEmits(['success', 'close'])
const defaultState = {
  id: props.id || 0,
  createdAt: '' as string,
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
    artist: ''
  },
  video: {
    type: 'youtube' as VideoType,
    value: ""
  },
  doubanBook: {} as DoubanBook,
  doubanMovie: {} as DoubanMovie,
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
  doubanData.value = {}
  doubanType.value = 'book'
  selectedTags.value = []
  uploadedAudioUrl.value = ''
  musicTitle.value = ''
  musicArtist.value = ''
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
    state.content.trim() ||
    state.imgs.trim() ||
    state.externalUrl.trim() ||
    (state.music.id && state.music.type && state.music.server) ||
    state.video.value ||
    (doubanData.value && doubanData.value.title) ||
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
const isDoubanSlideoverOpen = ref(false)
const isLinkSlideoverOpen = ref(false)
const isAttachmentSlideoverOpen = ref(false)
const isAISlideoverOpen = ref(false)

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

const openDoubanSlideover = () => {
  isDoubanSlideoverOpen.value = true
}

const openLinkSlideover = () => {
  isLinkSlideoverOpen.value = true
}

// Slideover 组件回调函数
const handleVideoConfirm = (video: Video) => {
  if (video.value) {
    state.video = video
    toast.success(`已添加${video.type === 'bilibili' ? 'B站' : video.type === 'youtube' ? 'Youtube' : ''}视频`)
  } else {
    state.video = { type: 'youtube', value: '' }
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
      artist: music.artist || ''
    }
    toast.success("已添加音乐")
  } else {
    state.music = { ...defaultState.music }
  }
}

const handleDoubanConfirm = ({ type, data }: { type: 'book' | 'movie', data: DoubanBook | DoubanMovie }) => {
  doubanType.value = type
  doubanData.value = data
  if (data.title) {
    toast.success("已添加豆瓣信息")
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

const isUploading = ref(false)
const uploadProgress = ref(0)
const uploadFilename = ref('')
const uploadTotal = ref(0)
const uploadCurrent = ref(0)
const imgUrlToAdd = ref('')
const uploadedAudioUrl = ref('')
const musicTitle = ref('')
const musicArtist = ref('')

const openFileDialog = () => {
  fileInput.value?.click()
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

  const fileArray = Array.from(files)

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
        uploadedAudioUrl.value = result[0]
      }
    }
  } finally {
    isUploading.value = false
    uploadProgress.value = 0
    target.value = ''
  }
}

const addImgFromUrl = () => {
  if (!imgUrlToAdd.value) {
    toast.error("请输入图片URL")
    return
  }
  state.imgs = [state.imgs, imgUrlToAdd.value].filter(Boolean).join(',')
  imgUrlToAdd.value = ''
}

const removeImg = (index: number) => {
  const imgsArr = state.imgs.split(',').filter(Boolean)
  imgsArr.splice(index, 1)
  state.imgs = imgsArr.join(',')
}

const clearVideo = () => {
  state.video = { type: 'youtube', value: '' }
}

const clearLocalAudio = () => {
  uploadedAudioUrl.value = ''
  musicTitle.value = ''
  musicArtist.value = ''
  if (state.music.server === 'local') {
    state.music = {
      id: '',
      api: 'https://api.i-meto.com/meting/api?server=:server&type=:type&id=:id&r=:r',
      server: 'netease',
      type: 'song',
      title: '',
      artist: ''
    }
  }
}

const confirmAttachments = () => {
  // 如果有上传的本地音频，更新state.music
  if (uploadedAudioUrl.value) {
    state.music = {
      id: uploadedAudioUrl.value,
      api: '',
      server: 'local',
      type: 'song',
      title: musicTitle.value,
      artist: musicArtist.value
    }
  }
  isAttachmentSlideoverOpen.value = false
  toast.success("附件已保存")
}

const clearAllAttachments = () => {
  state.imgs = ''
  state.video = { type: 'youtube', value: '' }
  clearLocalAudio()
  isAttachmentSlideoverOpen.value = false
}

// 外部链接相关 - 用于附件上传中的链接输入
const externalUrlInput = ref('')
const externalTitleInput = ref('')
const externalFaviconInput = ref('')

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
    tags: string[]
  }>("/tag/list")
  existTags.value = res.tags || []
}

const emojiShow = ref(false)
const newTag = ref('')
const aiConfig = ref({enableAI: false})
const showAIChat = ref(false)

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
  // 加载AI配置
  const config = await useMyFetch<any>('/sysConfig/get')
  if (config) {
    aiConfig.value = {enableAI: config.enableAI || false}
  }
  
  if (state.id > 0) {
    const res = await useMyFetch<MemoVO>('/memo/get?id=' + state.id)
    Object.assign(state, res)
    state.showType = res.showType === 1
    const ext = JSON.parse(res.ext) as ExtDTO
    Object.assign(state.music, ext.music)
    Object.assign(state.video, ext.video)
    doubanType.value = ext.doubanBook && ext.doubanBook.title ? 'book' : 'movie'
    doubanData.value = doubanType.value === 'book' ? ext.doubanBook : ext.doubanMovie
    selectedLabel.value = res.tags ? res.tags.substring(0,res.tags.length-1).split(',') : []
    state.createdAt = dayjs(res.createdAt).format()
    
    externalUrlInput.value = state.externalUrl
    externalTitleInput.value = state.externalTitle
    externalFaviconInput.value = state.externalFavicon

    if (state.music.server === 'local' && state.music.id) {
      uploadedAudioUrl.value = state.music.id
      musicTitle.value = state.music.title || ''
      musicArtist.value = state.music.artist || ''
    }
  }
  await loadTags()
})

const openAIChat = () => {
  showAIChat.value = true;
};

const closeAIChat = () => {
  showAIChat.value = false;
};

const applyAIContent = (content: string) => {
  state.content = content;
  toast.success("已应用AI润文内容");
};

const applyAIContentFromChat = () => {
  if (aiChatRef.value?.lastAIResponse) {
    state.content = aiChatRef.value.lastAIResponse;
    toast.success("已应用AI润文内容");
    isAISlideoverOpen.value = false;
  }
};

const aiChatRef = ref<any>(null)

const saveMemo = async () => {
  const doubanKey = doubanType.value === 'book' ? 'doubanBook' : 'doubanMovie'
  await useMyFetch('/memo/save', {
    id: state.id,
    content: state.content,
    ext: {
      music: state.music.id ? state.music : {},
      [doubanKey]: doubanData.value,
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

<template>
  <USlideover v-model="isOpen" :ui="{ width: 'w-full max-w-md' }">
    <div class="h-full flex flex-col">
      <!-- 标题栏 -->
      <div class="flex items-center justify-between p-4 border-b border-gray-100 dark:border-gray-700">
        <h3 class="text-lg font-medium">添加音乐</h3>
        <UButton color="gray" variant="ghost" icon="i-heroicons-x-mark" @click="isOpen = false"/>
      </div>

      <!-- 内容区域 -->
      <div class="flex-1 overflow-y-auto p-4 space-y-4">
        <UTabs :items="items" class="w-full">
          <template #musicID="{ item }">
            <div class="space-y-3 pt-2">
              <UFormGroup label="选择平台" :ui="{label:{base:'font-bold text-sm'}}">
                <template #hint>
                  <div class="text-xs text-gray-400">
                    <ULink class="underline" target="_blank" to="https://github.com/metowolf/MetingJS">MetingJS文档</ULink>
                  </div>
                </template>
                <USelectMenu v-model="server" :options="servers" value-attribute="value" option-attribute="label" placeholder="选择平台" size="sm"/>
              </UFormGroup>

              <UFormGroup label="选择类型" :ui="{label:{base:'font-bold text-sm'}}">
                <USelectMenu v-model="type" :options="types" value-attribute="value" option-attribute="label" placeholder="选择类型" size="sm"/>
              </UFormGroup>

              <UFormGroup label="ID" :ui="{label:{base:'font-bold text-sm'}}">
                <UInput v-model="id" placeholder="输入歌曲ID/播放列表ID/专辑ID" size="sm"/>
              </UFormGroup>
            </div>
          </template>

          <template #musicAPI="{ item }">
            <div class="space-y-3 pt-2">
              <UFormGroup label="API接口地址" :ui="{label:{base:'font-bold text-sm'}}">
                <UInput v-model="api" size="sm"/>
              </UFormGroup>
            </div>
          </template>

          <template #localMusic="{ item }">
            <div class="space-y-3 pt-2">
              <UFormGroup label="选择音频" :ui="{label:{base:'font-bold text-sm'}}">
                <template #hint>
                  <div class="text-xs text-gray-400">支持 MP3、WAV、OGG 等音频格式</div>
                </template>
                <div class="border-2 border-dashed border-gray-300 dark:border-gray-600 rounded-lg p-4 text-center hover:border-blue-400 dark:hover:border-blue-500 transition-colors duration-200">
                  <UIcon name="i-carbon-cloud-upload" class="w-8 h-8 text-gray-400 dark:text-gray-500 mx-auto mb-2 cursor-pointer hover:text-blue-500 transition-colors duration-200" @click="openAudioFileDialog" />
                  <div class="text-sm text-gray-600 dark:text-gray-300 mb-2">
                    拖拽音频到此处或
                    <label class="text-blue-500 dark:text-blue-400 cursor-pointer hover:underline">
                      点击上传
                      <input ref="audioInput" type="file" accept="audio/*" @change="uploadAudio" class="hidden" />
                    </label>
                  </div>
                </div>
              </UFormGroup>

              <div v-if="isLocalAudio" class="space-y-3">
                <UFormGroup label="歌曲名称" :ui="{label:{base:'font-bold text-sm'}}">
                  <template #hint>
                    <div class="text-xs text-gray-400">不填写将显示为"未知名歌曲"</div>
                  </template>
                  <UInput v-model="musicTitle" placeholder="输入歌曲名称" size="sm"/>
                </UFormGroup>

                <UFormGroup label="歌手名称" :ui="{label:{base:'font-bold text-sm'}}">
                  <template #hint>
                    <div class="text-xs text-gray-400">不填写将显示为"未知名歌手"</div>
                  </template>
                  <UInput v-model="musicArtist" placeholder="输入歌手名称" size="sm"/>
                </UFormGroup>

                <UFormGroup label="歌曲封面" :ui="{label:{base:'font-bold text-sm'}}">
                  <template #hint>
                    <div class="text-xs text-gray-400">选填，展示在动态音乐卡片上</div>
                  </template>
                  <div class="flex items-center gap-3">
                    <div class="w-14 h-14 rounded-lg overflow-hidden bg-gray-100 dark:bg-white/10 flex items-center justify-center flex-shrink-0">
                      <img v-if="musicCover" :src="musicCover" class="w-full h-full object-cover" alt="歌曲封面" />
                      <UIcon v-else name="i-carbon-image" class="w-5 h-5 text-gray-400" />
                    </div>
                    <div class="flex flex-col items-start gap-1">
                      <UButton size="xs" color="gray" variant="soft" :loading="uploadingCover" @click="openCoverFileDialog">上传封面</UButton>
                      <UButton v-if="musicCover" size="xs" color="gray" variant="ghost" @click="musicCover = ''">移除</UButton>
                    </div>
                    <input ref="coverInput" type="file" accept="image/*" class="hidden" @change="uploadCover" />
                  </div>
                </UFormGroup>

                <UFormGroup label="歌词" :ui="{label:{base:'font-bold text-sm'}}">
                  <template #hint>
                    <div class="text-xs text-gray-400">支持 LRC 格式，播放时会自动滚动</div>
                  </template>
                  <UTextarea v-model="musicLyrics" placeholder="[00:00.00]歌词内容..." :rows="5" size="sm"/>
                </UFormGroup>
              </div>

              <div v-if="uploadingAudio" class="space-y-2">
                <div class="flex justify-between text-sm">
                  <span class="text-gray-600 dark:text-gray-300">{{ audioFilename }}</span>
                  <span class="text-gray-500 dark:text-gray-400">{{ audioProgress }}%</span>
                </div>
                <UProgress :value="audioProgress" size="sm" />
              </div>

              <div v-if="uploadedAudioUrl || localMusicPath" class="space-y-2">
                <UFormGroup :label="uploadedAudioUrl ? '上传成功' : '音频路径'" :ui="{label:{base:'font-bold text-sm text-green-700 dark:text-green-300'}}">
                  <div class="flex items-center gap-2">
                    <UInput v-model="currentAudioPath" readonly class="flex-1" placeholder="音频路径" size="sm"/>
                    <UButton size="sm" color="gray" variant="ghost" @click="copyAudioPath" :disabled="!currentAudioPath" icon="i-carbon-copy"/>
                  </div>
                </UFormGroup>
              </div>
            </div>
          </template>
        </UTabs>

        <MusicPreview v-if="previewing"
                      :id="isLocalAudio ? (uploadedAudioUrl || localMusicPath) : id"
                      :server="isLocalAudio ? 'local' : server"
                      :type="isLocalAudio ? 'song' : type"
                      :api="isLocalAudio ? '' : api"
                      :title="musicTitle"
                      :artist="musicArtist"
                      :lyrics="musicLyrics"
                      :cover="musicCover" />
      </div>

      <!-- 底部按钮 -->
      <div class="p-4 border-t border-gray-100 dark:border-gray-700 flex gap-2">
        <UButton color="indigo" variant="solid" @click="preview" :disabled="previewLoading || uploadingAudio" :loading="previewLoading">预览</UButton>
        <UButton @click="confirm" color="primary" class="flex-1 justify-center" :disabled="uploadingAudio">确定</UButton>
        <UButton color="white" @click="reset" :disabled="uploadingAudio">清空</UButton>
      </div>
    </div>
  </USlideover>
</template>

<script setup lang="ts">
import type {MetingMusicServer, MetingMusicType, MusicDTO} from "@/types"
import {toast} from "vue-sonner";
import { useUpload } from "~/utils";

const props = withDefaults(defineProps<MusicDTO>(), {
  id: "",
  server: "netease" as MetingMusicServer,
  type: "song" as MetingMusicType,
  api: "https://api.i-meto.com/meting/api?server=:server&type=:type&id=:id&r=:r",
  title: "",
  artist: "",
  lyrics: "",
  cover: ""
})

const emit = defineEmits(['confirm', 'update:cover'])

const isOpen = defineModel<boolean>('open', { default: false })

const id = ref<string>(props.id)
const server = ref<MetingMusicServer>(props.server)
const type = ref<MetingMusicType>(props.type)
const api = ref<string>(props.api)
const musicTitle = ref<string>('')
const musicArtist = ref<string>('')
const musicLyrics = ref<string>('')
const musicCover = ref<string>('')
const coverInput = ref<HTMLInputElement>()
const uploadingCover = ref(false)
const localMusicPath = ref<string>('')
const uploadedAudioUrl = ref('')

const items = [{
  slot: 'localMusic',
  label: '本地音乐'
}, {
  slot: 'musicID',
  label: '在线音乐'
}, {
  slot: 'musicAPI',
  label: 'API设置'
}]

watch(() => [props.id, props.server, props.type, props.title, props.artist, props.lyrics], () => {
  if (props.server === 'local' && props.id) {
    localMusicPath.value = props.id
    server.value = 'local'
    type.value = 'song'
    api.value = ''
    id.value = ''
  } else {
    id.value = props.id || ''
    server.value = props.server || 'netease'
    type.value = props.type || 'song'
    localMusicPath.value = ''
    uploadedAudioUrl.value = ''
  }
  api.value = props.api || "https://api.i-meto.com/meting/api?server=:server&type=:type&id=:id&r=:r"
  musicTitle.value = props.title || ''
  musicArtist.value = props.artist || ''
  musicLyrics.value = props.lyrics || ''
}, { immediate: true })

// 封面单独双向同步：编辑页与抽屉任意一处上传/移除，另一处立即更新
watch(() => props.cover, (value) => {
  musicCover.value = value || ''
}, { immediate: true })
watch(musicCover, (value) => {
  emit('update:cover', value)
})

const previewing = ref(false)
const previewLoading = ref(false)
const uploadingAudio = ref(false)
const audioProgress = ref(0)
const audioFilename = ref('')

const isLocalAudio = computed(() => !!uploadedAudioUrl.value || !!localMusicPath.value)
const currentAudioPath = computed(() => uploadedAudioUrl.value || localMusicPath.value)

const copyAudioPath = () => {
  if (!currentAudioPath.value) return
  const textarea = document.createElement('textarea')
  textarea.value = currentAudioPath.value
  document.body.appendChild(textarea)
  textarea.select()
  document.execCommand('copy')
  document.body.removeChild(textarea)
  toast.success("路径已复制")
}

const preview = () => {
  if (isLocalAudio.value) {
    previewing.value = true
    return
  }

  if (!server.value || !api.value || !id.value || !type.value) {
    toast.error("请完整填写所需信息")
    return
  }
  previewing.value = false
  previewLoading.value = true
  setTimeout(() => {
    previewing.value = true
    previewLoading.value = false
  }, 500)
}

const confirm = () => {
  const isLocal = isLocalAudio.value || localMusicPath.value
  emit('confirm', {
    id: isLocal ? (uploadedAudioUrl.value || localMusicPath.value) : id.value,
    server: isLocal ? 'local' : server.value,
    type: isLocal ? 'song' : type.value,
    api: isLocal ? '' : api.value,
    title: musicTitle.value,
    artist: musicArtist.value,
    lyrics: isLocal ? musicLyrics.value : '',
    cover: isLocal ? musicCover.value : ''
  })
  isOpen.value = false
}

const reset = () => {
  previewing.value = false
  id.value = ""
  server.value = "netease"
  type.value = "song"
  api.value = "https://api.i-meto.com/meting/api?server=:server&type=:type&id=:id&r=:r"
  uploadedAudioUrl.value = ""
  localMusicPath.value = ""
  musicTitle.value = ""
  musicArtist.value = ""
  musicLyrics.value = ""
  musicCover.value = ""
  emit('confirm', { id: "", server: "netease", type: "song", api: api.value, title: "", artist: "", lyrics: "", cover: "" })
  isOpen.value = false
}

const servers = ref([{
  value: "netease",
  label: "网易云音乐",
}, {
  value: "tencent",
  label: "QQ音乐",
}, {
  value: "kugou",
  label: "酷狗音乐",
}, {
  value: "xiami",
  label: "虾米音乐",
}, {
  value: "baidu",
  label: "百度音乐",
},])

const types = ref([{
  value: "song",
  label: "歌曲",
}, {
  value: "playlist",
  label: "播放列表",
}, {
  value: "album",
  label: "专辑",
}, {
  value: "search",
  label: "搜索",
}, {
  value: "artist",
  label: "艺术家",
},])

const audioInput = ref<HTMLInputElement>()

const openAudioFileDialog = () => {
  if (audioInput.value) {
    audioInput.value.click()
  }
}

const uploadAudio = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const files = target.files

  if (!files || files.length === 0) {
    return
  }

  const file = files[0]
  if (!file.type.startsWith('audio/')) {
    toast.error("只能上传音频文件")
    return
  }

  uploadingAudio.value = true
  audioFilename.value = file.name
  audioProgress.value = 0

  try {
    const result = await useUpload(files, (totalSize: number, index: number, name: string, progress: number) => {
      audioProgress.value = Math.round(progress * 100)
    })

    if (result && result.length > 0) {
      uploadedAudioUrl.value = result[0]
      toast.success("音频上传成功")
    } else {
      toast.error("音频上传失败")
    }
  } catch (error) {
    toast.error(`音频上传失败: ${error}`)
  } finally {
    uploadingAudio.value = false
    target.value = ''
  }
}

const openCoverFileDialog = () => {
  coverInput.value?.click()
}

const uploadCover = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return
  if (!file.type.startsWith('image/')) {
    toast.error("只能上传图片文件")
    target.value = ''
    return
  }

  uploadingCover.value = true
  try {
    const result = await useUpload(target.files!)
    if (result?.length) {
      musicCover.value = result[0]
      toast.success("封面上传成功")
    } else {
      toast.error("封面上传失败")
    }
  } catch (error) {
    toast.error(`封面上传失败: ${error}`)
  } finally {
    uploadingCover.value = false
    target.value = ''
  }
}

// 暴露方法给父组件
defineExpose({
  openAudioFileDialog,
  reset
})
</script>

<style scoped>

</style>

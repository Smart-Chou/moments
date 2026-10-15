<template>
  <!-- 音乐模板（key=music）：聚合动态中的本地上传音乐，独立页播放器
       两行设计：第一行=唱片(含歌名) | 歌曲列表；第二行=单行歌词跑马灯+控制按钮；第三行=「词」展开的完整歌词（默认隐藏） -->
  <div class="space-y-4">
    <!-- 空态 -->
    <div v-if="loaded && songs.length === 0" class="text-center py-12">
      <UIcon name="i-carbon-music" class="w-8 h-8 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
      <p class="text-sm text-gray-400 dark:text-gray-500">还没有分享过本地音乐，发表动态时上传一首吧~</p>
    </div>

    <template v-else>
      <div class="rounded-xl bg-white dark:bg-neutral-800/90 ring-1 ring-black/[0.06] dark:ring-white/10 overflow-hidden shadow-sm shadow-black/[0.03]">
        <div class="bg-gradient-to-br from-[#07C160]/10 via-[#07C160]/5 to-transparent dark:from-[#07C160]/15 dark:via-[#07C160]/5 p-4 md:p-6">
          <!-- 第一行：左唱片列 + 右歌曲列表列 -->
          <div class="flex flex-col md:flex-row items-center md:items-stretch gap-4 md:gap-7">
            <!-- 左列：唱片 + 歌名/歌手 -->
            <div class="flex flex-col items-center flex-shrink-0">
              <div class="relative w-40 h-40 md:w-52 md:h-52 transition-transform duration-500 hover:scale-105">
                <!-- 光晕：播放时呼吸脉动 -->
                <div class="absolute -inset-5 rounded-full" :class="{ 'vinyl-glow-playing': isPlaying }" style="background: radial-gradient(circle, rgba(7,193,96,.30) 0%, rgba(7,193,96,.12) 45%, rgba(7,193,96,0) 70%)"></div>
                <div
                  class="vinyl absolute inset-0 rounded-full shadow-xl shadow-black/15 ring-1 ring-black/5"
                  :class="{ 'vinyl-playing': isPlaying }"
                >
                  <img src="/cover.webp" class="absolute inset-0 w-full h-full object-cover rounded-full" alt="cover" />
                  <div class="absolute inset-0 rounded-full bg-gradient-to-br from-sky-50/70 to-indigo-100/70 dark:from-sky-900/60 dark:to-indigo-950/60"></div>
                  <!-- 唱片纹理：同心环 -->
                  <div class="absolute inset-0 rounded-full" style="background: repeating-radial-gradient(circle at center, transparent 0 6px, rgba(255,255,255,.12) 6px 7px)"></div>
                  <!-- 中心孔 -->
                <div class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-10 h-10 rounded-full bg-white dark:bg-neutral-200 shadow-md flex items-center justify-center">
                  <UIcon name="i-carbon-music" class="w-4 h-4 text-[#07C160]" />
                </div>
              </div>
              <!-- 均衡器装饰：固定在唱片下缘（不随唱片旋转），播放时跳动 -->
              <div class="absolute bottom-2.5 left-1/2 -translate-x-1/2 z-10 eq-lg flex items-end gap-1 h-5" :class="{ 'eq-paused': !isPlaying }"><span /><span /><span /></div>
            </div>

            <div class="mt-4 max-w-[208px] text-center">
              <h3 class="text-sm md:text-base font-semibold tracking-tight text-gray-900 dark:text-white truncate">{{ displayTitle }}</h3>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400 truncate">{{ displayArtist }}</p>
            </div>
            </div>

            <!-- 右列：歌曲列表（自带滚动，高度与唱片对齐） -->
            <div id="music-list" class="flex-1 min-w-0 w-full scroll-mt-16">
              <div class="flex items-center justify-between px-1 pb-2">
                <span class="text-[15px] font-semibold tracking-tight text-gray-900 dark:text-white">全部歌曲</span>
                <span class="text-xs text-gray-400 dark:text-gray-500">{{ songs.length }} 首</span>
              </div>
              <div ref="listBoxRef" class="relative max-h-[208px] md:max-h-[268px] overflow-y-auto lyrics-scroll pr-1 space-y-0.5">
                <button
                  v-for="(song, i) in songs"
                  :key="song.memoId"
                  class="music-row w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-left hover:bg-gray-50 dark:hover:bg-white/5 transition-colors"
                  :class="i === currentIndex ? 'bg-[#07C160]/[0.06] dark:bg-[#07C160]/10' : ''"
                  @click="playSong(i, true)"
                >
                  <span class="w-6 flex-shrink-0 text-center">
                    <UIcon v-if="i === currentIndex" name="i-carbon-play-filled" class="w-4 h-4 text-[#07C160]" />
                    <span v-else class="text-xs text-gray-300 dark:text-gray-600 tabular-nums">{{ i + 1 }}</span>
                  </span>
                  <span class="flex-1 min-w-0">
                    <span class="block text-sm truncate" :class="i === currentIndex ? 'text-[#07C160] font-medium' : 'text-gray-800 dark:text-gray-100'">{{ songTitle(song) }}</span>
                    <span class="block text-xs text-gray-400 dark:text-gray-500 truncate mt-0.5">{{ songArtist(song) }}</span>
                  </span>
                  <span class="text-xs text-gray-300 dark:text-gray-600 flex-shrink-0 tabular-nums">{{ song.duration ? formatTime(song.duration) : '--:--' }}</span>
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- 第二行：进度条 + 单行歌词跑马灯 + 控制按钮 -->
        <div class="px-4 md:px-6 pb-4 md:pb-5">
          <div class="flex items-center gap-3">
            <URange
              v-model="seekValue"
              :min="0"
              :max="duration || 100"
              :step="0.1"
              size="sm"
              class="flex-1 music-range"
              :ui="{
                track: {
                  background: '[&::-webkit-slider-runnable-track]:bg-gray-200 [&::-moz-range-track]:bg-gray-200 [&::-webkit-slider-runnable-track]:dark:bg-gray-600 [&::-moz-range-track]:dark:bg-gray-600',
                  size: { sm: '[&::-webkit-slider-runnable-track]:h-1 [&::-moz-range-track]:h-1' }
                },
                progress: {
                  background: 'bg-[#07C160]',
                  size: { sm: 'h-1' }
                },
                thumb: {
                  background: '[&::-webkit-slider-thumb]:bg-[#07C160] [&::-moz-range-thumb]:bg-[#07C160] [&::-webkit-slider-thumb]:ring-0 [&::-moz-range-thumb]:ring-0 [&::-webkit-slider-thumb]:h-3.5 [&::-webkit-slider-thumb]:w-3.5 [&::-moz-range-thumb]:h-3.5 [&::-moz-range-thumb]:w-3.5 [&::-webkit-slider-thumb]:-mt-[5px] [&::-moz-range-thumb]:-mt-[5px]'
                }
              }"
              @mousedown="isDragging = true"
              @mouseup="isDragging = false"
              @touchstart="isDragging = true"
              @touchend="isDragging = false"
              @change="seek"
            />
            <span class="text-[11px] text-gray-500 dark:text-gray-400 tabular-nums flex-shrink-0">
              {{ formatTime(currentTime) }} / {{ formatTime(duration) }}
            </span>
          </div>

          <!-- 单行歌词：独占一行，展开全部歌词时隐藏 -->
          <div v-if="!lyricsExpanded" class="mt-3 overflow-hidden">
            <template v-if="activeLyricText">
              <div v-if="activeLyricText.length > 18" class="marquee-track text-sm text-[#07C160] font-medium">
                <span class="pr-12">{{ activeLyricText }}</span><span class="pr-12">{{ activeLyricText }}</span>
              </div>
              <p v-else class="truncate text-sm text-[#07C160] font-medium text-center">{{ activeLyricText }}</p>
            </template>
            <p v-else class="truncate text-xs text-gray-400 dark:text-gray-500 text-center">{{ displayTitle }} - {{ displayArtist }}</p>
          </div>

          <!-- 控制按钮行 -->
          <div ref="controlRowRef" class="mt-3 flex items-center justify-center gap-3 md:gap-4">
            <button class="w-10 h-10 md:w-11 md:h-11 rounded-full flex items-center justify-center text-gray-500 dark:text-gray-400 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" :title="playMode === 'order' ? '顺序播放' : '随机播放'" @click="togglePlayMode">
              <UIcon :name="playMode === 'order' ? 'i-carbon-repeat' : 'i-carbon-shuffle'" class="w-5 h-5" :class="playMode === 'random' ? 'text-[#07C160]' : ''" />
            </button>
            <button class="w-10 h-10 md:w-11 md:h-11 rounded-full flex items-center justify-center text-gray-700 dark:text-gray-200 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" title="上一曲" @click="playPrev">
              <UIcon name="i-carbon-skip-back-filled" class="w-5 h-5" />
            </button>
            <button
              class="relative w-12 h-12 md:w-13 md:h-13 rounded-full bg-[#07C160] hover:bg-[#06AD56] text-white shadow-lg shadow-[#07C160]/30 flex items-center justify-center active:scale-95 transition-all"
              :title="isPlaying ? '暂停' : '播放'"
              @click="togglePlay"
            >
              <UIcon name="i-carbon-play-filled-alt" class="absolute w-6 h-6 transition-all duration-300" :class="isPlaying ? 'opacity-0 scale-50 rotate-90' : 'opacity-100 scale-100 rotate-0'" />
              <UIcon name="i-carbon-pause-filled" class="absolute w-6 h-6 transition-all duration-300" :class="isPlaying ? 'opacity-100 scale-100 rotate-0' : 'opacity-0 scale-50 -rotate-90'" />
            </button>
            <button class="w-10 h-10 md:w-11 md:h-11 rounded-full flex items-center justify-center text-gray-700 dark:text-gray-200 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" title="下一曲" @click="playNext">
              <UIcon name="i-carbon-skip-forward-filled" class="w-5 h-5" />
            </button>
            <!-- 「词」按钮：常驻无边框，无歌词暗色禁用、有歌词亮色可点击展开/收起完整歌词 -->
            <button
              class="w-10 h-10 md:w-11 md:h-11 rounded-full flex items-center justify-center transition-all"
              :class="parsedLyrics.length === 0
                ? 'text-gray-300 dark:text-gray-600 cursor-not-allowed'
                : lyricsExpanded
                  ? 'text-[#07C160] bg-[#07C160]/10 active:scale-90'
                  : 'text-gray-500 dark:text-gray-400 hover:text-[#07C160] hover:bg-black/5 dark:hover:bg-white/10 active:scale-90'"
              :title="parsedLyrics.length === 0 ? '暂无歌词' : '歌词'"
              :disabled="parsedLyrics.length === 0"
              @click="parsedLyrics.length > 0 && (lyricsExpanded = !lyricsExpanded)"
            >
              <span class="text-sm">词</span>
            </button>
          </div>

          <!-- 第三行：完整歌词（默认隐藏，grid-rows 平滑展开） -->
          <div class="grid transition-[grid-template-rows] duration-300 ease-in-out" :style="{ gridTemplateRows: lyricsExpanded ? '1fr' : '0fr' }">
            <div class="overflow-hidden min-h-0">
              <div ref="lyricBoxRef" class="relative h-56 md:h-64 overflow-y-auto overflow-x-hidden lyrics-scroll mt-3 pt-3 border-t border-gray-100 dark:border-white/5">
                <div class="min-h-full flex flex-col justify-center px-3">
                  <p
                    v-for="(line, i) in parsedLyrics"
                    :key="i"
                    class="lyric-line py-1 text-center text-xs md:text-sm leading-snug break-words whitespace-normal transition-all duration-300"
                    :class="i === activeLyricIndex ? 'text-[#07C160] font-semibold scale-105' : 'text-gray-400 dark:text-gray-500'"
                  >{{ line.text || '· · ·' }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- 控制行滚出视口时的底部悬浮控制条（IntersectionObserver 驱动，宽度对齐右栏布局 token） -->
    <Transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="opacity-0 translate-y-4"
      enter-to-class="opacity-100 translate-y-0"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="opacity-100 translate-y-0"
      leave-to-class="opacity-0 translate-y-4"
    >
      <div
        v-if="showDock && songs.length > 0"
        class="fixed bottom-0 left-0 right-0 z-30 flex justify-center pointer-events-none"
        :class="focusMode ? 'md:w-content-focus md:left-m-content-half-focus md:right-auto' : 'md:w-content md:left-m-content-half md:right-auto'"
      >
        <div class="pointer-events-auto w-full mx-3 mb-3 md:mx-0 md:mb-4 rounded-2xl bg-white/95 dark:bg-neutral-800/95 backdrop-blur-md ring-1 ring-black/[0.06] dark:ring-white/10 shadow-lg shadow-black/10 px-3 py-2 flex items-center justify-center gap-2.5 md:gap-3">
          <button class="w-10 h-10 rounded-full flex items-center justify-center text-gray-500 dark:text-gray-400 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" :title="playMode === 'order' ? '顺序播放' : '随机播放'" @click="togglePlayMode">
            <UIcon :name="playMode === 'order' ? 'i-carbon-repeat' : 'i-carbon-shuffle'" class="w-5 h-5" :class="playMode === 'random' ? 'text-[#07C160]' : ''" />
          </button>
          <button class="w-10 h-10 rounded-full flex items-center justify-center text-gray-700 dark:text-gray-200 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" title="上一曲" @click="playPrev">
            <UIcon name="i-carbon-skip-back-filled" class="w-5 h-5" />
          </button>
          <button
            class="relative w-12 h-12 rounded-full bg-[#07C160] hover:bg-[#06AD56] text-white shadow-lg shadow-[#07C160]/30 flex items-center justify-center active:scale-95 transition-all"
            :title="isPlaying ? '暂停' : '播放'"
            @click="togglePlay"
          >
            <UIcon name="i-carbon-play-filled-alt" class="absolute w-6 h-6 transition-all duration-300" :class="isPlaying ? 'opacity-0 scale-50 rotate-90' : 'opacity-100 scale-100 rotate-0'" />
            <UIcon name="i-carbon-pause-filled" class="absolute w-6 h-6 transition-all duration-300" :class="isPlaying ? 'opacity-100 scale-100 rotate-0' : 'opacity-0 scale-50 -rotate-90'" />
          </button>
          <button class="w-10 h-10 rounded-full flex items-center justify-center text-gray-700 dark:text-gray-200 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" title="下一曲" @click="playNext">
            <UIcon name="i-carbon-skip-forward-filled" class="w-5 h-5" />
          </button>
          <button
            class="w-10 h-10 rounded-full flex items-center justify-center transition-all"
            :class="parsedLyrics.length === 0
              ? 'text-gray-300 dark:text-gray-600 cursor-not-allowed'
              : lyricsExpanded
                ? 'text-[#07C160] bg-[#07C160]/10 active:scale-90'
                : 'text-gray-500 dark:text-gray-400 hover:text-[#07C160] hover:bg-black/5 dark:hover:bg-white/10 active:scale-90'"
            :title="parsedLyrics.length === 0 ? '暂无歌词' : '歌词'"
            :disabled="parsedLyrics.length === 0"
            @click="parsedLyrics.length > 0 && (lyricsExpanded = !lyricsExpanded)"
          >
            <span class="text-sm">词</span>
          </button>
        </div>
      </div>
    </Transition>

    <audio
      ref="audioRef"
      :src="currentSong?.id"
      preload="metadata"
      class="hidden"
      @loadedmetadata="onLoadedMetadata"
      @timeupdate="onTimeUpdate"
      @ended="onEnded"
      @play="isPlaying = true"
      @pause="isPlaying = false"
      @error="onAudioError"
    />
  </div>
</template>

<script setup lang="ts">
import type { MusicItemDTO } from '~/types'
import { toast } from 'vue-sonner'

// 音乐模板：业务为纯展示与播放，数据自取，歌曲总数经 loaded 事件同步给 PageView（封面统计）
const emit = defineEmits<{ loaded: [count: number] }>()

const songs = ref<MusicItemDTO[]>([])
const loaded = ref(false)
const currentIndex = ref(0)
const isPlaying = ref(false)
const currentTime = ref(0)
const duration = ref(0)
const seekValue = ref(0)
const isDragging = ref(false)
const activeLyricIndex = ref(-1)
const playMode = ref<'order' | 'random'>('order')
const lyricsExpanded = ref(false)

const audioRef = ref<HTMLAudioElement>()
const lyricBoxRef = ref<HTMLElement>()
const listBoxRef = ref<HTMLElement>()
const controlRowRef = ref<HTMLElement>()

// 控制行滚出视口后显示底部悬浮控制条
const focusMode = useState<boolean>('focusMode', () => false)
const showDock = ref(false)
let dockObserver: IntersectionObserver | null = null

// 控制行随 v-if 加载/卸载，ref 变化时重新挂观察器
watch(controlRowRef, (el) => {
  showDock.value = false
  if (!dockObserver) return
  dockObserver.disconnect()
  if (el) dockObserver.observe(el)
})

// 切歌后当前行自动平滑滚动到列表可视区居中（容器加 relative 保证 offsetTop 基于列表容器）
watch(currentIndex, async (idx) => {
  await nextTick()
  const box = listBoxRef.value
  if (!box) return
  const el = box.querySelectorAll('.music-row')[idx] as HTMLElement | undefined
  if (el) {
    box.scrollTo({ top: el.offsetTop - box.clientHeight / 2 + el.offsetHeight / 2, behavior: 'smooth' })
  }
})

const currentSong = computed(() => songs.value[currentIndex.value])

const displayTitle = computed(() => {
  const song = currentSong.value
  if (!song) return '暂无播放'
  if (song.title?.trim()) return song.title
  const fileName = song.id.split('/').pop() || '未知名歌曲'
  return fileName.replace(/\.[^/.]+$/, '')
})

const displayArtist = computed(() => currentSong.value?.artist?.trim() || '未知歌手')

const songTitle = (song: MusicItemDTO) => {
  if (song.title?.trim()) return song.title
  const fileName = song.id.split('/').pop() || '未知名歌曲'
  return fileName.replace(/\.[^/.]+$/, '')
}

const songArtist = (song: MusicItemDTO) => song.artist?.trim() || '未知歌手'

const parsedLyrics = computed(() => (currentSong.value?.lyrics ? parseLRC(currentSong.value.lyrics) : []))

// 当前歌词句（单行跑马灯用）
const activeLyricText = computed(() => {
  const idx = activeLyricIndex.value
  if (idx < 0 || !parsedLyrics.value[idx]) return ''
  return parsedLyrics.value[idx].text
})

const formatTime = (time: number): string => {
  if (!time || isNaN(time)) return '0:00'
  const minutes = Math.floor(time / 60)
  const seconds = Math.floor(time % 60)
  return `${minutes}:${seconds.toString().padStart(2, '0')}`
}

const loadSongs = async () => {
  try {
    const res = await useMyFetch<MusicItemDTO[]>('/memo/musicList', undefined, 'GET')
    songs.value = res || []
    emit('loaded', songs.value.length)
    prefetchDurations()
  } catch {
    toast.error('音乐列表加载失败')
  } finally {
    loaded.value = true
  }
}

/** 预取各歌曲时长：new Audio 仅拉音频头部元数据（preload=metadata），loadedmetadata 后写回列表 */
const prefetchDurations = () => {
  for (const song of songs.value) {
    if (song.duration) continue
    const probe = new Audio()
    probe.preload = 'metadata'
    probe.src = song.id
    probe.onloadedmetadata = () => {
      song.duration = probe.duration
    }
  }
}

const playSong = async (index: number, autoplay = true) => {
  if (!songs.value.length) return
  currentIndex.value = index
  currentTime.value = 0
  duration.value = 0
  seekValue.value = 0
  activeLyricIndex.value = -1
  if (!autoplay) return
  // 等待 :src 响应式更新到 DOM 后再播放，否则 play() 作用在旧源上不生效
  await nextTick()
  if (!audioRef.value) return
  try {
    await audioRef.value.play()
  } catch {
    toast.error('音频播放失败')
  }
}

const togglePlay = () => {
  if (!audioRef.value || !currentSong.value) return
  if (isPlaying.value) {
    audioRef.value.pause()
  } else {
    audioRef.value.play().catch(() => toast.error('音频播放失败'))
  }
}

const togglePlayMode = () => {
  playMode.value = playMode.value === 'order' ? 'random' : 'order'
  toast.info(playMode.value === 'order' ? '顺序播放' : '随机播放')
}

const randomIndex = () => {
  if (songs.value.length <= 1) return currentIndex.value
  let r = currentIndex.value
  while (r === currentIndex.value) {
    r = Math.floor(Math.random() * songs.value.length)
  }
  return r
}

const playPrev = () => {
  if (playMode.value === 'random') {
    playSong(randomIndex(), true)
  } else {
    playSong((currentIndex.value - 1 + songs.value.length) % songs.value.length, true)
  }
}

const playNext = () => {
  if (playMode.value === 'random') {
    playSong(randomIndex(), true)
  } else {
    playSong((currentIndex.value + 1) % songs.value.length, true)
  }
}

const onEnded = () => {
  isPlaying.value = false
  // 无论顺序还是随机都自动续播（列表循环）
  playNext()
}

const seek = () => {
  if (!audioRef.value) return
  audioRef.value.currentTime = seekValue.value
  updateActiveLyric()
}

const updateActiveLyric = () => {
  if (parsedLyrics.value.length === 0) {
    activeLyricIndex.value = -1
    return
  }
  const time = currentTime.value
  let index = -1
  for (let i = 0; i < parsedLyrics.value.length; i++) {
    if (parsedLyrics.value[i].time <= time) {
      index = i
    } else {
      break
    }
  }
  activeLyricIndex.value = index
}

// 展开歌词区时当前行滚动到垂直居中（容器加 relative 保证 offsetTop 相对容器）
watch(activeLyricIndex, async (idx) => {
  if (idx < 0) return
  await nextTick()
  const box = lyricBoxRef.value
  if (!box) return
  const el = box.querySelectorAll('.lyric-line')[idx] as HTMLElement | undefined
  if (el) {
    box.scrollTo({ top: el.offsetTop - box.clientHeight / 2 + el.clientHeight / 2, behavior: 'smooth' })
  }
})

const onLoadedMetadata = () => {
  if (!audioRef.value) return
  duration.value = audioRef.value.duration
  audioRef.value.volume = 0.8
}

const onTimeUpdate = () => {
  if (!audioRef.value || isDragging.value) return
  currentTime.value = audioRef.value.currentTime
  seekValue.value = currentTime.value
  updateActiveLyric()
}

const onAudioError = () => {
  if (currentSong.value?.id) toast.error('音频文件加载失败')
}

onMounted(() => {
  loadSongs()
  if (typeof IntersectionObserver === 'undefined') return
  dockObserver = new IntersectionObserver(
    ([entry]) => { showDock.value = !entry.isIntersecting },
    { threshold: 0 }
  )
  if (controlRowRef.value) dockObserver.observe(controlRowRef.value)
})

onUnmounted(() => {
  audioRef.value?.pause()
  dockObserver?.disconnect()
})
</script>

<style scoped>
.vinyl {
  animation: vinyl-spin 20s linear infinite;
  animation-play-state: paused;
  will-change: transform;
  /* 旋转合成层上 overflow-hidden 圆角会失效导致方形漏角，用 clip-path 保证正圆裁剪 */
  clip-path: circle(50%);
}
.vinyl-playing {
  animation-play-state: running;
}
@keyframes vinyl-spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
/* 均衡器三柱装饰（固定唱片下缘，不随唱片旋转）：半透明绿柱，暂停时静止降透明 */
.eq-lg span {
  width: 4px;
  border-radius: 2px;
  background: rgba(7, 193, 96, 0.8);
  animation: eq-bounce 1s ease-in-out infinite;
}
.eq-lg span:nth-child(2) { animation-delay: 0.2s; }
.eq-lg span:nth-child(3) { animation-delay: 0.4s; }
.eq-lg.eq-paused span {
  animation-play-state: paused;
  opacity: 0.35;
}
@keyframes eq-bounce {
  0%, 100% { height: 30%; }
  50% { height: 100%; }
}
/* 光晕呼吸：播放时轻微脉动 */
.vinyl-glow-playing {
  animation: glow-pulse 3s ease-in-out infinite;
  will-change: transform, opacity;
}
@keyframes glow-pulse {
  0%, 100% { transform: scale(1); opacity: 1; }
  50% { transform: scale(1.06); opacity: .75; }
}
/* 单行歌词跑马灯：双份文本无缝循环 */
.marquee-track {
  display: inline-flex;
  white-space: nowrap;
  animation: marquee 12s linear infinite;
  will-change: transform;
}
@keyframes marquee {
  from { transform: translateX(0); }
  to { transform: translateX(-50%); }
}
.lyrics-scroll {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
.lyrics-scroll::-webkit-scrollbar {
  display: none;
}
.music-range input[type='range']::-webkit-slider-thumb {
  opacity: 0;
  transition: opacity 0.2s ease;
}
.music-range input[type='range']::-moz-range-thumb {
  opacity: 0;
  transition: opacity 0.2s ease;
}
.music-range:hover input[type='range']::-webkit-slider-thumb {
  opacity: 1;
}
.music-range:hover input[type='range']::-moz-range-thumb {
  opacity: 1;
}
</style>

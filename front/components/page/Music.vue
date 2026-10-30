<template>
  <!-- 音乐模板（key=music）：聚合动态中的本地上传音乐，独立页播放器 -->
  <div class="space-y-4">
    <div v-if="loaded && songs.length === 0" class="text-center py-12">
      <UIcon name="i-carbon-music" class="w-8 h-8 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
      <p class="text-sm text-gray-400 dark:text-gray-500">还没有分享过本地音乐，发表动态时上传一首吧~</p>
    </div>

    <template v-else>
      <div class="rounded-xl bg-white dark:bg-neutral-800/90 ring-1 ring-black/[0.06] dark:ring-white/10 overflow-hidden shadow-sm shadow-black/[0.03]">
        <div class="p-4 md:p-5">
          <!-- 顶部：封面 + 标题/歌手 + 控制按钮（小屏控制按钮单独一行） -->
          <div ref="controlRowRef" class="flex flex-wrap items-center gap-3 md:flex-nowrap md:items-center md:gap-4">
            <div class="relative w-14 h-14 md:w-16 md:h-16 flex-shrink-0">
              <div class="absolute -inset-3 rounded-full" :class="{ 'vinyl-glow-playing': isPlaying }" style="background: radial-gradient(circle, rgba(7,193,96,.30) 0%, rgba(7,193,96,.12) 45%, rgba(7,193,96,0) 70%)"></div>
              <div class="vinyl absolute inset-0 rounded-full shadow-lg shadow-black/15 overflow-hidden">
                <!-- 黑色胶盘：同心沟槽纹理，播放时旋转 -->
                <span class="absolute inset-[2px] rounded-full vinyl-grooves" :class="{ 'vinyl-spinning': isPlaying }"></span>
                <!-- 盘面高光：不随唱片旋转 -->
                <span class="absolute inset-0 rounded-full vinyl-sheen pointer-events-none"></span>
                <!-- 中心绿色唱片标 + 音符，播放时旋转 -->
                <span
                  class="absolute inset-0 m-auto w-[40%] h-[40%] rounded-full vinyl-label flex items-center justify-center"
                  :class="{ 'vinyl-spinning': isPlaying }"
                >
                  <UIcon name="i-weui-music-filled" class="w-3 h-3 md:w-3.5 md:h-3.5 text-white/95" />
                </span>
              </div>
              <div class="absolute -bottom-1.5 left-1/2 -translate-x-1/2 z-10 eq-sm flex items-end gap-[3px] h-2.5" :class="{ 'eq-paused': !isPlaying }"><span /><span /><span /></div>
            </div>

            <div class="flex-1 min-w-0 md:min-w-0">
              <h3 class="text-base md:text-lg font-semibold tracking-tight text-gray-900 dark:text-white truncate">{{ displayTitle }}</h3>
              <p class="mt-0.5 text-sm text-gray-500 dark:text-gray-400 truncate">{{ displayArtist }}</p>
            </div>

            <div class="flex w-full items-center justify-center gap-2 order-3 md:order-none md:w-auto md:justify-end md:gap-2 flex-shrink-0">
              <button class="w-8 h-8 md:w-9 md:h-9 rounded-full flex items-center justify-center text-gray-500 dark:text-gray-400 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" :title="playMode === 'order' ? '顺序播放' : '随机播放'" @click="togglePlayMode">
                <UIcon :name="playMode === 'order' ? 'i-carbon-repeat' : 'i-carbon-shuffle'" class="w-4.5 h-4.5 md:w-5 md:h-5" :class="playMode === 'random' ? 'text-[#07C160]' : ''" />
              </button>
              <button class="w-8 h-8 md:w-9 md:h-9 rounded-full flex items-center justify-center text-gray-700 dark:text-gray-200 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" title="上一曲" @click="playPrev">
                <UIcon name="i-carbon-skip-back-filled" class="w-4.5 h-4.5 md:w-5 md:h-5" />
              </button>
              <button
                class="relative w-11 h-11 md:w-12 md:h-12 rounded-full bg-[#07C160] hover:bg-[#06AD56] text-white shadow-lg shadow-[#07C160]/30 flex items-center justify-center active:scale-95 transition-all"
                :title="isPlaying ? '暂停' : '播放'"
                @click="togglePlay"
              >
                <UIcon name="i-carbon-play-filled-alt" class="absolute w-6 h-6 transition-all duration-300" :class="isPlaying ? 'opacity-0 scale-50 rotate-90' : 'opacity-100 scale-100 rotate-0'" />
                <UIcon name="i-carbon-pause-filled" class="absolute w-6 h-6 transition-all duration-300" :class="isPlaying ? 'opacity-100 scale-100 rotate-0' : 'opacity-0 scale-50 -rotate-90'" />
              </button>
              <button class="w-8 h-8 md:w-9 md:h-9 rounded-full flex items-center justify-center text-gray-700 dark:text-gray-200 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" title="下一曲" @click="playNext">
                <UIcon name="i-carbon-skip-forward-filled" class="w-4.5 h-4.5 md:w-5 md:h-5" />
              </button>
              <button
                class="w-8 h-8 md:w-9 md:h-9 rounded-full flex items-center justify-center transition-all"
                :class="parsedLyrics.length === 0
                  ? 'text-gray-300 dark:text-gray-600 cursor-not-allowed'
                  : showLyrics
                    ? 'text-[#07C160] bg-[#07C160]/10 active:scale-90'
                    : 'text-gray-500 dark:text-gray-400 hover:text-[#07C160] hover:bg-black/5 dark:hover:bg-white/10 active:scale-90'"
                :title="parsedLyrics.length === 0 ? '暂无歌词' : '歌词'"
                :disabled="parsedLyrics.length === 0"
                @click="parsedLyrics.length > 0 && (showLyrics = !showLyrics)"
              >
                <span class="text-sm">词</span>
              </button>
            </div>
          </div>

          <!-- 细进度条 -->
          <URange
            v-model="seekValue"
            :min="0"
            :max="duration || 100"
            :step="0.1"
            size="sm"
            class="mt-4 music-range"
            :ui="{
              track: {
                background: '[&::-webkit-slider-runnable-track]:bg-gray-200 [&::-moz-range-track]:bg-gray-200 [&::-webkit-slider-runnable-track]:dark:bg-gray-600 [&::-moz-range-track]:dark:bg-gray-600',
                size: { sm: '[&::-webkit-slider-runnable-track]:h-[3px] [&::-moz-range-track]:h-[3px]' }
              },
              progress: {
                background: 'bg-[#07C160]',
                size: { sm: 'h-[3px]' }
              },
              thumb: {
                background: '[&::-webkit-slider-thumb]:bg-[#07C160] [&::-moz-range-thumb]:bg-[#07C160] [&::-webkit-slider-thumb]:ring-0 [&::-moz-range-thumb]:ring-0 [&::-webkit-slider-thumb]:h-2.5 [&::-webkit-slider-thumb]:w-2.5 [&::-moz-range-thumb]:h-2.5 [&::-moz-range-thumb]:w-2.5 [&::-moz-range-thumb]:-mt-[4px]'
              }
            }"
            @mousedown="isDragging = true"
            @mouseup="isDragging = false"
            @touchstart="isDragging = true"
            @touchend="isDragging = false"
            @change="seek"
          />

          <!-- 单行歌词 / 曲目信息 -->
          <div class="mt-3 overflow-hidden">
            <template v-if="!showLyrics">
              <div v-if="activeLyricText" class="overflow-hidden">
                <div v-if="activeLyricText.length > 18" class="marquee-track text-sm text-[#07C160] font-medium">
                  <span class="pr-12">{{ activeLyricText }}</span><span class="pr-12">{{ activeLyricText }}</span>
                </div>
                <p v-else class="truncate text-sm text-[#07C160] font-medium text-center">{{ activeLyricText }}</p>
              </div>
              <p v-else class="truncate text-sm text-gray-400 dark:text-gray-500 text-center">{{ displayTitle }} - {{ displayArtist }}</p>
            </template>
          </div>

          <div class="mt-3">
            <div v-show="!showLyrics">
              <div class="flex items-center justify-between px-1 pb-2">
                <span class="text-[15px] font-semibold tracking-tight text-gray-900 dark:text-white">全部歌曲</span>
                <span class="text-xs text-gray-400 dark:text-gray-500">{{ songs.length }} 首</span>
              </div>
              <div ref="listBoxRef" class="relative h-60 md:h-72 overflow-y-auto lyrics-scroll pr-1 space-y-0.5">
                <button
                  v-for="(song, i) in songs"
                  :key="song.memoId"
                  class="music-row w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-left hover:bg-gray-50 dark:hover:bg-white/5 transition-colors"
                  :class="i === currentIndex ? 'bg-[#07C160]/[0.06] dark:bg-[#07C160]/10' : ''"
                  @click="playSong(i, true)"
                >
                  <span class="w-6 flex-shrink-0 flex items-center justify-center">
                    <span v-if="i === currentIndex" class="w-5 h-5 rounded-full bg-[#07C160] flex items-center justify-center">
                      <UIcon name="i-carbon-play-filled" class="w-3 h-3 text-white" />
                    </span>
                    <span v-else class="w-5 h-5 rounded-full bg-[#07C160]/10 flex items-center justify-center">
                      <UIcon name="i-carbon-play-filled" class="w-3 h-3 text-[#07C160]" />
                    </span>
                  </span>
                  <span class="flex-1 min-w-0">
                    <span class="block text-sm truncate" :class="i === currentIndex ? 'text-[#07C160] font-medium' : 'text-gray-800 dark:text-gray-100'">{{ songTitle(song) }}</span>
                    <span class="block text-xs text-gray-400 dark:text-gray-500 truncate mt-0.5">{{ songArtist(song) }}</span>
                  </span>
                  <span class="text-xs text-gray-300 dark:text-gray-600 flex-shrink-0 tabular-nums">{{ song.duration ? formatTime(song.duration) : '--:--' }}</span>
                </button>
              </div>
            </div>

            <div v-show="showLyrics">
              <div ref="lyricBoxRef" class="relative h-60 md:h-72 overflow-y-auto overflow-x-hidden lyrics-scroll">
                <div class="min-h-full flex flex-col justify-center px-3">
                  <p
                    v-for="(line, i) in parsedLyrics"
                    :key="i"
                    class="lyric-line py-1.5 text-center text-sm md:text-base leading-snug break-words whitespace-normal transition-all duration-300"
                    :class="i === activeLyricIndex ? 'text-[#07C160] font-semibold scale-105' : 'text-gray-400 dark:text-gray-500'"
                  >{{ line.text || '· · ·' }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>

    <Transition
      enter-active-class="transition-all duration-300 ease-out"
      enter-from-class="opacity-0 translate-y-6"
      enter-to-class="opacity-100 translate-y-0"
      leave-active-class="transition-all duration-200 ease-in"
      leave-from-class="opacity-100 translate-y-0"
      leave-to-class="opacity-0 translate-y-6"
    >
      <div
        v-if="showDock && songs.length > 0"
        class="fixed bottom-0 left-0 right-0 z-30 flex justify-center pointer-events-none"
        :class="focusMode ? 'md:w-content-focus md:left-m-content-half-focus md:right-auto' : 'md:w-content md:left-m-content-half md:right-auto'"
      >
        <div class="pointer-events-auto flex items-center justify-center w-auto mx-3 mb-5 rounded-full bg-white/95 dark:bg-neutral-800/95 backdrop-blur-md ring-1 ring-black/[0.06] dark:ring-white/10 shadow-lg shadow-black/10 px-5 py-2.5 gap-4 md:w-full md:mx-0 md:mb-4 md:rounded-2xl md:px-3 md:py-2 md:gap-3">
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
              : showLyrics
                ? 'text-[#07C160] bg-[#07C160]/10 active:scale-90'
                : 'text-gray-500 dark:text-gray-400 hover:text-[#07C160] hover:bg-black/5 dark:hover:bg-white/10 active:scale-90'"
            :title="parsedLyrics.length === 0 ? '暂无歌词' : '歌词'"
            :disabled="parsedLyrics.length === 0"
            @click="parsedLyrics.length > 0 && (showLyrics = !showLyrics)"
          >
            <span class="text-sm">词</span>
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { parseLRC } from '~/utils/lrc'
import { usePlayer } from '~/composables/usePlayer'

// 音乐模板：完整播放器 UI，播放核心状态来自全局 usePlayer（跨页面不中断播放）
const emit = defineEmits<{ loaded: [count: number] }>()

const {
  songs,
  loaded,
  currentIndex,
  isPlaying,
  currentTime,
  duration,
  seekValue,
  isDragging,
  playMode,
  currentSong,
  displayTitle,
  displayArtist,
  songTitle,
  songArtist,
  formatTime,
  loadSongs,
  playSong,
  togglePlay,
  togglePlayMode,
  playPrev,
  playNext,
  seek
} = usePlayer()

const showLyrics = ref(false)

const lyricBoxRef = ref<HTMLElement>()
const listBoxRef = ref<HTMLElement>()
const controlRowRef = ref<HTMLElement>()

// 控制行滚出视口后显示底部悬浮控制条
const focusMode = useState<boolean>('focusMode', () => false)
// 音乐页激活标记：全局迷你播放条据此隐藏，避免双重控制条
const musicPageActive = useState<boolean>('musicPageActive', () => false)
onMounted(() => { musicPageActive.value = true })
onUnmounted(() => { musicPageActive.value = false })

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

const parsedLyrics = computed(() => (currentSong.value?.lyrics ? parseLRC(currentSong.value.lyrics) : []))

// 当前歌词行（由全局 currentTime 驱动）
const activeLyricIndex = computed(() => {
  if (parsedLyrics.value.length === 0) return -1
  const time = currentTime.value
  let index = -1
  for (let i = 0; i < parsedLyrics.value.length; i++) {
    if (parsedLyrics.value[i].time <= time) {
      index = i
    } else {
      break
    }
  }
  return index
})

// 当前歌词句（单行跑马灯用）
const activeLyricText = computed(() => {
  const idx = activeLyricIndex.value
  if (idx < 0 || !parsedLyrics.value[idx]) return ''
  return parsedLyrics.value[idx].text
})

// 歌词视图当前行滚动到垂直居中（容器加 relative 保证 offsetTop 相对容器）；切到歌词视图时立即定位
const scrollToActiveLyric = async () => {
  const idx = activeLyricIndex.value
  if (idx < 0) return
  await nextTick()
  const box = lyricBoxRef.value
  if (!box) return
  const el = box.querySelectorAll('.lyric-line')[idx] as HTMLElement | undefined
  if (el) {
    box.scrollTo({ top: el.offsetTop - box.clientHeight / 2 + el.clientHeight / 2, behavior: 'smooth' })
  }
}

watch(activeLyricIndex, (idx) => {
  if (idx >= 0) scrollToActiveLyric()
})

watch(showLyrics, (v) => {
  if (v) scrollToActiveLyric()
})

onMounted(async () => {
  // 歌单全局缓存：若迷你播放条已加载则直接复用
  await loadSongs()
  emit('loaded', songs.value.length)
  if (typeof IntersectionObserver === 'undefined') return
  dockObserver = new IntersectionObserver(
    ([entry]) => { showDock.value = !entry.isIntersecting },
    { threshold: 0 }
  )
  if (controlRowRef.value) dockObserver.observe(controlRowRef.value)
})

onUnmounted(() => {
  dockObserver?.disconnect()
})
</script>

<style scoped>
/* 黑胶唱片：盘面沟槽（与全局音乐控件同款样式） */
.vinyl-grooves {
  background: repeating-radial-gradient(circle at 50% 50%, #101113 0 1.5px, #23262a 1.5px 3px);
  box-shadow: inset 0 0 4px rgba(0, 0, 0, 0.8);
}
/* 盘面高光：不随唱片旋转 */
.vinyl-sheen {
  background:
    linear-gradient(135deg, rgba(255, 255, 255, 0.22) 0%, rgba(255, 255, 255, 0.05) 35%, rgba(255, 255, 255, 0) 50%),
    radial-gradient(circle at 70% 75%, rgba(255, 255, 255, 0.1) 0%, rgba(255, 255, 255, 0) 40%);
}
/* 中心唱片标：微信绿渐变 + 深色包边 */
.vinyl-label {
  background: radial-gradient(circle at 35% 30%, #35e88f 0%, #07C160 55%, #068a47 100%);
  box-shadow: 0 0 0 1.5px rgba(0, 0, 0, 0.55), 0 0 6px rgba(7, 193, 96, 0.5);
}
/* 沟槽与中心标播放时旋转，暂停时静止 */
.vinyl-spinning {
  animation: cover-spin 7s linear infinite;
  will-change: transform;
}
@keyframes cover-spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
/* 均衡器三柱装饰（固定唱片下缘，不随唱片旋转）：半透明绿柱，暂停时静止降透明 */
.eq-sm span {
  width: 3px;
  border-radius: 1.5px;
  background: rgba(7, 193, 96, 0.8);
  animation: eq-bounce 1s ease-in-out infinite;
}
.eq-sm span:nth-child(2) { animation-delay: 0.2s; }
.eq-sm span:nth-child(3) { animation-delay: 0.4s; }
.eq-sm.eq-paused span {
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

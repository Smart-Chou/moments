<template>
  <!-- 全局迷你播放条：后台开启"全局音乐播放"且有歌曲时悬浮显示，路由切换不中断播放 -->
  <div>
    <Transition
      enter-active-class="transition-all duration-300 ease-out"
      enter-from-class="opacity-0 translate-y-6"
      enter-to-class="opacity-100 translate-y-0"
      leave-active-class="transition-all duration-200 ease-in"
      leave-from-class="opacity-100 translate-y-0"
      leave-to-class="opacity-0 translate-y-6"
    >
      <div
        v-if="visible && !collapsed"
        class="fixed z-40 bottom-20 md:bottom-5 right-3 md:right-5 left-3 md:left-auto md:max-w-[420px]"
      >
        <!-- 音乐列表弹层 -->
        <Transition
          enter-active-class="transition-all duration-200 ease-out"
          enter-from-class="opacity-0 translate-y-2 scale-95"
          enter-to-class="opacity-100 translate-y-0 scale-100"
          leave-active-class="transition-all duration-150 ease-in"
          leave-from-class="opacity-100 translate-y-0 scale-100"
          leave-to-class="opacity-0 translate-y-2 scale-95"
        >
          <div
            v-if="showList"
            class="absolute bottom-14 right-0 left-0 rounded-2xl bg-white/95 dark:bg-neutral-800/95 backdrop-blur-md ring-1 ring-black/[0.06] dark:ring-white/10 shadow-lg shadow-black/10 overflow-hidden"
          >
            <div class="flex items-center justify-between px-3 pt-2.5 pb-1.5">
              <span class="text-[13px] font-semibold text-gray-900 dark:text-white">全部歌曲</span>
              <span class="text-[11px] text-gray-400">{{ songs.length }} 首</span>
            </div>
            <div class="max-h-56 overflow-y-auto pb-1.5">
              <button
                v-for="(song, i) in songs"
                :key="song.memoId"
                class="w-full flex items-center gap-2.5 px-3 py-2 text-left hover:bg-gray-50 dark:hover:bg-white/5 transition-colors"
                :class="i === currentIndex ? 'bg-[#07C160]/[0.06] dark:bg-[#07C160]/10' : ''"
                @click="playSong(i, true)"
              >
                <span class="w-5 flex-shrink-0 flex items-center justify-center">
                  <UIcon v-if="i === currentIndex" name="i-carbon-play-filled" class="w-3.5 h-3.5 text-[#07C160]" />
                  <span v-else class="text-[11px] text-gray-300 dark:text-gray-600 tabular-nums">{{ i + 1 }}</span>
                </span>
                <span class="flex-1 min-w-0">
                  <span class="block text-[13px] truncate" :class="i === currentIndex ? 'text-[#07C160] font-medium' : 'text-gray-700 dark:text-gray-200'">{{ songTitle(song) }}</span>
                  <span class="block text-[11px] text-gray-400 dark:text-gray-500 truncate">{{ songArtist(song) }}</span>
                </span>
                <span v-if="song.duration" class="text-[11px] text-gray-300 dark:text-gray-600 tabular-nums flex-shrink-0">{{ formatTime(song.duration) }}</span>
              </button>
            </div>
          </div>
        </Transition>

      <div class="relative rounded-full bg-white/95 dark:bg-neutral-800/95 backdrop-blur-md ring-1 ring-black/[0.06] dark:ring-white/10 shadow-lg shadow-black/10 overflow-hidden">
        <!-- 底部进度条：沿胶囊底边通栏，悬浮加粗便于拖动 -->
        <URange
          v-model="seekValue"
          :min="0"
          :max="duration || 100"
          :step="0.1"
          size="sm"
          class="absolute -bottom-[4px] left-0 right-0 w-full mini-range"
          :ui="{
            track: {
              background: '[&::-webkit-slider-runnable-track]:bg-gray-200/90 [&::-moz-range-track]:bg-gray-200/90 [&::-webkit-slider-runnable-track]:dark:bg-white/15 [&::-moz-range-track]:dark:bg-white/15',
              size: { sm: '[&::-webkit-slider-runnable-track]:h-1 [&::-moz-range-track]:h-1' }
            },
            progress: {
              background: 'bg-[#07C160]',
              size: { sm: 'h-1' }
            },
            thumb: {
              background: '[&::-webkit-slider-thumb]:bg-[#07C160] [&::-moz-range-thumb]:bg-[#07C160] [&::-webkit-slider-thumb]:ring-0 [&::-moz-range-thumb]:ring-0 [&::-webkit-slider-thumb]:h-3 [&::-webkit-slider-thumb]:w-3 [&::-moz-range-thumb]:h-3 [&::-moz-range-thumb]:w-3 [&::-moz-range-thumb]:-mt-1 [&::-webkit-slider-thumb]:opacity-0 [&::-moz-range-thumb]:opacity-0 [&::-webkit-slider-thumb]:transition-opacity [&::-moz-range-thumb]:transition-opacity'
            }
          }"
          @mousedown="isDragging = true"
          @mouseup="isDragging = false"
          @touchstart="isDragging = true"
          @touchend="isDragging = false"
          @change="seek"
        />

        <div class="flex items-center gap-2.5 pl-1.5 pr-3 pt-1.5 pb-2 h-12">
          <!-- 图标：点击进入音乐页 -->
          <button v-if="musicPageSlug" class="relative w-9 h-9 flex-shrink-0 rounded-full bg-[#07C160]/10 group" title="进入音乐页" @click="goMusicPage">
            <UIcon name="i-weui-music-filled" class="absolute inset-0 m-auto w-5 h-5 text-[#07C160]" />
            <span class="absolute inset-0 rounded-full bg-black/0 group-hover:bg-black/10 transition-colors flex items-center justify-center">
              <UIcon name="i-carbon-arrow-up-right" class="w-3.5 h-3.5 text-[#07C160] opacity-0 group-hover:opacity-100 transition-opacity" />
            </span>
          </button>
          <span v-else class="relative w-9 h-9 rounded-full bg-[#07C160]/10 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-weui-music-filled" class="w-5 h-5 text-[#07C160]" />
          </span>

          <!-- 标题：单行居中，播放时旁边均衡柱跳动；点击进入音乐页 -->
          <button class="flex-1 min-w-0 flex items-center justify-center gap-1.5" @click="musicPageSlug && goMusicPage()">
            <p class="text-[13px] text-gray-700 dark:text-gray-200 truncate">
              <span class="font-medium text-gray-900 dark:text-white">{{ displayTitle }}</span>
            </p>
            <span v-if="isPlaying" class="eq flex items-end gap-[2px] h-3 flex-shrink-0"><span /><span /><span /></span>
          </button>

          <!-- 控制 -->
          <div class="flex items-center gap-0 flex-shrink-0">
            <button
              class="w-7 h-7 rounded-full flex items-center justify-center transition-all active:scale-90"
              :class="playMode === 'random' ? 'text-[#07C160] bg-[#07C160]/10' : 'text-gray-600 dark:text-gray-300 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160]'"
              :title="playMode === 'order' ? '顺序播放' : '随机播放'"
              @click="togglePlayMode"
            >
              <UIcon :name="playMode === 'order' ? 'i-carbon-repeat' : 'i-carbon-shuffle'" class="w-3.5 h-3.5" />
            </button>
            <button class="w-7 h-7 rounded-full flex items-center justify-center text-gray-600 dark:text-gray-300 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" title="上一曲" @click="playPrev">
              <UIcon name="i-carbon-skip-back-filled" class="w-3.5 h-3.5" />
            </button>
            <button
              class="w-8 h-8 rounded-full bg-[#07C160] hover:bg-[#06AD56] text-white shadow-md shadow-[#07C160]/30 flex items-center justify-center active:scale-95 transition-all"
              :title="isPlaying ? '暂停' : '播放'"
              @click="togglePlay"
            >
              <UIcon name="i-carbon-play-filled-alt" class="absolute w-4 h-4 transition-all duration-300" :class="isPlaying ? 'opacity-0 scale-50 rotate-90' : 'opacity-100 scale-100 rotate-0'" />
              <UIcon name="i-carbon-pause-filled" class="absolute w-4 h-4 transition-all duration-300" :class="isPlaying ? 'opacity-100 scale-100 rotate-0' : 'opacity-0 scale-50 -rotate-90'" />
            </button>
            <button class="w-7 h-7 rounded-full flex items-center justify-center text-gray-600 dark:text-gray-300 hover:bg-black/5 dark:hover:bg-white/10 hover:text-[#07C160] active:scale-90 transition-all" title="下一曲" @click="playNext">
              <UIcon name="i-carbon-skip-forward-filled" class="w-3.5 h-3.5" />
            </button>
            <button
              class="w-7 h-7 rounded-full flex items-center justify-center transition-all"
              :class="showList ? 'text-[#07C160] bg-[#07C160]/10' : 'text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 hover:bg-black/5 dark:hover:bg-white/10'"
              title="播放列表"
              @click="showList = !showList"
            >
              <UIcon name="i-carbon-playlist" class="w-4 h-4" />
            </button>
            <button class="w-7 h-7 rounded-full flex items-center justify-center text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 hover:bg-black/5 dark:hover:bg-white/10 active:scale-90 transition-all" title="收起播放器" @click="collapsed = true">
              <UIcon name="i-carbon-chevron-down" class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </div>
    </div>
    </Transition>

    <!-- 收起态：吸附屏幕右缘的半胶囊，封面旋转，悬浮左移露出 -->
    <Transition
      enter-active-class="transition-all duration-300 ease-out"
      enter-from-class="opacity-0 translate-x-6"
      enter-to-class="opacity-100 translate-x-0"
      leave-active-class="transition-all duration-200 ease-in"
      leave-from-class="opacity-100 translate-x-0"
      leave-to-class="opacity-0 translate-x-6"
    >
      <button
        v-if="visible && collapsed"
        class="fixed z-40 bottom-20 md:bottom-5 right-0 h-11 rounded-l-full bg-white/95 dark:bg-neutral-800/95 backdrop-blur-md ring-1 ring-black/[0.06] dark:ring-white/10 shadow-lg shadow-black/10 pl-2.5 pr-3 group hover:pr-4 active:scale-95 transition-all"
        title="展开播放器"
        @click="collapsed = false"
      >
        <span class="w-8 h-8 rounded-full bg-[#07C160]/10 flex items-center justify-center">
          <UIcon name="i-weui-music-filled" class="w-4.5 h-4.5 text-[#07C160] cover-spinning" />
        </span>
        <span v-if="isPlaying" class="absolute inset-0 rounded-l-full ring-2 ring-[#07C160]/50 player-ping pointer-events-none"></span>
      </button>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import type { SysConfigVO } from '~/types'
import { usePlayer } from '~/composables/usePlayer'

// 全局迷你播放条：挂在 app.vue，与路由同生命周期
const {
  songs,
  loaded,
  currentIndex,
  isPlaying,
  duration,
  seekValue,
  isDragging,
  playMode,
  displayTitle,
  songTitle,
  songArtist,
  formatTime,
  togglePlay,
  togglePlayMode,
  playPrev,
  playNext,
  playSong,
  seek,
  loadSongs
} = usePlayer()

// 音乐模板页激活时隐藏（页面内已有完整播放器），并记录 slug 供跳转
const musicPageActive = useState<boolean>('musicPageActive', () => false)
const musicPageSlug = useState<string>('musicPageSlug', () => '')

// 后台开关：关闭时不显示全局播放器（音乐模板页内的播放器不受影响）
const sysConfig = useState<SysConfigVO>('sysConfig')

// 收起态：默认收起为右下角半胶囊，不占页面空间
const collapsed = ref(true)
const showList = ref(false)

const visible = computed(() =>
  sysConfig.value?.enableMusicPlayer !== false &&
  musicPageActive.value === false &&
  loaded.value &&
  songs.value.length > 0
)

const goMusicPage = () => {
  if (!musicPageSlug.value) return
  navigateTo(`/${musicPageSlug.value}`)
}

onMounted(() => {
  // 应用启动即预取歌单，迷你条在任意页面可用
  loadSongs()
})
</script>

<style scoped>
.cover-spinning {
  animation: cover-spin 12s linear infinite;
  will-change: transform;
}
@keyframes cover-spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
.mini-range input[type='range']::-webkit-slider-thumb {
  opacity: 0;
  transition: opacity 0.2s ease;
}
.mini-range:hover input[type='range']::-webkit-slider-thumb {
  opacity: 1;
}
.mini-range input[type='range']::-moz-range-thumb {
  opacity: 0;
  transition: opacity 0.2s ease;
}
.mini-range:hover input[type='range']::-moz-range-thumb {
  opacity: 1;
}
/* 悬浮时进度条加粗，便于点选 */
.mini-range:hover::-webkit-slider-runnable-track,
.mini-range input[type='range']:hover::-webkit-slider-runnable-track {
  height: 5px;
}
/* 播放中的呼吸光环（收起态小圆钮） */
.player-ping {
  animation: player-ring 2s ease-in-out infinite;
}
@keyframes player-ring {
  0%, 100% { transform: scale(1); opacity: 1; }
  50% { transform: scale(1.12); opacity: .4; }
}
/* 均衡器三柱跳动：播放时起舞 */
.eq span {
  width: 2.5px;
  border-radius: 1.5px;
  background: rgba(7, 193, 96, 0.85);
  animation: eq-bounce 1s ease-in-out infinite;
}
.eq span:nth-child(2) { animation-delay: 0.2s; }
.eq span:nth-child(3) { animation-delay: 0.4s; }
@keyframes eq-bounce {
  0%, 100% { height: 30%; }
  50% { height: 100%; }
}
</style>

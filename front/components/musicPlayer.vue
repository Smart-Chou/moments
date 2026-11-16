<template>
  <!-- 全局迷你播放器 -->
  <div>
    <!-- 收起态：边缘拉出把手，靠近右下角；可停靠左/右缘 -->
    <Transition
      enter-active-class="transition-all duration-300 ease-out"
      :enter-from-class="handleSide === 'right' ? 'opacity-0 translate-x-4' : 'opacity-0 -translate-x-4'"
      enter-to-class="opacity-100 translate-x-0"
      leave-active-class="transition-all duration-200 ease-in"
      leave-from-class="opacity-100 translate-x-0"
      :leave-to-class="handleSide === 'right' ? 'opacity-0 translate-x-4' : 'opacity-0 -translate-x-4'"
    >
      <button
        v-if="visible && collapsed"
        ref="handleEl"
        class="fixed z-40 w-6 h-14 bg-[#26292E]/95 dark:bg-[#1D2024]/95 backdrop-blur-md shadow-lg shadow-black/25 flex items-center justify-center text-white/55 hover:text-white transition-colors cursor-grab active:cursor-grabbing touch-none"
        :class="handleSide === 'right' ? 'right-0 rounded-l-xl' : 'left-0 rounded-r-xl'"
        :style="{ top: `${handleY}px` }"
        title="展开播放器（按住可沿边拖动）"
        @click="onHandleClick"
      >
        <UIcon :name="handleSide === 'right' ? 'i-carbon-chevron-left' : 'i-carbon-chevron-right'" class="w-3.5 h-3.5" />
      </button>
    </Transition>

    <!-- 展开态：迷你卡片，整体可拖动 -->
    <Transition
      enter-active-class="transition-all duration-300 ease-out"
      enter-from-class="opacity-0 scale-75"
      enter-to-class="opacity-100 scale-100"
      leave-active-class="transition-all duration-200 ease-in"
      leave-from-class="opacity-100 scale-100"
      leave-to-class="opacity-0 scale-75"
    >
      <div
        v-if="visible && !collapsed"
        ref="cardEl"
        class="fixed z-40 w-[104px] rounded-[20px] bg-[#26292E]/95 dark:bg-[#1D2024]/95 backdrop-blur-md ring-1 ring-white/10 shadow-2xl shadow-black/30 p-2 pb-1 select-none touch-none cursor-grab active:cursor-grabbing"
        :style="cardStyle"
        :title="displayTitle"
        @click.capture="onCardClickCapture"
      >
        <!-- 播放列表弹层：贴停靠边一侧展开，上方放不下则向下 -->
        <Transition
          enter-active-class="transition-all duration-200 ease-out"
          :enter-from-class="listUp ? 'opacity-0 translate-y-2' : 'opacity-0 -translate-y-2'"
          enter-to-class="opacity-100 translate-y-0"
          leave-active-class="transition-all duration-150 ease-in"
          leave-from-class="opacity-100"
          :leave-to-class="listUp ? 'opacity-0 translate-y-2' : 'opacity-0 -translate-y-2'"
        >
          <div
            v-if="showList"
            class="absolute z-10 w-48 rounded-2xl bg-[#26292E]/95 dark:bg-[#1D2024]/95 backdrop-blur-md ring-1 ring-white/10 shadow-xl shadow-black/40 overflow-hidden"
            :class="[handleSide === 'right' ? 'right-0' : 'left-0', listUp ? 'bottom-[calc(100%+8px)]' : 'top-[calc(100%+8px)]']"
          >
            <div class="flex items-center justify-between pl-3 pr-1.5 pt-1.5 pb-1">
              <span class="flex items-center gap-1 text-[11px] font-medium text-white/80">
                <UIcon name="i-weui-music-filled" class="w-3 h-3 text-[#07C160]" />
                全部歌曲
              </span>
              <div class="flex items-center gap-0.5">
                <button
                  class="w-6 h-6 rounded-full flex items-center justify-center transition-all active:scale-90"
                  :class="playMode === 'random' ? 'text-[#07C160] bg-[#07C160]/15' : 'text-white/50 hover:text-white'"
                  :title="playMode === 'order' ? '顺序播放' : '随机播放'"
                  @click="togglePlayMode"
                >
                  <UIcon :name="playMode === 'order' ? 'i-carbon-repeat' : 'i-carbon-shuffle'" class="w-3.5 h-3.5" />
                </button>
                <span class="text-[10px] text-white/40 tabular-nums pr-1">{{ songs.length }}首</span>
              </div>
            </div>
            <div class="max-h-56 overflow-y-auto pb-1 list-scroll">
              <button
                v-for="(song, i) in songs"
                :key="song.memoId"
                class="w-full flex items-center gap-2 px-2.5 py-1.5 text-left hover:bg-white/5 transition-colors"
                :class="i === currentIndex ? 'bg-[#07C160]/10' : ''"
                @click="playSong(i, true)"
              >
                <span class="w-4 flex-shrink-0 flex items-center justify-center">
                  <UIcon v-if="i === currentIndex" name="i-carbon-play-filled" class="w-3 h-3 text-[#07C160]" />
                  <span v-else class="text-[10px] text-white/30 tabular-nums">{{ i + 1 }}</span>
                </span>
                <span class="flex-1 min-w-0">
                  <span class="block text-[12px] truncate" :class="i === currentIndex ? 'text-[#07C160]' : 'text-white/80'">{{ songTitle(song) }}</span>
                  <span class="block text-[10px] text-white/40 truncate">{{ songArtist(song) }}</span>
                </span>
                <span v-if="song.duration" class="text-[10px] text-white/30 tabular-nums flex-shrink-0">{{ formatTime(song.duration) }}</span>
              </button>
            </div>
          </div>
        </Transition>

        <!-- 封面 + 环形进度条（点封面开关播放列表） -->
        <div class="relative w-[88px] h-[88px] mx-auto">
          <svg viewBox="0 0 88 88" class="absolute inset-0 w-full h-full -rotate-90">
            <circle cx="44" cy="44" r="41.5" fill="none" stroke-width="2.25" class="stroke-white/15" />
            <circle
              cx="44" cy="44" r="41.5" fill="none" stroke-width="2.25" stroke-linecap="round"
              class="stroke-white/90"
              :stroke-dasharray="RING_C"
              :stroke-dashoffset="ringOffset"
            />
          </svg>
          <!-- 黑胶封面：播放时旋转（样式全局共用 app.vue） -->
          <div
            class="absolute inset-[7px] rounded-full vinyl overflow-hidden cursor-pointer"
            title="播放列表"
            @click="toggleList"
          >
            <div class="absolute inset-[2px] rounded-full vinyl-grooves" :class="isPlaying ? 'vinyl-spinning' : ''"></div>
            <div class="absolute inset-0 rounded-full vinyl-sheen pointer-events-none"></div>
            <div class="absolute inset-0 m-auto w-7 h-7 rounded-full vinyl-label flex items-center justify-center" :class="isPlaying ? 'vinyl-spinning' : ''">
              <UIcon name="i-weui-music-filled" class="w-3 h-3 text-white/95" />
            </div>
          </div>
        </div>

        <!-- 收起：右上角小叉 -->
        <button
          class="absolute top-1 right-1 w-5 h-5 rounded-full flex items-center justify-center text-white/35 hover:text-white active:scale-90 transition-all"
          title="收起播放器"
          @click="collapsed = true"
        >
          <UIcon name="i-carbon-close" class="w-3 h-3" />
        </button>

        <!-- 控制：上一曲 / 播放暂停 / 下一曲，居中一组 -->
        <div class="flex items-center justify-center gap-2 mt-0.5">
          <button
            class="w-6 h-7 flex items-center justify-center text-white/60 hover:text-white active:scale-90 transition-all"
            title="上一曲"
            @click="playPrev"
          >
            <UIcon name="i-carbon-skip-back-filled" class="w-3.5 h-3.5" />
          </button>
          <button
            class="w-7 h-7 flex items-center justify-center text-white/90 hover:text-white active:scale-90 transition-all"
            :title="isPlaying ? '暂停' : '播放'"
            @click="togglePlay"
          >
            <UIcon :name="isPlaying ? 'i-carbon-pause-filled' : 'i-carbon-play-filled-alt'" class="w-[18px] h-[18px]" />
          </button>
          <button
            class="w-6 h-7 flex items-center justify-center text-white/60 hover:text-white active:scale-90 transition-all"
            title="下一曲"
            @click="playNext"
          >
            <UIcon name="i-carbon-skip-forward-filled" class="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import type { SysConfigVO } from '~/types'
import { useDraggable, useLocalStorage, useWindowSize } from '@vueuse/core'
import { usePlayer } from '~/composables/usePlayer'

const {
  songs, loaded, isPlaying, duration, seekValue, displayTitle, currentIndex, playMode,
  togglePlay, playPrev, playNext, playSong, togglePlayMode, songTitle, songArtist, formatTime, loadSongs
} = usePlayer()

// 音乐模板页激活时隐藏（页面内已有完整播放器）；后台可整体关闭
const musicPageActive = useState<boolean>('musicPageActive', () => false)
const sysConfig = useState<SysConfigVO>('sysConfig')
const collapsed = ref(true)

const visible = computed(() =>
  sysConfig.value?.enableMusicPlayer !== false &&
  musicPageActive.value === false &&
  loaded.value &&
  songs.value.length > 0
)

// 播放列表弹层：点封面开关；上方放不下则向下展开
const showList = ref(false)
const listUp = ref(true)
const toggleList = () => {
  showList.value = !showList.value
  if (!showList.value) return
  const r = cardEl.value?.getBoundingClientRect()
  const need = 280
  const above = r?.top ?? 0
  const below = vh.value - (r?.bottom ?? 0)
  listUp.value = above >= need ? true : below >= need ? false : above > below
}

// 环形进度条：r=41.5 圆周，进度映射为 stroke-dashoffset
const RING_C = 2 * Math.PI * 41.5
const ringOffset = computed(() => {
  const p = duration.value > 0 ? Math.min(seekValue.value / duration.value, 1) : 0
  return RING_C * (1 - p)
})

// ---- 停靠定位：拉手贴左右缘、可沿边拖；展开卡片的位置由拉手推导 ----
const CARD_W = 104
const CARD_H = 132
const HANDLE_H = 56

const { width: vw, height: vh } = useWindowSize()
const cardEl = ref<HTMLElement | null>(null)
const handleEl = ref<HTMLElement | null>(null)
const handleSide = useLocalStorage<'left' | 'right'>('moments-player-mini-side', 'right')
const handleY = useLocalStorage('moments-player-mini-y', 0)
const pos = ref({ x: 0, y: 0 })
const cardStyle = computed(() => ({ left: `${pos.value.x}px`, top: `${pos.value.y}px` }))

// 移动端避让底部导航
const safeBottom = computed(() => (vw.value < 768 ? 84 : 16))
const clamp = (v: number, min: number, max: number) => Math.min(Math.max(v, min), max)
const clampY = (y: number, h: number) => clamp(y, 8, Math.max(8, vh.value - h - safeBottom.value))

// 展开 ⇆ 收起：卡片与拉手位置互推——在哪收起，就在哪展开
function toCard() {
  pos.value = {
    x: handleSide.value === 'right' ? vw.value - CARD_W - 8 : 8,
    y: clampY(handleY.value + (HANDLE_H - CARD_H) / 2, CARD_H)
  }
}
function toHandle() {
  handleY.value = clampY(pos.value.y + ((cardEl.value?.offsetHeight || CARD_H) - HANDLE_H) / 2, HANDLE_H)
}
watch(collapsed, (c) => {
  if (c) showList.value = false
  c ? toHandle() : toCard()
})

// 一次拖动会话（卡片/拉手互斥出现，共用状态）；拖动后 150ms 内的 click 视为误触
let dragStart: { x: number; y: number } | null = null
let dragEndAt = 0
const movedBeyond = (e: PointerEvent) =>
  !!dragStart && (Math.abs(e.clientX - dragStart.x) > 4 || Math.abs(e.clientY - dragStart.y) > 4)
const isGhostClick = () => Date.now() - dragEndAt < 150

// 模板 ref 会被 Volar 推导为具体元素类型，与 VueUse 的 DOM 类型声明有结构差异，此处统一收窄
const asDragTarget = (el: Ref<unknown>) => el as unknown as Ref<HTMLElement | null | undefined>

// 卡片自由拖动；靠边松手自动停靠该边收起
useDraggable(asDragTarget(cardEl), {
  preventDefault: true,
  initialValue: () => ({ ...pos.value }),
  onStart: (_p, e) => { dragStart = { x: e.clientX, y: e.clientY } },
  onMove: (p) => {
    pos.value = {
      x: clamp(p.x, 8, Math.max(8, vw.value - CARD_W - 8)),
      y: clampY(p.y, CARD_H)
    }
  },
  onEnd: (_p, e) => {
    if (!movedBeyond(e)) return
    dragEndAt = Date.now()
    const w = cardEl.value?.offsetWidth || CARD_W
    if (pos.value.x + w / 2 <= vw.value / 2) {
      if (pos.value.x <= 28) { handleSide.value = 'left'; collapsed.value = true }
    } else if (pos.value.x + w >= vw.value - 28) {
      handleSide.value = 'right'
      collapsed.value = true
    }
  }
})

// 拉手沿边竖向拖动
useDraggable(asDragTarget(handleEl), {
  preventDefault: true,
  initialValue: () => ({ x: 0, y: handleY.value }),
  onStart: (_p, e) => { dragStart = { x: e.clientX, y: e.clientY } },
  onMove: (p) => { handleY.value = clampY(p.y, HANDLE_H) },
  onEnd: (_p, e) => { if (movedBeyond(e)) dragEndAt = Date.now() }
})

const onCardClickCapture = (e: MouseEvent) => {
  if (isGhostClick()) { e.stopPropagation(); e.preventDefault() }
}
const onHandleClick = () => {
  if (!isGhostClick()) collapsed.value = false
}

// 窗口尺寸变化时把位置收回可视区
watch([vw, vh], () => {
  handleY.value = clampY(handleY.value, HANDLE_H)
  if (collapsed.value) toCard()
})

onMounted(() => {
  // 应用启动即预取歌单，迷你卡片在任意页面可用
  loadSongs()
  // 首次使用默认右缘靠下
  if (!handleY.value) {
    handleY.value = clampY(vh.value - safeBottom.value - HANDLE_H - (vw.value < 768 ? 0 : 16), HANDLE_H)
  }
  toCard()
})
</script>

<style scoped>
/* 播放列表滚动条：细窄半透明，融入深色面板 */
.list-scroll {
  scrollbar-width: thin;
  scrollbar-color: rgba(255, 255, 255, 0.18) transparent;
}
.list-scroll::-webkit-scrollbar {
  width: 4px;
}
.list-scroll::-webkit-scrollbar-track {
  background: transparent;
}
.list-scroll::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.18);
  border-radius: 2px;
}
.list-scroll::-webkit-scrollbar-thumb:hover {
  background: rgba(255, 255, 255, 0.32);
}
</style>

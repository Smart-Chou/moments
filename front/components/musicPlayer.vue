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
        ref="expandedEl"
        class="fixed z-40 bottom-20 md:bottom-5 left-3 md:left-5 right-3 md:right-auto md:max-w-[420px]"
        :style="exStyle"
      >
        <!-- 音乐列表弹层：根据播放条上下剩余空间自适应向上/向下展开 -->
        <Transition
          enter-active-class="transition-all duration-200 ease-out"
          :enter-from-class="listUp ? 'opacity-0 translate-y-2 scale-95' : 'opacity-0 -translate-y-2 scale-95'"
          enter-to-class="opacity-100 translate-y-0 scale-100"
          leave-active-class="transition-all duration-150 ease-in"
          :leave-from-class="listUp ? 'opacity-100 translate-y-0 scale-100' : 'opacity-100 translate-y-0 scale-100'"
          :leave-to-class="listUp ? 'opacity-0 translate-y-2 scale-95' : 'opacity-0 -translate-y-2 scale-95'"
        >
          <div
            v-if="showList"
            ref="listEl"
            class="absolute right-0 left-0 rounded-2xl bg-white/95 dark:bg-[#242424]/95 backdrop-blur-md ring-1 ring-black/[0.06] dark:ring-white/10 shadow-lg shadow-black/10 overflow-hidden"
            :class="listUp ? 'bottom-14' : 'top-14'"
          >
            <div class="flex items-center justify-between px-3 pt-2.5 pb-1.5">
              <span class="flex items-center gap-1.5 text-[13px] font-semibold text-gray-900 dark:text-white">
                <UIcon name="i-weui-music-filled" class="w-3.5 h-3.5 text-[#07C160]" />
                全部歌曲
              </span>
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

        <div
          class="relative rounded-full bg-white/85 dark:bg-[#242424]/90 backdrop-blur-xl ring-1 ring-black/[0.06] dark:ring-white/10 overflow-hidden transition-shadow duration-500"
          :class="isPlaying ? 'shadow-xl shadow-[#07C160]/25 ring-[#07C160]/30 dark:ring-[#07C160]/25' : 'shadow-lg shadow-black/10'"
        >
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
                background: 'bg-gradient-to-r from-[#0BAF5E] to-[#07C160]',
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
            <!-- 黑胶唱片：播放时旋转；按住可拖动整个播放条；点击进入音乐页 -->
            <button
              class="relative w-10 h-10 flex-shrink-0 rounded-full cursor-grab active:cursor-grabbing touch-none group"
              :title="musicPageSlug ? '进入音乐页（按住可拖动播放条）' : '按住可拖动播放条'"
              @pointerdown="startDrag($event, 'ex')"
              @click="onDiscClick"
            >
              <span class="absolute inset-0 rounded-full vinyl overflow-hidden">
                <span class="absolute inset-[2px] rounded-full vinyl-grooves" :class="isPlaying ? 'vinyl-spinning' : ''"></span>
                <span class="absolute inset-0 rounded-full vinyl-sheen pointer-events-none"></span>
                <span class="absolute inset-0 m-auto w-[18px] h-[18px] rounded-full vinyl-label flex items-center justify-center" :class="isPlaying ? 'vinyl-spinning' : ''">
                  <UIcon name="i-weui-music-filled" class="w-2.5 h-2.5 text-white/95" />
                </span>
              </span>
              <span v-if="musicPageSlug" class="absolute inset-0 rounded-full bg-black/0 group-hover:bg-black/25 transition-colors flex items-center justify-center">
                <UIcon name="i-carbon-arrow-up-right" class="w-3.5 h-3.5 text-white opacity-0 group-hover:opacity-100 transition-opacity" />
              </span>
            </button>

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
                class="w-8 h-8 rounded-full bg-gradient-to-br from-[#12D06F] to-[#059B4C] hover:from-[#0FC768] hover:to-[#049045] text-white shadow-md shadow-[#07C160]/40 flex items-center justify-center active:scale-95 transition-all"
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
                @click="toggleList"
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

    <!-- 收起态：一颗黑胶唱片浮钮，播放时旋转，可拖到屏幕任意位置 -->
    <Transition
      enter-active-class="transition-all duration-300 ease-out"
      enter-from-class="opacity-0 scale-75"
      enter-to-class="opacity-100 scale-100"
      leave-active-class="transition-all duration-200 ease-in"
      leave-from-class="opacity-100 scale-100"
      leave-to-class="opacity-0 scale-75"
    >
      <button
        v-if="visible && collapsed"
        ref="collapsedEl"
        class="fixed z-40 bottom-20 md:bottom-5 right-4 md:right-5 w-12 h-12 rounded-full cursor-grab active:cursor-grabbing touch-none transition-shadow duration-500"
        :class="isPlaying ? 'shadow-lg shadow-[#07C160]/30' : 'shadow-lg shadow-black/10'"
        title="展开播放器（按住可拖到任意位置）"
        @pointerdown="startDrag($event, 'cx')"
        @click="onCollapsedClick"
      >
        <span class="absolute inset-0 rounded-full vinyl overflow-hidden">
          <span class="absolute inset-[2px] rounded-full vinyl-grooves" :class="isPlaying ? 'vinyl-spinning' : ''"></span>
          <span class="absolute inset-0 rounded-full vinyl-sheen pointer-events-none"></span>
          <span class="absolute inset-0 m-auto w-5 h-5 rounded-full vinyl-label flex items-center justify-center" :class="isPlaying ? 'vinyl-spinning' : ''">
            <UIcon name="i-weui-music-filled" class="w-3 h-3 text-white/95" />
          </span>
        </span>
        <span v-if="isPlaying" class="absolute inset-0 rounded-full ring-2 ring-[#07C160]/50 player-ping pointer-events-none"></span>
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

// 收起态：默认收起为黑胶唱片浮钮，不占页面空间
const collapsed = ref(true)
const showList = ref(false)

// 列表弹层展开方向：默认向上；上方放不下则向下，两侧都放不下选空间大的一侧
const listUp = ref(true)
const listEl = ref<HTMLElement | null>(null)

function updateListDirection() {
  const bar = expandedEl.value
  if (!bar) return
  const barRect = bar.getBoundingClientRect()
  const h = listEl.value?.offsetHeight || 280
  const spaceAbove = barRect.top
  const spaceBelow = window.innerHeight - barRect.bottom
  listUp.value = spaceAbove >= h + 8 ? true : spaceBelow >= h + 8 ? false : spaceAbove > spaceBelow
}

const toggleList = () => {
  showList.value = !showList.value
  if (showList.value) nextTick(updateListDirection)
}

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

// ---- 自由拖动定位：黑胶唱片即拖动手柄，位置持久化，水平吸附到最近边缘 ----
const POS_KEY = 'moments-player-pos'
const expandedEl = ref<HTMLElement | null>(null)
const collapsedEl = ref<HTMLElement | null>(null)
const posEx = ref<{ x: number; y: number } | null>(null)
const posCx = ref<{ x: number; y: number } | null>(null)

// 设过自定义位置后用内联样式覆盖默认锚点
const exStyle = computed(() => posEx.value ? { left: `${posEx.value.x}px`, top: `${posEx.value.y}px`, right: 'auto', bottom: 'auto' } : undefined)
const cxStyle = computed(() => posCx.value ? { left: `${posCx.value.x}px`, top: `${posCx.value.y}px`, right: 'auto', bottom: 'auto' } : undefined)

let drag: { target: 'ex' | 'cx'; startX: number; startY: number; offX: number; offY: number; moved: boolean } | null = null
let lastDragMoved = false

function startDrag(e: PointerEvent, target: 'ex' | 'cx') {
  const el = target === 'ex' ? expandedEl.value : collapsedEl.value
  if (!el || (e.pointerType === 'mouse' && e.button !== 0)) return
  const r = el.getBoundingClientRect()
  const p = { x: r.left, y: r.top }
  if (target === 'ex') { if (!posEx.value) posEx.value = p } else { if (!posCx.value) posCx.value = p }
  lastDragMoved = false
  drag = { target, startX: e.clientX, startY: e.clientY, offX: e.clientX - r.left, offY: e.clientY - r.top, moved: false }
  window.addEventListener('pointermove', onDragMove)
  window.addEventListener('pointerup', onDragEnd)
  window.addEventListener('pointercancel', onDragEnd)
}

function onDragMove(e: PointerEvent) {
  if (!drag) return
  if (Math.abs(e.clientX - drag.startX) > 4 || Math.abs(e.clientY - drag.startY) > 4) drag.moved = true
  if (!drag.moved) return
  const el = drag.target === 'ex' ? expandedEl.value : collapsedEl.value
  if (!el) return
  const vw = window.innerWidth
  const vh = window.innerHeight
  const bottomSafe = vw < 768 ? 84 : 16 // 移动端避让底部导航
  const p = {
    x: Math.min(Math.max(e.clientX - drag.offX, 6), vw - el.offsetWidth - 6),
    y: Math.min(Math.max(e.clientY - drag.offY, 8), vh - el.offsetHeight - bottomSafe)
  }
  if (drag.target === 'ex') posEx.value = p
  else posCx.value = p
}

function onDragEnd() {
  window.removeEventListener('pointermove', onDragMove)
  window.removeEventListener('pointerup', onDragEnd)
  window.removeEventListener('pointercancel', onDragEnd)
  if (!drag) return
  if (drag.moved) {
    lastDragMoved = true
    // 松手后水平吸附到最近的屏幕边缘
    const el = drag.target === 'ex' ? expandedEl.value : collapsedEl.value
    const cur = drag.target === 'ex' ? posEx.value : posCx.value
    if (el && cur) {
      const vw = window.innerWidth
      const margin = vw < 768 ? 12 : 20
      cur.x = cur.x + el.offsetWidth / 2 < vw / 2 ? margin : vw - el.offsetWidth - margin
    }
    if (showList.value) nextTick(updateListDirection)
  }
  drag = null
}

// 拖动结束后紧随的 click 视为误触，吞掉
const onDiscClick = () => {
  if (lastDragMoved) { lastDragMoved = false; return }
  if (musicPageSlug.value) goMusicPage()
}
const onCollapsedClick = () => {
  if (lastDragMoved) { lastDragMoved = false; return }
  collapsed.value = false
}

// 窗口尺寸变化时把已保存的位置收回可视区
function clampAll() {
  const vw = window.innerWidth
  const vh = window.innerHeight
  const bottomSafe = vw < 768 ? 84 : 16
  const clamp = (p: { x: number; y: number }, w: number, h: number) => ({
    x: Math.min(Math.max(p.x, 6), Math.max(6, vw - w - 6)),
    y: Math.min(Math.max(p.y, 8), Math.max(8, vh - h - bottomSafe))
  })
  if (posEx.value) posEx.value = clamp(posEx.value, Math.min(420, vw - 24), 48)
  if (posCx.value) posCx.value = clamp(posCx.value, 48, 48)
  if (showList.value) updateListDirection()
}

watch([posEx, posCx], () => {
  try { localStorage.setItem(POS_KEY, JSON.stringify({ ex: posEx.value, cx: posCx.value })) } catch {}
}, { deep: true })

onMounted(() => {
  // 应用启动即预取歌单，迷你条在任意页面可用
  loadSongs()
  // 恢复上次拖动的位置
  try {
    const saved = JSON.parse(localStorage.getItem(POS_KEY) || 'null')
    if (saved) {
      if (saved.ex && Number.isFinite(saved.ex.x) && Number.isFinite(saved.ex.y)) posEx.value = { x: saved.ex.x, y: saved.ex.y }
      if (saved.cx && Number.isFinite(saved.cx.x) && Number.isFinite(saved.cx.y)) posCx.value = { x: saved.cx.x, y: saved.cx.y }
      clampAll()
    }
  } catch {}
  window.addEventListener('resize', clampAll)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', clampAll)
})
</script>

<style scoped>
/* 黑胶唱片：盘面沟槽 */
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
/* 中心唱片标 */
.vinyl-label {
  background: radial-gradient(circle at 35% 30%, #35e88f 0%, #07C160 55%, #068a47 100%);
  box-shadow: 0 0 0 1.5px rgba(0, 0, 0, 0.55), 0 0 6px rgba(7, 193, 96, 0.5);
}
.vinyl-spinning {
  animation: cover-spin 7s linear infinite;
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
